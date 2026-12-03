package management

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func uploadParts(t *testing.T, metadata UploadMetadata, text []byte, cover []byte) *multipart.Reader {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	raw, _ := json.Marshal(metadata)
	w.WriteField("metadata", string(raw))
	f, _ := w.CreateFormFile("txt", "book.txt")
	f.Write(text)
	if cover != nil {
		f, _ := w.CreateFormFile("cover", "cover.png")
		f.Write(cover)
	}
	w.Close()
	return multipart.NewReader(&body, w.Boundary())
}

func uploadImage(t *testing.T) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 600, 800))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestCoverDownloadKeepsManualCoverBoundDuringFetch(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	if _, err := m.DB.Write.Exec(`INSERT INTO books VALUES(1,'书名','作者','','','','','APPROVED',NULL,NULL,NULL,0,0,0,0,0);INSERT INTO rating_snapshots VALUES(1,0,0,0,0,0,0,0,0)`); err != nil {
		t.Fatal(err)
	}
	manual, err := thumbnail(uploadImage(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := writeOnce(m.Covers, "manual.jpg", manual); err != nil {
		t.Fatal(err)
	}
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host == "m.qidian.com" {
			return response(200, page(map[string]any{"bookInfo": map[string]any{"records": []any{map[string]any{"bid": 4, "bName": "书名", "bAuth": "作者"}}}})), nil
		}
		// Simulate the uploaded cover being confirmed while the provider fetch
		// is in flight. The download must not replace that newer selection.
		if _, err := m.DB.Write.Exec(`INSERT INTO cover_assets VALUES(1,'manual.jpg','upload:sha256:manual',1)`); err != nil {
			t.Fatal(err)
		}
		return response(200, manual), nil
	})
	j := enqueue(t, m, "cover", Input{BookID: 1})
	m.RunOne(ctx)
	state(t, m, j.ID, "failed")
	var selected string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=1`).Scan(&selected); err != nil || selected != "manual.jpg" {
		t.Fatal("provider overwrote the manual cover", selected, err)
	}
}

func TestUploadPreviewConfirmCoverAndUncertainRetry(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	first := []byte("公告\n这是已验证的附加内容。\n第999章 这是正文中的一行而非章名\n\n")
	text := append(append([]byte{}, first...), []byte("第1章 正文\n正文故事。\n")...)
	cover := uploadImage(t)
	metadata := UploadMetadata{Metadata: Metadata{Title: "上传书", Author: "作者", Intro: "部分下载；缺第2章"}, Encoding: "utf-8", TextSHA256: hashBytes(text), CoverSHA256: hashBytes(cover), Chapters: []Chapter{
		{Index: 1, Title: "公告", Start: 0, End: int64(len(first))},
		{Index: 2, Title: "第1章 正文", Start: int64(len(first)), End: int64(len(text))},
	}}
	j, err := m.Upload(ctx, uploadParts(t, metadata, text, cover))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := m.Reader.Inspect(j.Input.Path, "utf-8")
	retry, err := m.Upload(ctx, uploadParts(t, metadata, text, cover))
	after, _ := m.Reader.Inspect(j.Input.Path, "utf-8")
	if err != nil || j.ID != retry.ID || before != after {
		t.Fatal("retry changed file/job", err, j.ID, retry.ID)
	}
	m.RunOne(ctx)
	j = state(t, m, j.ID, "review")
	var p Preview
	if err := json.Unmarshal(j.Result, &p); err != nil || p.ChapterCount != 2 || p.Chapters[0].Title != "公告" || p.Cover == nil {
		t.Fatalf("preview %+v %v", p, err)
	}
	var count int
	m.DB.Read.QueryRow(`SELECT (SELECT count(*) FROM books)+(SELECT count(*) FROM cover_assets)`).Scan(&count)
	if count != 0 {
		t.Fatal("upload published before confirmation")
	}
	// A new manager can confirm solely from the durable job and staged assets.
	resumed, err := Open(m.DB, m.Reader, m.Novels, m.Covers.Name(), m.Collected.Name())
	if err != nil {
		t.Fatal(err)
	}
	defer resumed.Close()
	if err := resumed.Action(ctx, j.ID, "confirm"); err != nil {
		t.Fatal(err)
	}
	resumed.RunOne(ctx)
	j = state(t, resumed, j.ID, "completed")
	json.Unmarshal(j.Result, &p)
	var actual string
	resumed.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=?`, p.BookID).Scan(&actual)
	if actual != p.Cover.Path {
		t.Fatal("cover not bound atomically", actual)
	}
	f, media, err := resumed.Cover(ctx, p.BookID)
	if err != nil || media != "image/jpeg" {
		t.Fatal(media, err)
	}
	f.Close()
	retry, err = resumed.Upload(ctx, uploadParts(t, metadata, text, cover))
	if err != nil || retry.ID != j.ID || retry.Status != "completed" {
		t.Fatal("lost receipt retry", retry, err)
	}
	resumed.DB.Read.QueryRow(`SELECT count(*) FROM books`).Scan(&count)
	if count != 1 {
		t.Fatal("duplicate publication", count)
	}
}

