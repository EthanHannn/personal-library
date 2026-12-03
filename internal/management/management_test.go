package management

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EthanHannn/personal-library/internal/reader"
	"github.com/EthanHannn/personal-library/internal/storage"
	"golang.org/x/text/encoding/simplifiedchinese"
)

func fixture(t *testing.T) (*Manager, string) {
	t.Helper()
	ctx := context.Background()
	base := t.TempDir()
	dbPath := filepath.Join(base, "library.db")
	if err := storage.Migrate(ctx, dbPath); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, dir := range []string{"novels", "covers", "collected"} {
		if err := os.Mkdir(filepath.Join(base, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	r, err := reader.Open(filepath.Join(base, "novels"), 2, filepath.Join(base, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	m, err := Open(db, r, filepath.Join(base, "novels"), filepath.Join(base, "covers"), filepath.Join(base, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Close)
	m.Remote.Interval = 0
	return m, base
}
func state(t *testing.T, m *Manager, id, want string) Job {
	t.Helper()
	j, err := m.Job(context.Background(), id)
	if err != nil || j.Status != want {
		t.Fatalf("job %+v err=%v; want %s", j, err, want)
	}
	return j
}
func enqueue(t *testing.T, m *Manager, kind string, in Input) Job {
	t.Helper()
	j, err := m.Enqueue(context.Background(), kind, in)
	if err != nil {
		t.Fatal(err)
	}
	return j
}
func file(t *testing.T, base, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(base, "novels", name), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestTXTPreviewConfirmAndDuplicate(t *testing.T) {
	for _, encoding := range []string{"utf-8", "gb18030"} {
		t.Run(encoding, func(t *testing.T) {
			m, base := fixture(t)
			ctx := context.Background()
			text := "说明\r\n第一章 开始\r\n春天的正文。\r\n第二章 结束\r\n结束。"
			raw := []byte(text)
			if encoding == "gb18030" {
				var err error
				raw, err = simplifiedchinese.GB18030.NewEncoder().Bytes(raw)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				raw = append([]byte{0xef, 0xbb, 0xbf}, raw...)
			}
			file(t, base, "novel.txt", raw)
			in := Input{Metadata: Metadata{Title: "书", Author: "作者"}, Path: "novel.txt", Encoding: encoding}
			j := enqueue(t, m, "import", in)
			duplicate := enqueue(t, m, "import", in)
			if duplicate.ID != j.ID {
				t.Fatal("active import not deduplicated")
			}
			m.RunOne(ctx)
			j = state(t, m, j.ID, "review")
			var p Preview
			if err := json.Unmarshal(j.Result, &p); err != nil {
				t.Fatal(err)
			}
			if p.ChapterCount != 3 || p.Chapters[0].Title != "卷首" || p.Chapters[1].Title != "第一章 开始" {
				t.Fatalf("chapter boundaries %+v", p)
			}
			var count int
			m.DB.Read.QueryRow(`SELECT count(*) FROM books`).Scan(&count)
			if count != 0 {
				t.Fatal("preview published book")
			}
			for range 2 {
				if err := m.Action(ctx, j.ID, "confirm"); err != nil {
					t.Fatal(err)
				}
			}
			m.RunOne(ctx)
			j = state(t, m, j.ID, "completed")
			if err := json.Unmarshal(j.Result, &p); err != nil {
				t.Fatal(err)
			}
			if err := m.Action(ctx, j.ID, "confirm"); err != nil {
				t.Fatal("acknowledgement retry", err)
			}
			_, c, f, err := storage.NewRepository(m.DB).Chapter(ctx, p.BookID, 2)
			if err != nil {
				t.Fatal(err)
			}
			block, err := m.Reader.Read(ctx, f, c.Start, c.End, c.Start, 4096)
			if err != nil || !strings.Contains(block.Text, "春天的正文") || strings.Contains(block.Text, "第二章") {
				t.Fatal(block, err)
			}
			j2 := enqueue(t, m, "import", in)
			m.RunOne(ctx)
			state(t, m, j2.ID, "review")
			m.Action(ctx, j2.ID, "confirm")
			m.RunOne(ctx)
			state(t, m, j2.ID, "failed")
			m.DB.Read.QueryRow(`SELECT count(*) FROM books`).Scan(&count)
			if count != 1 {
				t.Fatal("duplicate publication", count)
			}
		})
	}
}
func TestChangedFileAndBackfillPreserveHistory(t *testing.T) {
	m, base := fixture(t)
	ctx := context.Background()
	raw := []byte("第一章 初始\n原始正文\n")
	file(t, base, "novel.txt", raw)
	if _, err := m.DB.Write.Exec(`INSERT INTO books VALUES(42,'书','作者','主类','副类','','简介','APPROVED',NULL,NULL,'not-uploaded.txt',1,0,0,0,10);
INSERT INTO rating_snapshots VALUES(42,100,850,8.5,50,25,20,3,2);
INSERT INTO book_contents VALUES(42,1,NULL,0);
INSERT INTO chapters VALUES(7000,42,1,1,'旧目录',0,1000);`); err != nil {
		t.Fatal(err)
	}
	j := enqueue(t, m, "import", Input{Metadata: Metadata{Title: "书", Author: "作者"}, Path: "novel.txt", Encoding: "utf-8", BookID: 42})
	m.RunOne(ctx)
	state(t, m, j.ID, "review")
	info, _ := os.Stat(filepath.Join(base, "novels", "novel.txt"))
	file(t, base, "novel.txt", bytes.Replace(raw, []byte("原始"), []byte("修改"), 1))
	os.Chtimes(filepath.Join(base, "novels", "novel.txt"), info.ModTime(), info.ModTime())
	m.Action(ctx, j.ID, "confirm")
	m.RunOne(ctx)
	state(t, m, j.ID, "failed")
	var has int
	var score float64
	m.DB.Read.QueryRow(`SELECT has_content,score FROM books JOIN rating_snapshots ON book_id=id WHERE id=42`).Scan(&has, &score)
	if has != 0 || score != 8.5 {
		t.Fatal("history changed", has, score)
	}
	if _, err := m.DB.Write.Exec(`UPDATE library_jobs SET next_at=0 WHERE id=?`, j.ID); err != nil {
		t.Fatal(err)
	}
	m.Action(ctx, j.ID, "retry")
	m.RunOne(ctx)
	state(t, m, j.ID, "review")
	m.Action(ctx, j.ID, "confirm")
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	m.DB.Read.QueryRow(`SELECT has_content,score FROM books JOIN rating_snapshots ON book_id=id WHERE id=42`).Scan(&has, &score)
	if has != 1 || score != 8.5 {
		t.Fatal("backfill changed score", has, score)
	}
	var archived, current int
	if err := m.DB.Read.QueryRow(`SELECT (SELECT count(*) FROM chapters WHERE id=7000 AND content_version=1 AND title='旧目录'),(SELECT version FROM book_contents WHERE book_id=42 AND is_current=1)`).Scan(&archived, &current); err != nil || archived != 1 || current != 2 {
		t.Fatal("backfill overwrote the unavailable index", archived, current, err)
	}
	_, chapter, _, err := storage.NewRepository(m.DB).Chapter(ctx, 42, 1)
	if err != nil || chapter.Title == "旧目录" {
		t.Fatal("backfill did not publish the new index", chapter, err)
	}
}

type transport func(*http.Request) (*http.Response, error)

func (fn transport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }
func response(status int, data []byte) *http.Response {
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(bytes.NewReader(data))}
}
func page(v any) []byte {
	b, _ := json.Marshal(map[string]any{"pageContext": map[string]any{"pageProps": map[string]any{"pageData": v}}})
	return []byte(`<script id="vite-plugin-ssr_pageContext">` + string(b) + `</script>`)
}

func TestQidianResumesPublicChaptersAndMarksPartial(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	calls := map[string]int{}
	fail := true
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls[r.URL.Path]++
		switch r.URL.Path {
		case "/book/123/":
			return response(200, page(map[string]any{"bookInfo": map[string]any{"bookId": 123, "bookName": "测试采集", "authorName": "作者", "desc": "<p>简介</p>"}})), nil
		case "/book/123/catalog/":
			return response(200, page(map[string]any{"bookId": 123, "chapterTotalCnt": 3, "vs": []any{map[string]any{"vS": 0, "cs": []any{map[string]any{"id": 10, "cN": "开始"}, map[string]any{"id": 11, "cN": "继续"}}}, map[string]any{"vS": 1, "cs": []any{map[string]any{"id": 12, "cN": "付费"}}}}})), nil
		case "/chapter/123/10/", "/chapter/123/11/":
			if strings.Contains(r.URL.Path, "/11/") && fail {
				return response(429, []byte("limited")), nil
			}
			id := 10
			if strings.Contains(r.URL.Path, "/11/") {
				id = 11
			}
			return response(200, page(map[string]any{"bookInfo": map[string]any{"bookId": 123}, "chapterInfo": map[string]any{"chapterId": id, "vipStatus": 0, "price": 0, "content": "<p>测试正文</p><p>第一章 这是正文中提到的标题</p>"}})), nil
		default:
			t.Fatal("unexpected remote request", r.URL)
			return nil, nil
		}
	})
	j := enqueue(t, m, "collect", Input{URL: "https://www.qidian.com/book/123/", MaxChapters: 10})
	m.RunOne(ctx)
	j = state(t, m, j.ID, "failed")
	if j.NextAt <= time.Now().UnixMilli() {
		t.Fatal("429 did not persist cooldown")
	}
	if !strings.Contains(string(j.Result), `"downloaded":1`) {
		t.Fatal("checkpoint not exposed", string(j.Result))
	}
	// Recreate the client and clear the simulated cooldown as if it elapsed.
	fail = false
	m.DB.Write.Exec(`UPDATE source_cooldowns SET next_at=0;UPDATE library_jobs SET next_at=0`)
	m.Action(ctx, j.ID, "retry")
	m.RunOne(ctx)
	j = state(t, m, j.ID, "review")
	var p Preview
	json.Unmarshal(j.Result, &p)
	if p.ChapterCount != 2 || p.Source == nil || p.Source.Complete || p.Source.SkippedPaid != 1 || len(p.Warnings) == 0 {
		t.Fatalf("partial result %+v", p)
	}
	if calls["/chapter/123/10/"] != 1 || calls["/book/123/"] != 1 || calls["/chapter/123/11/"] != 2 {
		t.Fatal("checkpoint not resumed", calls)
	}
	m.Action(ctx, j.ID, "confirm")
	m.RunOne(ctx)
	j = state(t, m, j.ID, "completed")
	json.Unmarshal(j.Result, &p)
	staging := []string{j.ID + ".10.part", j.ID + ".11.part", j.ID + ".json"}
	var stagedBytes int64
	for _, name := range staging {
		info, err := m.Collected.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		stagedBytes += info.Size()
	}
	published, err := m.Collected.ReadFile(j.ID + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	report, err := m.CleanupStaging(ctx)
	if err != nil || report.RemovedFiles != len(staging) || report.FreedBytes != stagedBytes {
		t.Fatalf("已完成采集的清理结果为 %+v，期望释放 %d 字节：%v", report, stagedBytes, err)
	}
	for _, name := range staging {
		if _, err := m.Collected.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("暂存文件 %s 未删除：%v", name, err)
		}
	}
	if after, err := m.Collected.ReadFile(j.ID + ".txt"); err != nil || !bytes.Equal(after, published) {
		t.Fatalf("清理后正式正文已变化：%v", err)
	}
	_, c, f, err := storage.NewRepository(m.DB).Chapter(ctx, p.BookID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if block, err := m.Reader.Read(ctx, f, c.Start, c.End, c.Start, 4096); err != nil || !strings.Contains(block.Text, "正文中") {
		t.Fatal(block, err)
	}
}

func TestQidianStopsCollectingWhenSourceIsDisabled(t *testing.T) {
	m, _ := fixture(t)
	ctx := t.Context()
	source, err := m.Source(ctx, "qidian")
	if err != nil {
		t.Fatal(err)
	}
	j := enqueue(t, m, "collect", Input{URL: "https://m.qidian.com/book/123/", MaxChapters: 2})
	checkpoint := j.ID + ".json"
	initial := capture{
		Metadata: Metadata{Title: "测试采集", Author: "作者"},
		Source:   Source{Name: "qidian", ID: "123", URL: j.Input.URL, Total: 2, Downloaded: 2, Complete: true},
		Chapters: []collectedChapter{{ID: 10, Title: "开始"}, {ID: 11, Title: "继续"}},
	}
	raw, err := json.Marshal(initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeAtomic(m.Collected, checkpoint, raw); err != nil {
		t.Fatal(err)
	}
	var requests []string
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		requests = append(requests, r.URL.Path)
		if r.URL.Path != "/chapter/123/10/" {
			return nil, fmt.Errorf("停用后仍请求：%s", r.URL.Path)
		}
		if _, err := m.SaveSource(ctx, source.ID, source.Version, false, source.Config); err != nil {
			return nil, err
		}
		return response(200, page(map[string]any{
			"bookInfo":    map[string]any{"bookId": 123},
			"chapterInfo": map[string]any{"chapterId": 10, "vipStatus": 0, "content": "<p>已抓取正文</p>"},
		})), nil
	})
	m.RunOne(ctx)
	j = state(t, m, j.ID, "failed")
	if !strings.Contains(j.Message, "书源已停用") || len(requests) != 1 {
		t.Fatalf("停用后的任务消息为 %q，请求为 %v", j.Message, requests)
	}
	raw, err = m.Collected.ReadFile(checkpoint)
	if err != nil {
		t.Fatal(err)
	}
	var saved capture
	if err := json.Unmarshal(raw, &saved); err != nil || len(saved.Chapters) != 2 || saved.Chapters[0].Hash == "" || saved.Chapters[1].Hash != "" {
		t.Fatalf("章节检查点未保留：%s，%v", raw, err)
	}
	part, err := m.Collected.ReadFile(j.ID + ".10.part")
	if err != nil || !bytes.Contains(part, []byte("已抓取正文")) || hashBytes(part) != saved.Chapters[0].Hash {
		t.Fatalf("已采集分片未保留：%s，%v", part, err)
	}
	queued := Job{ID: "new-qidian-job", Input: j.Input}
	if _, err := m.collect(ctx, queued); err == nil || !strings.Contains(err.Error(), "书源已停用") || len(requests) != 1 {
		t.Fatalf("已停用书源仍执行采集：%v，请求为 %v", err, requests)
	}
}

func TestOnlineBackfillChecksIdentityAndPreservesMetadata(t *testing.T) {
	for _, tc := range []struct {
		name, stage, title, author, mismatch string
	}{
		{"preview rejects different title", "preview", "甲书", "来源作者", "书名"},
		{"preview rejects different author", "preview", "乙书", "另一作者", "作者"},
		{"confirm rejects changed title", "confirm", "甲书", "来源作者", "书名"},
		{"confirm rejects changed author", "confirm", "乙书", "另一作者", "作者"},
		{"preserves existing metadata and fills empty fields", "", " 乙书 ", " 来源作者 ", ""},
		{"keeps an empty original author", "", "乙书", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := fixture(t)
			ctx := context.Background()
			title, author := tc.title, tc.author
			if tc.stage == "confirm" {
				title, author = "乙书", "来源作者"
			}
			if _, err := m.DB.Write.Exec(`INSERT INTO books VALUES(42,?,?,'原分类',' ','','原简介','APPROVED',NULL,NULL,NULL,0,0,0,0,10)`, title, author); err != nil {
				t.Fatal(err)
			}
			m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
				switch r.URL.Path {
				case "/book/123/":
					return response(200, page(map[string]any{"bookInfo": map[string]any{
						"bookId": 123, "bookName": "乙书", "authorName": "来源作者", "chanName": "来源分类", "subCateName": "来源子类", "desc": "<p>来源简介</p>",
					}})), nil
				case "/book/123/catalog/":
					return response(200, []byte(`<script id="vite-plugin-ssr_pageContext">{"pageContext":{"pageProps":{"pageData":{"bookId":123,"chapterTotalCnt":1,"vs":[{"vS":0,"cs":[{"id":10,"cN":"开始"}]}]}}}}</script>`)), nil
				case "/chapter/123/10/":
					return response(200, page(map[string]any{"bookInfo": map[string]any{"bookId": 123}, "chapterInfo": map[string]any{
						"chapterId": 10, "vipStatus": 0, "price": 0, "content": "<p>测试正文</p>",
					}})), nil
				default:
					t.Fatal("unexpected remote request", r.URL)
					return nil, nil
				}
			})
			j := enqueue(t, m, "collect", Input{BookID: 42, URL: "https://www.qidian.com/book/123/", MaxChapters: 1})
			m.RunOne(ctx)
			if tc.stage != "preview" {
				state(t, m, j.ID, "review")
				if tc.stage == "confirm" {
					// 保留书目版本，单独验证确认事务会重新核对身份。
					if _, err := m.DB.Write.Exec(`UPDATE books SET title=?,author=? WHERE id=42`, tc.title, tc.author); err != nil {
						t.Fatal(err)
					}
				}
				if err := m.Action(ctx, j.ID, "confirm"); err != nil {
					t.Fatal(err)
				}
				m.RunOne(ctx)
			}
			var actual Metadata
			var has, chapters int
			if err := m.DB.Read.QueryRow(`SELECT title,author,tag1,tag2,intro,has_content,(SELECT count(*) FROM chapters WHERE book_id=42) FROM books WHERE id=42`).
				Scan(&actual.Title, &actual.Author, &actual.Tag1, &actual.Tag2, &actual.Intro, &has, &chapters); err != nil {
				t.Fatal(err)
			}
			if tc.mismatch != "" {
				failed := state(t, m, j.ID, "failed")
				if !strings.Contains(failed.Message, tc.mismatch+"与目标书目不符") || has != 0 || chapters != 0 {
					t.Fatalf("mismatched backfill: %q, has=%d, chapters=%d", failed.Message, has, chapters)
				}
				return
			}
			state(t, m, j.ID, "completed")
			want := Metadata{Title: tc.title, Author: tc.author, Tag1: "原分类", Tag2: "来源子类", Intro: "原简介"}
			if actual != want || has != 1 || chapters != 1 {
				t.Fatalf("metadata %+v, want %+v; has=%d, chapters=%d", actual, want, has, chapters)
			}
		})
	}
}

func TestRealCoverMatchingValidationAndPreservation(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	m.DB.Write.Exec(`INSERT INTO books VALUES(1,'书名','作者','','','','','APPROVED',NULL,NULL,NULL,0,0,0,0,0);INSERT INTO rating_snapshots VALUES(1,0,0,0,0,0,0,0,0)`)
	img := image.NewRGBA(image.Rect(0, 0, 600, 900))
	img.Set(1, 1, color.White)
	var b bytes.Buffer
	png.Encode(&b, img)
	calls := 0
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host == "m.qidian.com" {
			return response(200, page(map[string]any{"bookInfo": map[string]any{"records": []any{map[string]any{"bid": 3, "bName": "书名", "bAuth": "别人"}, map[string]any{"bid": 4, "bName": "《书名》", "bAuth": "作者"}}}})), nil
		}
		if r.URL.Host != "bookcover.yuewen.com" || !strings.Contains(r.URL.Path, "/4/") {
			t.Fatal("wrong identity image", r.URL)
		}
		return response(200, b.Bytes()), nil
	})
	j := enqueue(t, m, "cover", Input{BookID: 1})
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	f, media, err := m.Cover(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, err := image.DecodeConfig(f)
	f.Close()
	if err != nil || media != "image/jpeg" || cfg.Width != 450 || cfg.Height != 675 {
		t.Fatal(cfg, media, err)
	}
	j = enqueue(t, m, "cover", Input{BookID: 1})
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	if calls != 2 {
		t.Fatal("existing cover replaced", calls)
	}
	var original string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=1`).Scan(&original); err != nil {
		t.Fatal(err)
	}
	// Only an explicit refresh may replace an existing image.
	b.Reset()
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 120, 180)))
	j = enqueue(t, m, "cover", Input{BookID: 1, Refresh: true})
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	var refreshed string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=1`).Scan(&refreshed); err != nil || refreshed == original || calls != 4 {
		t.Fatal("explicit refresh did not publish the new cover", refreshed, calls, err)
	}
	// Unavailable providers must leave the last valid image selected.
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) { return nil, fmt.Errorf("offline") })
	j = enqueue(t, m, "cover", Input{BookID: 1, Refresh: true})
	m.RunOne(ctx)
	state(t, m, j.ID, "failed")
	var preserved string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=1`).Scan(&preserved); err != nil || preserved != refreshed {
		t.Fatal("failed refresh changed the current cover", preserved, err)
	}
	f, _, err = m.Cover(ctx, 1)
	if err != nil {
		t.Fatal("failed refresh lost the cover", err)
	}
	f.Close()
	for _, raw := range []string{"http://m.qidian.com/", "https://m.qidian.com.evil.test/", "https://127.0.0.1/a", "https://m.qidian.com:123/a", "https://x@m.qidian.com/a"} {
		u, _ := url.Parse(raw)
		if allowedURL(u) {
			t.Fatal("unsafe URL", raw)
		}
	}
	if _, err := thumbnail([]byte("<html>blocked</html>")); err == nil {
		t.Fatal("html accepted as image")
	}
	if _, err := qidianCover(page(map[string]any{"bookInfo": map[string]any{"records": []any{map[string]any{"bid": 1, "bName": "书名", "bAuth": "别人"}}}}), Metadata{Title: "书名", Author: "作者"}); err != nil {
		t.Fatal(err)
	}
}

func TestCoverLooseMatchCooldownBypassSourceFallbackAndSetCover(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	if !matched(Metadata{Title: "凡人修仙传（精校版）", Author: "忘语"}, "凡人修仙传", "[中] 忘语 著") {
		t.Fatal("expected normalized cover identity match")
	}
	if matched(Metadata{Title: "凡人修仙传", Author: "忘语"}, "凡人修仙传", "别人") {
		t.Fatal("matched wrong author")
	}
	if _, err := m.DB.Write.Exec(`INSERT INTO books VALUES(10,'自定义封面书','作者丙','','','','','APPROVED',NULL,NULL,NULL,0,0,0,0,0);INSERT INTO rating_snapshots VALUES(10,0,0,0,0,0,0,0,0)`); err != nil {
		t.Fatal(err)
	}
	// Simulate an old failed 30-day cooldown job; manual Refresh=true must enqueue with next_at=0.
	future := time.Now().Add(20 * 24 * time.Hour).UnixMilli()
	if _, err := m.DB.Write.Exec(`INSERT INTO library_jobs(id,kind,dedupe,status,payload,next_at,created_at,updated_at) VALUES('old-fail','cover','10','failed','{}',?,1,1)`, future); err != nil {
		t.Fatal(err)
	}
	tpl := SourceTemplates()[0].Config
	tpl.Book.Cover = attr(`meta[property="og:image"]`, "content")
	if _, err := m.SaveSource(ctx, "", 0, true, tpl); err != nil {
		t.Fatal(err)
	}
	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 120, 180))
	img.Set(1, 1, color.White)
	_ = png.Encode(&imgBuf, img)
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "m.qidian.com", "book.qq.com", "book.douban.com":
			return response(200, []byte(`[]`)), nil
		case "example.com":
			if strings.HasPrefix(r.URL.Path, "/search") {
				return response(200, []byte(`<div class="book"><a class="title" href="/book">自定义封面书</a><span class="author">作者丙</span></div>`)), nil
			}
			if r.URL.Path == "/book" {
				return response(200, []byte(`<meta property="og:image" content="/cover.png"><h1>自定义封面书</h1><span class="author">作者丙</span>`)), nil
			}
			if r.URL.Path == "/cover.png" {
				return response(200, imgBuf.Bytes()), nil
			}
		}
		return response(404, nil), nil
	})
	j := enqueue(t, m, "cover", Input{BookID: 10, Refresh: true})
	if j.NextAt != 0 {
		t.Fatalf("manual refresh inherited stale cooldown: %d", j.NextAt)
	}
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	var firstPath string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=10`).Scan(&firstPath); err != nil || firstPath == "" {
		t.Fatalf("fallback cover not saved: %v", err)
	}
	// Replace via SetCover and ensure old file is cleaned up.
	var imgBuf2 bytes.Buffer
	img2 := image.NewRGBA(image.Rect(0, 0, 200, 300))
	img2.Set(2, 2, color.Black)
	_ = png.Encode(&imgBuf2, img2)
	if _, err := m.SetCover(ctx, 10, imgBuf2.Bytes()); err != nil {
		t.Fatal(err)
	}
	var secondPath string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=10`).Scan(&secondPath); err != nil || secondPath == firstPath {
		t.Fatalf("SetCover did not update path: %q vs %q err=%v", secondPath, firstPath, err)
	}
	if f, err := m.Covers.Open(firstPath); err == nil {
		f.Close()
		t.Fatalf("old cover %s was not removed", firstPath)
	}
}

func TestCoverCleanupPreservesReactivatedAsset(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	const bookID = 42
	if _, err := m.DB.Write.Exec(`INSERT INTO books(id,title,author,tag1,tag2,size,intro,status,chapter_count,word_count,has_content,created_at,updated_at)
		VALUES(42,'测试书','作者','','','','','APPROVED',0,0,0,0,0)`); err != nil {
		t.Fatal(err)
	}
	save := func(data string, old sql.NullString) sql.NullString {
		t.Helper()
		path, _, err := m.saveCoverAsset(ctx, bookID, "upload:sha256:"+data, []byte(data), old, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		return sql.NullString{String: path, Valid: true}
	}
	a := save("cover A", sql.NullString{})
	b := save("cover B", a)
	if _, err := m.Covers.Stat(a.String); !os.IsNotExist(err) {
		t.Fatalf("obsolete cover A still exists: %v", err)
	}
	if restored := save("cover A", b); restored != a {
		t.Fatalf("restored path %q, want %q", restored.String, a.String)
	}

	// 模拟 A→B 的清理晚于 B→A 提交。
	conn, err := m.DB.Write.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	m.removeOldCover(ctx, conn, bookID, a, b.String)
	var current string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=?`, bookID).Scan(&current); err != nil || current != a.String {
		t.Fatalf("current cover path %q: %v", current, err)
	}
	if data, err := m.Covers.ReadFile(current); err != nil || string(data) != "cover A" {
		t.Fatalf("reactivated cover data %q: %v", data, err)
	}
}

