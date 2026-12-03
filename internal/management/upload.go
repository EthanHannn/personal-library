package management

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

const MaxUploadTXT = 512 << 20
const MaxUploadCover = 6 << 20
const MaxUploadMetadata = 4 << 20

var ErrUploadBusy = errors.New("已有文件正在上传，请稍后重试")

// UploadMetadata is shared by the browser and the novel-forge handoff bundle.
// Chapter offsets are optional; supplied indexes are bound to the TXT hash.
type UploadMetadata struct {
	Metadata
	BookID      int64     `json:"bookId,omitempty"`
	Encoding    string    `json:"encoding"`
	TextSHA256  string    `json:"textSha256,omitempty"`
	CoverSHA256 string    `json:"coverSha256,omitempty"`
	Chapters    []Chapter `json:"chapters,omitempty"`
	Source      *Source   `json:"source,omitempty"`
}

type ImportCover struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

type ImportUpload struct {
	TextSHA256  string       `json:"textSha256"`
	IndexPath   string       `json:"indexPath,omitempty"`
	IndexSHA256 string       `json:"indexSha256,omitempty"`
	Cover       *ImportCover `json:"cover,omitempty"`
	Source      *Source      `json:"source,omitempty"`
}

func boundedRead(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil, fmt.Errorf("文件或信息超出大小限制，或上传中断")
	}
	return data, nil
}

// Content-addressed assets are immutable, including on an uncertain retry.
// In particular, rewriting a previewed TXT would invalidate its modified time.
func writeOnce(root *os.Root, name string, data []byte) error {
	f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		old, readErr := root.ReadFile(name)
		if readErr != nil || !bytes.Equal(old, data) {
			return ErrConflict
		}
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		root.Remove(name)
		return errors.Join(err, closeErr)
	}
	return nil
}

func validIndex(chapters []Chapter, size int64) bool {
	if len(chapters) < 1 || len(chapters) > 20000 {
		return false
	}
	end := int64(0)
	for i, c := range chapters {
		if c.Index != i+1 || c.Start != end || c.End <= c.Start || c.End > size || strings.TrimSpace(c.Title) == "" || !utf8.ValidString(c.Title) || len([]rune(c.Title)) > 200 || strings.ContainsAny(c.Title, "\x00\r\n") {
			return false
		}
		end = c.End
	}
	return end == size
}

