package management

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/EthanHannn/personal-library/internal/catalog"
	"github.com/EthanHannn/personal-library/internal/httpapi"
	"github.com/EthanHannn/personal-library/internal/reader"
	"github.com/EthanHannn/personal-library/internal/storage"
)

type collectionPlan struct {
	previous    map[string]Chapter
	file        reader.File
	bookVersion int64
}

// 仅在原书源与原作品可核对时复用已入库章节。旧目录必须完整、有序且一一对应。
func planCollection[T any](ctx context.Context, m *Manager, j Job, book Metadata, source Source, catalog []T, title func(T) string) ([]T, collectionPlan, error) {
	var plan collectionPlan
	var target Metadata
	var hasContent bool
	if j.Input.BookID != 0 {
		if err := m.DB.Read.QueryRowContext(ctx, `SELECT title,author,has_content,updated_at FROM books WHERE id=?`, j.Input.BookID).
			Scan(&target.Title, &target.Author, &hasContent, &plan.bookVersion); err != nil {
			return nil, plan, err
		}
		if err := checkBookIdentity(target, book); err != nil {
			return nil, plan, err
		}
	}
	if !hasContent {
		return catalog[:min(len(catalog), j.Input.MaxChapters)], plan, nil
	}
	f := &plan.file
	var version int64
	err := m.DB.Read.QueryRowContext(ctx, `SELECT bc.version,f.path,f.encoding,f.size,f.modified_ns,f.sha256
		FROM book_sources s JOIN book_contents bc ON bc.book_id=s.book_id AND bc.is_current=1
		JOIN files f ON f.id=bc.file_id
		WHERE s.book_id=? AND s.source=? AND s.source_id=? AND s.complete=0`, j.Input.BookID, source.Name, source.ID).
		Scan(&version, &f.Path, &f.Encoding, &f.Size, &f.ModifiedNS, &f.SHA256)
	if err == sql.ErrNoRows {
		return nil, plan, fmt.Errorf("仅可从原书源补齐部分正文，请从书籍详情重新选择")
	}
	if err != nil {
		return nil, plan, err
	}
	if f.Encoding != "utf-8" {
		return nil, plan, ErrConflict
	}
	rows, err := m.DB.Read.QueryContext(ctx, `SELECT idx,title,start_offset,end_offset FROM chapters WHERE book_id=? AND content_version=? ORDER BY idx`, j.Input.BookID, version)
	if err != nil {
		return nil, plan, err
	}
	defer rows.Close()
	plan.previous = map[string]Chapter{}
	var end int64
	for rows.Next() {
		var c Chapter
		if err = rows.Scan(&c.Index, &c.Title, &c.Start, &c.End); err != nil {
			return nil, plan, err
		}
		if c.Index != len(plan.previous)+1 || c.Start != end || plan.previous[c.Title].Index != 0 {
			return nil, plan, fmt.Errorf("原目录存在重复章名或缺失的章节索引，无法自动补章")
		}
		plan.previous[c.Title] = c
		end = c.End
	}
	if err = rows.Err(); err != nil {
		return nil, plan, err
	}
	if len(plan.previous) == 0 || end != f.Size {
		return nil, plan, ErrConflict
	}
	selected := make([]T, 0, len(catalog))
	matched, added := 0, 0
	seen := map[string]bool{}
	for _, item := range catalog {
		name := title(item)
		if seen[name] {
			return nil, plan, fmt.Errorf("来源有重复章名「%s」，无法确定对应位置", name)
		}
		seen[name] = true
		if prior, ok := plan.previous[name]; ok {
			matched++
			if prior.Index != matched {
				return nil, plan, fmt.Errorf("原有章节顺序变化或章名不匹配，已停止补章")
			}
		} else {
			if added == j.Input.MaxChapters {
				continue
			}
			added++
		}
		selected = append(selected, item)
	}
	if matched != len(plan.previous) {
		return nil, plan, fmt.Errorf("来源目录未包含全部原有章节，已停止补章")
	}
	if added == 0 {
		return nil, plan, fmt.Errorf("原书源暂无可补齐的公开章节")
	}
	return selected, plan, nil
}