func TestCleanupStagingRemovesOnlyFailedAndCancelledArtifacts(t *testing.T) {
	m, base := fixture(t)
	ctx := context.Background()
	collectedDir := filepath.Join(base, "collected")
	if _, err := m.DB.Write.Exec(`
INSERT INTO files VALUES(1,'_collected/keep-published.txt','utf-8',4,0,printf('%064d',1));
INSERT INTO library_jobs(id,kind,dedupe,status,payload,created_at,updated_at) VALUES
  ('job-review','collect','d1','review','{}',1,1),
  ('job-running','collect','d5','running','{}',1,1),
  ('job-queued','collect','d6','queued','{}',1,1),
  ('job-cancelled','collect','d2','cancelled','{}',1,1),
  ('job-failed','import','d3','failed','{"path":"_collected/upload-dead.txt"}',1,1),
  ('job-active-upload','import','d4','review','{"path":"_collected/upload-live.txt"}',1,1);
`); err != nil {
		t.Fatal(err)
	}
	writeCollected := func(name string, content string) {
		if err := os.WriteFile(filepath.Join(collectedDir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeCollected("keep-published.txt", "keep")
	writeCollected("job-review.txt", "keep-review")
	writeCollected("job-review.source.0.part", "keep-part")
	writeCollected("job-running.json.tmp", "keep-running")
	writeCollected("job-queued.10.part", "keep-queued")
	writeCollected("job-cancelled.txt", "drop-1")
	writeCollected("job-cancelled.source.0.part", "drop-2")
	writeCollected("upload-dead.txt", "drop-3")
	writeCollected("upload-dead.json", "drop-4")
	writeCollected("upload-live.txt", "keep-live")
	writeCollected("old.tmp", "drop-5")
	oldTime := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(filepath.Join(collectedDir, "old.tmp"), oldTime, oldTime)
	if err := os.Chtimes(filepath.Join(collectedDir, "job-running.json.tmp"), oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	report, err := m.CleanupStaging(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if report.RemovedFiles != 5 || report.FreedBytes == 0 {
		t.Fatalf("unexpected cleanup report: %+v", report)
	}
	for _, keep := range []string{"keep-published.txt", "job-review.txt", "job-review.source.0.part", "job-running.json.tmp", "job-queued.10.part", "upload-live.txt"} {
		if _, err := os.Stat(filepath.Join(collectedDir, keep)); err != nil {
			t.Fatalf("kept file %s removed: %v", keep, err)
		}
	}
	for _, gone := range []string{"job-cancelled.txt", "job-cancelled.source.0.part", "upload-dead.txt", "upload-dead.json", "old.tmp"} {
		if _, err := os.Stat(filepath.Join(collectedDir, gone)); !os.IsNotExist(err) {
			t.Fatalf("stale file %s survived cleanup", gone)
		}
	}
}
func TestRestartResumesConfirmationAndQueuePagingTies(t *testing.T) {
	m, base := fixture(t)
	ctx := context.Background()
	file(t, base, "novel.txt", []byte("第一章\n正文\n"))
	j := enqueue(t, m, "import", Input{Metadata: Metadata{Title: "书"}, Path: "novel.txt", Encoding: "utf-8"})
	m.RunOne(ctx)
	state(t, m, j.ID, "review")
	m.Action(ctx, j.ID, "confirm")
	m.DB.Write.Exec(`UPDATE library_jobs SET status='running' WHERE id=?`, j.ID)
	stop, err := m.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		got, _ := m.Job(ctx, j.ID)
		if got.Status == "completed" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	state(t, m, j.ID, "completed")
	stop()
	for i := 0; i < 45; i++ {
		if _, err := m.DB.Write.Exec(`INSERT INTO library_jobs(id,kind,dedupe,status,payload,created_at,updated_at) VALUES(?,'scan',?,'completed','{}',1,1)`, fmt.Sprintf("test-%02d", i), fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	page, err := m.Jobs(ctx, "")
	if err != nil || len(page) != 41 {
		t.Fatal(len(page), err)
	}
	next, err := m.Jobs(ctx, page[39].ID)
	if err != nil || len(next) != 6 {
		t.Fatal(len(next), err)
	}
	seen := map[string]bool{}
	for _, item := range append(page[:40], next...) {
		if seen[item.ID] {
			t.Fatal("duplicate job page")
		}
		seen[item.ID] = true
	}
	if len(seen) != 46 {
		t.Fatal(len(seen))
	}
}

func TestRunningCancellationAndHTTP200Challenge(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	began := make(chan struct{})
	finished := make(chan struct{})
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		close(began)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	j := enqueue(t, m, "collect", Input{URL: "https://www.qidian.com/book/123/", MaxChapters: 1})
	go func() { m.RunOne(ctx); close(finished) }()
	<-began
	if err := m.Action(ctx, j.ID, "cancel"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished:
	case <-time.After(4 * time.Second):
		t.Fatal("cancelled request kept running")
	}
	state(t, m, j.ID, "cancelled")
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return response(200, []byte(`<script>document.cookie='x-waf-captcha';</script>`)), nil
	})
	_, err := m.Remote.Get(ctx, "qidian", "https://m.qidian.com/book/123/", 2048)
	if _, ok := err.(*BlockedError); !ok {
		t.Fatalf("challenge not stopped: %v", err)
	}
	var next int64
	if err := m.DB.Read.QueryRow(`SELECT next_at FROM source_cooldowns WHERE source='qidian'`).Scan(&next); err != nil || next < time.Now().Add(5*time.Hour).UnixMilli() {
		t.Fatal("cooldown not durable", next, err)
	}
}
