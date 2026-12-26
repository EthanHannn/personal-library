package management

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/EthanHannn/personal-library/internal/catalog"
	"github.com/EthanHannn/personal-library/internal/httpapi"
	"github.com/EthanHannn/personal-library/internal/reader"
	"github.com/EthanHannn/personal-library/internal/storage"
)

func collectReview(t *testing.T, m *Manager, in Input) (Job, Preview) {
	t.Helper()
	j := enqueue(t, m, "collect", in)
	m.RunOne(context.Background())
	j = state(t, m, j.ID, "review")
	var p Preview
	if err := json.Unmarshal(j.Result, &p); err != nil {
		t.Fatal(err)
	}
	return j, p
}

func publishReview(t *testing.T, m *Manager, j Job) Preview {
	t.Helper()
	ctx := context.Background()
	if err := m.Action(ctx, j.ID, "confirm"); err != nil {
		t.Fatal(err)
	}
	m.RunOne(ctx)
	j = state(t, m, j.ID, "completed")
	var p Preview
	if err := json.Unmarshal(j.Result, &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func partialFixture(t *testing.T) (*Manager, Input, map[string]int) {
	t.Helper()
	m, _ := fixture(t)
	s := ruleFixture(t, m, "html")
	calls := map[string]int{}
	pages := map[string]string{
		"/book": `<h1>测试长篇</h1><span class="author">测试作者</span><div id="list"><a href="/c1">第一章</a><a href="/c3">第三章</a><a href="/c4">第四章</a></div>`,
		"/c1":   `<h1>第一章</h1><div id="content">第一章正文。</div>`,
		"/c2":   `<h1>第二章</h1><div id="content">第二章正文。</div>`,
		"/c3":   `<h1>第三章</h1><div id="content">` + strings.Repeat("长篇正文。", 22000) + `</div>`,
		"/c4":   `<h1>第四章</h1><div id="content">第四章正文。</div>`,
	}
	servePages(m, pages, calls)
	in := Input{SourceID: s.ID, SourceVersion: s.Version, URL: "https://example.com/book", MaxChapters: 2, Metadata: Metadata{Title: "测试长篇", Author: "测试作者"}}
	j, _ := collectReview(t, m, in)
	p := publishReview(t, m, j)
	if p.BookID == 0 || p.Source.Complete || p.ChapterCount != 2 {
		t.Fatalf("预期只收录一、三章，得到 %+v", p)
	}
	in.BookID = p.BookID
	in.MaxChapters = 1
	pages["/book"] = strings.Replace(pages["/book"], `<a href="/c3">`, `<a href="/c2">第二章</a><a href="/c3">`, 1)
	delete(pages, "/c1")
	delete(pages, "/c3")
	return m, in, calls
}

func TestSupplementMiddleThenEndPreservesProgress(t *testing.T) {
	m, in, calls := partialFixture(t)
	ctx := context.Background()
	id := in.BookID
	candidates := []SearchCandidate{
		{Metadata: in.Metadata, SourceID: in.SourceID, URL: in.URL},
		{Metadata: in.Metadata, SourceID: in.SourceID, URL: in.URL + "/other"},
		{Metadata: in.Metadata, SourceID: "other", URL: in.URL},
	}
	m.matchLibraryBooks(ctx, candidates)
	if !candidates[0].LibraryPartialContent || candidates[0].LibraryBookID != id || candidates[1].LibraryPartialContent || candidates[2].LibraryPartialContent {
		t.Fatal(candidates)
	}
	j, p := collectReview(t, m, in)
	if p.ChapterCount != 3 || p.AddedChapters != 1 || len(p.Chapters) != 1 || p.Chapters[0].Index != 2 || p.Chapters[0].Title != "第二章" || p.Source.Complete || p.Source.Downloaded != 3 {
		t.Fatal(p)
	}

	// 预览期间继续阅读原第三章，保存第二个正文块内的位置。
	if _, err := m.DB.Write.Exec(`INSERT INTO readers VALUES('reader','reader',NULL,'USER',NULL,0,0);
	INSERT INTO shelf_entries VALUES('entry','reader',?,1,1)`, id); err != nil {
		t.Fatal(err)
	}
	repo := storage.NewRepository(m.DB)
	key, err := repo.Queries.ReaderKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api, err := httpapi.NewWithKey(repo, m.Reader, key)
	if err != nil {
		t.Fatal(err)
	}
	first, err := api.Content(ctx, id, 2, "")
	if err != nil || first.NextCursor == nil {
		t.Fatal(err)
	}
	block, err := api.Content(ctx, id, 2, *first.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	pos := catalog.Position{ChapterIdx: 2, ContentVersion: block.ContentVersion, Percent: 0.8, Anchor: &catalog.Anchor{Block: block.BlockToken, Paragraph: reader.Paragraphs(block.Text)[0].Start, Character: 2}}
	saved, err := repo.SaveProgress(ctx, "reader", id, catalog.ProgressMutation{Position: pos, DeviceID: "device", ClientSeq: 1, MutationID: "mutation"}, func() error { return api.ValidatePosition(ctx, id, pos) })
	if err != nil {
		t.Fatal(err)
	}
	checkProgress := func(revision int64) {
		t.Helper()
		progress, err := repo.Progress(ctx, "reader", id)
		if err != nil || progress == nil || progress.ChapterIdx != 3 || progress.Revision != revision || progress.UpdatedAt != saved.UpdatedAt || progress.Percent != pos.Percent ||
			progress.Anchor == nil || progress.Anchor.Character != 2 || progress.Anchor.Paragraph != pos.Anchor.Paragraph {
			t.Fatalf("进度未保留 %+v %v", progress, err)
		}
		if err = api.ValidatePosition(ctx, id, progress.Position); err != nil {
			t.Fatal(err)
		}
		after, err := api.Content(ctx, id, 3, progress.Anchor.Block)
		if err != nil || after.Text != block.Text || after.BlockStart-after.ChapterStart != block.BlockStart-block.ChapterStart {
			t.Fatal("正文或块位置发生变化", err)
		}
	}
	publishReview(t, m, j)
	checkProgress(2)
	j, p = collectReview(t, m, in)
	if p.ChapterCount != 4 || p.AddedChapters != 1 || len(p.Chapters) != 1 || p.Chapters[0].Index != 4 || !p.Source.Complete {
		t.Fatal(p)
	}
	publishReview(t, m, j)
	checkProgress(3)
	for _, path := range []string{"/c1", "/c2", "/c3", "/c4"} {
		if calls[path] != 1 {
			t.Fatal(calls)
		}
	}
	var versions, current, shelf int
	if err = m.DB.Read.QueryRow(`SELECT count(*),sum(is_current),(SELECT count(*) FROM shelf_entries WHERE book_id=?) FROM book_contents WHERE book_id=?`, id, id).Scan(&versions, &current, &shelf); err != nil || versions != 3 || current != 1 || shelf != 1 {
		t.Fatal(versions, current, shelf, err)
	}
	m.matchLibraryBooks(ctx, candidates)
	if candidates[0].LibraryPartialContent {
		t.Fatal("完整书籍仍标为可补章")
	}
}

func TestSupplementRejectsAmbiguousCatalogAndStaleConfirmation(t *testing.T) {
	m, in, _ := partialFixture(t)
	ctx := context.Background()
	for _, test := range []struct {
		source string
		titles []string
	}{
		{"other", []string{"第一章", "第二章", "第三章"}},
		{in.SourceID, []string{"第一章", "第二章", "第三章", "第三章"}},
		{in.SourceID, []string{"第一章", "第二章"}},
		{in.SourceID, []string{"第三章", "第一章", "第四章"}},
		{in.SourceID, []string{"第一章", "第三章"}},
	} {
		_, _, err := planCollection(ctx, m, Job{Input: in}, in.Metadata, Source{Name: test.source, ID: in.URL}, test.titles, func(t string) string { return t })
		if err == nil {
			t.Fatal("不应允许补入", test)
		}
	}
	j, _ := collectReview(t, m, in)
	if _, err := m.DB.Write.Exec("UPDATE books SET updated_at=updated_at+1 WHERE id=?", in.BookID); err != nil {
		t.Fatal(err)
	}
	if err := m.Action(ctx, j.ID, "confirm"); err != nil {
		t.Fatal(err)
	}
	m.RunOne(ctx)
	state(t, m, j.ID, "failed")
	var count int
	if err := m.DB.Read.QueryRow("SELECT count(*) FROM book_contents WHERE book_id=? AND is_current=1 AND version=1", in.BookID).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}

func TestSupplementQidianOnlyRequestsMissingPublicChapters(t *testing.T) {
	m, _ := fixture(t)
	chapters := map[string]string{
		"/book/123/":         `{"bookInfo":{"bookId":123,"bookName":"公开试读","authorName":"作者"}}`,
		"/book/123/catalog/": `{"bookId":123,"chapterTotalCnt":3,"vs":[{"vS":0,"cs":[{"id":10,"cN":"开始"},{"id":11,"cN":"继续"}]},{"vS":1,"cs":[{"id":12,"cN":"付费"}]}]}`,
		"/chapter/123/10/":   `{"bookInfo":{"bookId":123},"chapterInfo":{"chapterId":10,"vipStatus":0,"content":"章节一" }}`,
		"/chapter/123/11/":   `{"bookInfo":{"bookId":123},"chapterInfo":{"chapterId":11,"vipStatus":0,"content":"章节二" }}`,
	}
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		raw, ok := chapters[r.URL.Path]
		if !ok {
			t.Fatal("不应采集该章节", r.URL.Path)
		}
		return response(200, page(json.RawMessage(raw))), nil
	})
	in := Input{SourceID: "qidian", URL: "https://m.qidian.com/book/123/", MaxChapters: 1}
	j, _ := collectReview(t, m, in)
	in.BookID = publishReview(t, m, j).BookID
	delete(chapters, "/chapter/123/10/")
	j, p := collectReview(t, m, in)
	if p.AddedChapters != 1 || p.ChapterCount != 2 || p.Source.Complete || p.Source.SkippedPaid != 1 || p.Chapters[0].Title != "继续" {
		t.Fatal(p)
	}
	publishReview(t, m, j)
	delete(chapters, "/chapter/123/11/")
	j = enqueue(t, m, "collect", in)
	m.RunOne(context.Background())
	if j = state(t, m, j.ID, "failed"); !strings.Contains(j.Message, "暂无可补齐的公开章节") {
		t.Fatal(j.Message)
	}
}