func TestUploadRejectsChangedAssetsBeforePublication(t *testing.T) {
	for _, change := range []string{"txt", "cover"} {
		t.Run(change, func(t *testing.T) {
			m, _ := fixture(t)
			ctx := context.Background()
			j, err := m.Upload(ctx, uploadParts(t, UploadMetadata{Metadata: Metadata{Title: "书"}, Encoding: "utf-8"}, []byte("第一章\n正文\n"), uploadImage(t)))
			if err != nil {
				t.Fatal(err)
			}
			m.RunOne(ctx)
			j = state(t, m, j.ID, "review")
			if change == "txt" {
				os.WriteFile(filepath.Join(m.Collected.Name(), strings.TrimPrefix(j.Input.Path, "_collected/")), []byte("变化\n"), 0600)
			} else {
				os.WriteFile(filepath.Join(m.Covers.Name(), j.Input.Upload.Cover.Path), []byte("bad image"), 0600)
			}
			if err := m.Action(ctx, j.ID, "confirm"); err != nil {
				t.Fatal(err)
			}
			m.RunOne(ctx)
			state(t, m, j.ID, "failed")
			var count int
			m.DB.Read.QueryRow(`SELECT (SELECT count(*) FROM books)+(SELECT count(*) FROM cover_assets)`).Scan(&count)
			if count != 0 {
				t.Fatal("changed assets published", count)
			}
		})
	}
}

func TestStructuredUploadFailsWhenPreviewCannotStoreChapters(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	txt := []byte("第一章\n正文\n")
	metadata := UploadMetadata{
		Metadata: Metadata{Title: "结构化导入"}, Encoding: "utf-8", TextSHA256: hashBytes(txt),
		Chapters: []Chapter{{Index: 1, Title: "第一章", End: int64(len(txt))}},
	}
	j, err := m.Upload(ctx, uploadParts(t, metadata, txt, nil))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.DB.Write.Exec(`CREATE TRIGGER fail_job_chapters BEFORE INSERT ON job_chapters BEGIN SELECT RAISE(ABORT, '章节暂存写入失败'); END`); err != nil {
		t.Fatal(err)
	}
	m.RunOne(ctx)
	failed := state(t, m, j.ID, "failed")
	if !strings.Contains(failed.Message, "章节暂存写入失败") {
		t.Fatal(failed.Message)
	}
	if err := m.Action(ctx, j.ID, "confirm"); err != ErrConflict {
		t.Fatalf("confirm accepted a failed preview: %v", err)
	}
	var count int
	if err := m.DB.Read.QueryRow(`SELECT (SELECT count(*) FROM books)+(SELECT count(*) FROM job_chapters)`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("failed preview left %d rows: %v", count, err)
	}
}

func TestStructuredUploadConfirmRollsBackWhenChapterCountChanges(t *testing.T) {
	for _, keep := range []int{0, 1} {
		t.Run(fmt.Sprintf("remaining=%d", keep), func(t *testing.T) {
			m, _ := fixture(t)
			ctx := context.Background()
			txt := []byte("甲\n乙\n")
			split := int64(len("甲\n"))
			metadata := UploadMetadata{
				Metadata: Metadata{Title: "结构化导入"}, Encoding: "utf-8", TextSHA256: hashBytes(txt),
				Chapters: []Chapter{{Index: 1, Title: "甲", End: split}, {Index: 2, Title: "乙", Start: split, End: int64(len(txt))}},
			}
			j, err := m.Upload(ctx, uploadParts(t, metadata, txt, nil))
			if err != nil {
				t.Fatal(err)
			}
			m.RunOne(ctx)
			state(t, m, j.ID, "review")
			if _, err := m.DB.Write.Exec(`DELETE FROM job_chapters WHERE job_id=? AND idx>?`, j.ID, keep); err != nil {
				t.Fatal(err)
			}
			if err := m.Action(ctx, j.ID, "confirm"); err != nil {
				t.Fatal(err)
			}
			m.RunOne(ctx)
			if failed := state(t, m, j.ID, "failed"); failed.Message != ErrConflict.Error() {
				t.Fatal(failed.Message)
			}
			var count int
			if err := m.DB.Read.QueryRow(`SELECT (SELECT count(*) FROM books)+(SELECT count(*) FROM files)+(SELECT count(*) FROM book_contents)+(SELECT count(*) FROM chapters)`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("partial publication left %d rows: %v", count, err)
			}
		})
	}
}