// 旧章按原始字节复制，新章取本次采集的分片。合并结果仍走原来的预览和确认流程。
func (m *Manager) assemble(ctx context.Context, j Job, book Metadata, plan collectionPlan, count int, part func(int) (string, string)) (Preview, error) {
	var p Preview
	var previous *os.File
	var err error
	hash := sha256.New()
	if len(plan.previous) > 0 {
		previous, err = m.Reader.OpenSource(plan.file.Path)
		if err != nil {
			return p, err
		}
		defer previous.Close()
	}
	name := j.ID + ".txt"
	out, err := m.Collected.OpenFile(name+".tmp", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return p, err
	}
	defer out.Close()
	chapters := make([]Chapter, 0, count)
	added := []Chapter{}
	var offset int64
	for i := 0; i < count; i++ {
		if err = ctx.Err(); err != nil {
			return p, err
		}
		title, path := part(i)
		old, exists := plan.previous[title]
		var n int64
		if exists {
			n, err = io.Copy(io.MultiWriter(out, hash), io.NewSectionReader(previous, old.Start, old.End-old.Start))
			if err == nil && n != old.End-old.Start {
				return p, ErrConflict
			}
		} else {
			f, e := m.Collected.Open(path)
			if e != nil {
				return p, e
			}
			n, err = io.Copy(out, f)
			f.Close()
		}
		if err != nil {
			return p, err
		}
		if offset+n > 512<<20 {
			return p, fmt.Errorf("合并后正文超过 512 MiB，请减少本次章节数")
		}
		c := Chapter{Index: i + 1, Title: title, Start: offset, End: offset + n}
		chapters = append(chapters, c)
		if previous != nil && !exists {
			added = append(added, c)
		}
		offset += n
	}
	if previous != nil && hex.EncodeToString(hash.Sum(nil)) != plan.file.SHA256 {
		return p, ErrConflict
	}
	if err = out.Sync(); err != nil {
		return p, err
	}
	if err = out.Close(); err != nil {
		return p, err
	}
	if err = m.Collected.Rename(name+".tmp", name); err != nil {
		return p, err
	}
	p, err = m.preview(ctx, j, Input{Metadata: book, Path: "_collected/" + name, Encoding: "utf-8", BookID: j.Input.BookID}, chapters)
	if err != nil {
		return p, err
	}
	if p.BookVersion != plan.bookVersion {
		return p, ErrConflict
	}
	if previous != nil {
		p.AddedChapters = len(added)
		p.Chapters = added[:min(len(added), 12)]
		p.Warnings = append(p.Warnings, fmt.Sprintf("保留原有 %d 章，补入 %d 章。预览仅列新增章节，确认后按原章节保留阅读位置。", len(plan.previous), len(added)))
	}
	return p, nil
}

// 在发布事务内读取最新进度。预览期间继续阅读也以确认时的位置为准。
func (m *Manager) relocateProgress(ctx context.Context, tx *sql.Tx, jobID string, p Preview) error {
	rows, err := tx.QueryContext(ctx, `SELECT r.id,r.chapter_idx,r.content_version,r.anchor,
		c.start_offset,c.end_offset,n.idx,n.start_offset,n.end_offset,f.path,f.encoding,f.size,f.modified_ns,f.sha256
		FROM reading_progress r JOIN book_contents bc ON bc.book_id=r.book_id AND bc.is_current=1
		JOIN files f ON f.id=bc.file_id
		LEFT JOIN chapters c ON c.book_id=r.book_id AND c.content_version=bc.version AND c.idx=r.chapter_idx
		LEFT JOIN job_chapters n ON n.job_id=? AND n.title=c.title
		WHERE r.book_id=?`, jobID, p.BookID)
	if err != nil {
		return err
	}
	defer rows.Close()
	type move struct {
		id              string
		idx             int64
		version, anchor sql.NullString
	}
	var changes []move
	repo := storage.NewRepository(m.DB)
	key, err := repo.Queries.WithTx(tx).ReaderKey(ctx)
	if err != nil {
		return err
	}
	api, err := httpapi.NewWithKey(repo, m.Reader, key)
	if err != nil {
		return err
	}
	for rows.Next() {
		var item move
		var before reader.File
		var old, next catalog.Chapter
		if err = rows.Scan(&item.id, &old.Index, &item.version, &item.anchor, &old.Start, &old.End, &next.Index, &next.Start, &next.End,
			&before.Path, &before.Encoding, &before.Size, &before.ModifiedNS, &before.SHA256); err != nil {
			return ErrConflict
		}
		if item.anchor.Valid {
			pos := catalog.Position{ChapterIdx: old.Index, ContentVersion: item.version.String}
			if err = json.Unmarshal([]byte(item.anchor.String), &pos.Anchor); err != nil || pos.Anchor == nil || api.RelocateBlock(p.BookID, old, next, before, p.File, &pos) != nil {
				return fmt.Errorf("无法定位原阅读位置，已保留原书。请重新打开并同步进度后重试")
			}
			anchor, _ := json.Marshal(pos.Anchor)
			item.version.String = pos.ContentVersion
			item.anchor.String = string(anchor)
		}
		item.idx = next.Index
		changes = append(changes, item)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	for _, c := range changes {
		if _, err = tx.ExecContext(ctx, `UPDATE reading_progress SET chapter_idx=?,content_version=?,anchor=?,revision=revision+1 WHERE id=?`, c.idx, c.version, c.anchor, c.id); err != nil {
			return err
		}
	}
	return nil
}