// Upload streams TXT to the collected root, validates the optional image, then
// queues the ordinary preview. It never publishes a book or binds its cover.
func (m *Manager) Upload(ctx context.Context, parts *multipart.Reader) (Job, error) {
	select {
	case m.uploads <- struct{}{}:
		defer func() { <-m.uploads }()
	default:
		return Job{}, ErrUploadBusy
	}
	temp := "incoming-" + rand.Text() + ".txt"
	defer m.Collected.Remove(temp)
	var metadata UploadMetadata
	var cover []byte
	var size int64
	var textHash string
	seen := map[string]bool{}
	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil || ctx.Err() != nil {
			return Job{}, fmt.Errorf("上传中断，请重新上传")
		}
		name := part.FormName()
		if seen[name] || (name != "metadata" && name != "txt" && name != "cover") {
			return Job{}, fmt.Errorf("上传包含未知或重复字段")
		}
		seen[name] = true
		switch name {
		case "metadata":
			raw, err := boundedRead(part, MaxUploadMetadata)
			if err != nil {
				return Job{}, err
			}
			d := json.NewDecoder(bytes.NewReader(raw))
			d.DisallowUnknownFields()
			var extra any
			if d.Decode(&metadata) != nil || d.Decode(&extra) != io.EOF {
				return Job{}, fmt.Errorf("书籍信息格式无效")
			}
		case "txt":
			if !strings.EqualFold(filepath.Ext(part.FileName()), ".txt") {
				return Job{}, fmt.Errorf("正文仅接受 TXT 文件")
			}
			f, err := m.Collected.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if err != nil {
				return Job{}, err
			}
			hash := sha256.New()
			size, err = io.Copy(io.MultiWriter(f, hash), io.LimitReader(part, MaxUploadTXT+1))
			if err == nil {
				err = f.Sync()
			}
			closeErr := f.Close()
			if err != nil || closeErr != nil || size < 1 || size > MaxUploadTXT {
				return Job{}, fmt.Errorf("TXT 必须为 1 字节至 512 MiB，且上传完整")
			}
			textHash = hex.EncodeToString(hash.Sum(nil))
		case "cover":
			var err error
			cover, err = boundedRead(part, MaxUploadCover)
			if err != nil || len(cover) == 0 {
				return Job{}, fmt.Errorf("封面必须为 1 字节至 6 MiB 的图片")
			}
		}
		if err := part.Close(); err != nil {
			return Job{}, err
		}
	}
	if ctx.Err() != nil {
		return Job{}, ctx.Err()
	}
	if !seen["metadata"] || !seen["txt"] || !ValidMetadata(metadata.Metadata) || metadata.BookID < 0 || (metadata.Encoding != "utf-8" && metadata.Encoding != "gb18030") {
		return Job{}, fmt.Errorf("请选择 TXT，并填写书名和文件编码")
	}
	if metadata.TextSHA256 != "" && metadata.TextSHA256 != textHash {
		return Job{}, fmt.Errorf("TXT 校验值不符")
	}
	if metadata.Chapters != nil && (metadata.TextSHA256 == "" || !validIndex(metadata.Chapters, size)) {
		return Job{}, fmt.Errorf("章节索引不完整、偏移无效或未绑定 TXT 校验值")
	}
	if metadata.CoverSHA256 != "" && (!seen["cover"] || metadata.CoverSHA256 != hashBytes(cover)) {
		return Job{}, fmt.Errorf("封面校验值不符")
	}
	if s := metadata.Source; s != nil {
		if s.Name != "novel-forge" || strings.TrimSpace(s.ID) == "" || len(s.ID) > 200 || len(s.URL) > 2000 || len(s.Label) > 200 || len(s.WorkStatus) > 100 || s.Total < 1 || s.Total > 20000 || s.Downloaded < 1 || s.Downloaded > s.Total || len(metadata.Chapters) != s.Downloaded || (s.Complete && s.Downloaded != s.Total) {
			return Job{}, fmt.Errorf("下载完整性信息与章节索引不一致")
		}
	}
	if seen["cover"] {
		var err error
		cover, err = thumbnail(cover)
		if err != nil {
			return Job{}, err
		}
	}
	metadata.TextSHA256 = textHash
	metadata.CoverSHA256 = ""
	if cover != nil {
		metadata.CoverSHA256 = hashBytes(cover)
	}
	canonical, _ := json.Marshal(metadata)
	id := hashBytes(canonical)
	name := "upload-" + id + ".txt"
	path := "_collected/" + name
	// 同一批暂存文件从恢复到入队期间不能被清理。
	m.stagingMutex.Lock()
	defer m.stagingMutex.Unlock()
	existing, err := scanJob(m.DB.Read.QueryRowContext(ctx, `SELECT `+jobColumns+` FROM library_jobs
		WHERE kind='import' AND json_extract(payload,'$.path')=? AND status IN ('queued','running','review','completed')
		ORDER BY created_at DESC,id DESC LIMIT 1`, path))
	if err == nil {
		return existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return Job{}, err
	}
	if metadata.BookID != 0 {
		var title, author string
		var content int
		if err := m.DB.Read.QueryRowContext(ctx, `SELECT title,author,has_content FROM books WHERE id=?`, metadata.BookID).Scan(&title, &author, &content); err != nil {
			return Job{}, err
		}
		if content != 0 || title != metadata.Title || author != metadata.Author {
			return Job{}, fmt.Errorf("目标书目已有正文或书名作者不符，请核对后重新选择")
		}
	} else {
		var count int
		if err := m.DB.Read.QueryRowContext(ctx, `SELECT count(*) FROM books WHERE title=? AND author=?`, metadata.Title, metadata.Author).Scan(&count); err != nil {
			return Job{}, err
		}
		if count != 0 {
			return Job{}, fmt.Errorf("书库已有同名同作者作品，请从管理列表选择缺正文作品补充")
		}
	}
	// A prior crash may have saved the immutable asset before queuing its job.
	if f, err := m.Collected.Open(name); err == nil {
		hash := sha256.New()
		_, readErr := io.Copy(hash, f)
		f.Close()
		if readErr != nil || hex.EncodeToString(hash.Sum(nil)) != textHash {
			return Job{}, ErrConflict
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Job{}, err
	} else if err := m.Collected.Rename(temp, name); err != nil {
		return Job{}, err
	}
	in := Input{Metadata: metadata.Metadata, BookID: metadata.BookID, Encoding: metadata.Encoding, Path: path, Upload: &ImportUpload{TextSHA256: textHash, Source: metadata.Source}}
	if metadata.Chapters != nil {
		index, _ := json.Marshal(metadata.Chapters)
		in.Upload.IndexPath, in.Upload.IndexSHA256 = "upload-"+id+".json", hashBytes(index)
		if err := writeOnce(m.Collected, in.Upload.IndexPath, index); err != nil {
			return Job{}, err
		}
	}
	if cover != nil {
		in.Upload.Cover = &ImportCover{Path: "upload-" + metadata.CoverSHA256 + ".jpg", SHA256: metadata.CoverSHA256}
		if err := writeOnce(m.Covers, in.Upload.Cover.Path, cover); err != nil {
			return Job{}, err
		}
	}
	return m.Enqueue(ctx, "import", in)
}