func TestUploadAfterTerminalJobRestagesAssetsAndQueuesNewJob(t *testing.T) {
	for _, terminal := range []string{"cancelled", "failed"} {
		t.Run(terminal, func(t *testing.T) {
			m, _ := fixture(t)
			ctx := context.Background()
			txt, cover := []byte("第一章\n正文\n"), uploadImage(t)
			metadata := UploadMetadata{
				Metadata: Metadata{Title: "重传书"}, Encoding: "utf-8", TextSHA256: hashBytes(txt),
				Chapters: []Chapter{{Index: 1, Title: "第一章", End: int64(len(txt))}},
			}
			upload := func() Job {
				t.Helper()
				j, err := m.Upload(ctx, uploadParts(t, metadata, txt, cover))
				if err != nil {
					t.Fatal(err)
				}
				return j
			}
			old := upload()
			name := strings.TrimPrefix(old.Input.Path, "_collected/")
			before, err := m.Reader.Inspect(old.Input.Path, "utf-8")
			if err != nil {
				t.Fatal(err)
			}
			if terminal == "cancelled" {
				if err := m.Action(ctx, old.ID, "cancel"); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := m.Collected.WriteFile(old.Input.Upload.IndexPath, []byte("坏索引"), 0600); err != nil {
					t.Fatal(err)
				}
				m.RunOne(ctx)
				state(t, m, old.ID, "failed")
				report, err := m.CleanupStaging(ctx)
				if err != nil || report.RemovedFiles != 2 {
					t.Fatalf("cleanup: %+v, %v", report, err)
				}
				if err := m.Covers.Remove(old.Input.Upload.Cover.Path); err != nil {
					t.Fatal(err)
				}
			}
			retry := upload()
			if retry.ID == old.ID || retry.Status != "queued" || retry.Input.Path != old.Input.Path {
				t.Fatalf("old %s; retry %+v", old.ID, retry)
			}
			state(t, m, old.ID, terminal)
			if actual, err := m.Collected.ReadFile(name); err != nil || !bytes.Equal(actual, txt) {
				t.Fatalf("restaged TXT: %q, %v", actual, err)
			}
			if terminal == "cancelled" {
				if after, err := m.Reader.Inspect(retry.Input.Path, "utf-8"); err != nil || after != before {
					t.Fatalf("intact TXT was rewritten: %+v, %v", after, err)
				}
			}
			if p, err := m.previewImport(ctx, retry); err != nil || p.ChapterCount != 1 || p.Cover == nil {
				t.Fatalf("restaged preview: %+v, %v", p, err)
			}
		})
	}
}

func TestUploadRejectsBadInputAndRemovesIncomingFiles(t *testing.T) {
	for _, scenario := range []string{"empty", "encoding", "bad-cover", "large-cover", "txt-hash", "cover-hash", "index-gap", "unbound-index"} {
		t.Run(scenario, func(t *testing.T) {
			m, _ := fixture(t)
			text := []byte("第一章\n正文。\n")
			metadata := UploadMetadata{Metadata: Metadata{Title: "书"}, Encoding: "utf-8"}
			var cover []byte
			switch scenario {
			case "empty":
				text = nil
			case "encoding":
				metadata.Encoding = "utf-16"
			case "bad-cover":
				cover = []byte("<svg/>")
			case "large-cover":
				cover = make([]byte, MaxUploadCover+1)
			case "txt-hash":
				metadata.TextSHA256 = strings.Repeat("0", 64)
			case "cover-hash":
				metadata.CoverSHA256 = strings.Repeat("0", 64)
			case "index-gap":
				metadata.TextSHA256 = hashBytes(text)
				metadata.Chapters = []Chapter{{Index: 1, Title: "章", Start: 1, End: int64(len(text))}}
			case "unbound-index":
				metadata.Chapters = []Chapter{{Index: 1, Title: "章", Start: 0, End: int64(len(text))}}
			}
			if _, err := m.Upload(context.Background(), uploadParts(t, metadata, text, cover)); err == nil {
				t.Fatal("bad upload accepted")
			}
			files, _ := filepath.Glob(filepath.Join(m.Collected.Name(), "incoming-*"))
			if len(files) != 0 {
				t.Fatal("incomplete files retained", files)
			}
			var count int
			m.DB.Read.QueryRow(`SELECT count(*) FROM library_jobs`).Scan(&count)
			if count != 0 {
				t.Fatal("bad upload queued")
			}
		})
	}
}