func (m *Manager) checkImportCover(cover *ImportCover) error {
	f, err := m.Covers.Open(cover.Path)
	if err != nil {
		return ErrConflict
	}
	defer f.Close()
	data, err := boundedRead(f, MaxUploadCover)
	if err != nil || hashBytes(data) != cover.SHA256 {
		return ErrConflict
	}
	if _, err := thumbnail(data); err != nil {
		return ErrConflict
	}
	return nil
}

func (m *Manager) previewImport(ctx context.Context, j Job) (Preview, error) {
	var p Preview
	var err error
	upload := j.Input.Upload
	if upload != nil && upload.IndexPath != "" {
		f, openErr := m.Collected.Open(upload.IndexPath)
		if openErr != nil {
			return p, ErrConflict
		}
		data, readErr := boundedRead(f, MaxUploadMetadata)
		f.Close()
		var chapters []Chapter
		ref, inspectErr := m.Reader.Inspect(j.Input.Path, j.Input.Encoding)
		if readErr != nil || inspectErr != nil || hashBytes(data) != upload.IndexSHA256 || json.Unmarshal(data, &chapters) != nil || !validIndex(chapters, ref.Size) {
			return p, ErrConflict
		}
		text, openErr := m.Reader.OpenSource(ref.Path)
		if openErr != nil {
			return p, openErr
		}
		defer text.Close()
		for _, c := range chapters[1:] {
			var previous [1]byte
			if _, err := text.ReadAt(previous[:], c.Start-1); err != nil || previous[0] != '\n' {
				return p, fmt.Errorf("章节偏移必须位于文本行首")
			}
		}
		p, err = m.preview(ctx, j, j.Input, chapters)
	} else {
		p, err = m.preview(ctx, j, j.Input)
	}
	if err != nil {
		return p, err
	}
	if upload != nil && p.File.SHA256 != upload.TextSHA256 {
		return p, ErrConflict
	}
	if upload != nil {
		p.Source = upload.Source
		if p.Source != nil && !p.Source.Complete {
			p.Warnings = append(p.Warnings, fmt.Sprintf("部分正文：已取得 %d / %d 个目录条目，详情见简介。", p.Source.Downloaded, p.Source.Total))
		}
	}
	if upload != nil && upload.Cover != nil {
		err = m.checkImportCover(upload.Cover)
		p.Cover = upload.Cover
	}
	return p, err
}
