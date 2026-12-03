package management

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"bytes"
	"image"
	"image/color"
	"image/png"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func ruleFixture(t *testing.T, m *Manager, kind string) BookSource {
	t.Helper()
	c := SourceTemplates()[0].Config
	if kind == "json" {
		c = SourceTemplates()[1].Config
	}
	s, err := m.SaveSource(context.Background(), "", 0, true, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func htmlPages() map[string]string {
	return map[string]string{
		"/book":   `<h1>测试长篇</h1><span class="author">测试作者</span><div id="list"><a href="/c1">第一章 开始</a><a href="/c1">第一章 开始</a></div><a class="next" href="/toc2">下一页</a>`,
		"/toc2":   `<div id="list"><a href="/c2">第二章 继续</a></div>`,
		"/c1":     `<h1>第一章 开始</h1><div id="content"><p>正文第一段。</p><script>恶意脚本</script><p class="ad">广告</p><p>正文第二段。</p></div><a class="next" href="/c1-2">下一页</a>`,
		"/c1-2":   `<h1>第一章 开始（2/2）</h1><div id="content">分页正文<br>段落末尾</div><a class="next" href="/c2">下一章</a>`,
		"/c2":     `<h1>第二章 继续</h1><div id="content">另一章的故事。</div>`,
		"/search": `<div class="book"><a class="title" href="/book">测试长篇</a><span class="author">测试作者</span></div>`,
	}
}
func pagedSource(t *testing.T, m *Manager) BookSource {
	s := ruleFixture(t, m, "html")
	c := s.Config
	c.TOC.Next = attr("a.next", "href")
	c.Chapter.Next = attr("a.next", "href")
	s, e := m.SaveSource(context.Background(), s.ID, s.Version, true, c)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func servePages(m *Manager, pages map[string]string, calls map[string]int) {
	var mu sync.Mutex
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		mu.Lock()
		calls[r.URL.Path]++
		mu.Unlock()
		body, ok := pages[r.URL.Path]
		if !ok {
			return response(500, nil), nil
		}
		return response(200, []byte(body)), nil
	})
}
func TestSourcePageRetriesOneTransientGET(t *testing.T) {
	m, _ := fixture(t)
	s := ruleFixture(t, m, "html")
	calls := 0
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return response(500, nil), nil
		}
		return response(200, []byte("recovered")), nil
	})
	body, _, err := m.Remote.SourcePage(context.Background(), s.snapshot(), "https://example.com/book", nil)
	if err != nil || string(body) != "recovered" || calls != 2 {
		t.Fatal(string(body), calls, err)
	}
	calls = 0
	_, _, err = m.Remote.SourcePage(context.Background(), s.snapshot(), "https://example.com/search", url.Values{"q": {"test"}})
	if err == nil || calls != 1 {
		t.Fatal("POST was retried", calls, err)
	}
}
func TestSourceRulesAndPublicNetworkValidation(t *testing.T) {
	for _, tpl := range SourceTemplates() {
		if err := validateSource(tpl.Config); err != nil {
			t.Fatal(tpl.ID, err)
		}
	}
	c := SourceTemplates()[0].Config
	for _, raw := range []string{"http://127.0.0.1/a", "https://example.com:8080/a", "https://user:pass@example.com/", "file:///etc/passwd", "https://evil.example/a", "https://example.com.localhost/", "https://[::1]/"} {
		if _, err := sourceURL(c, c.BaseURL, raw); err == nil {
			t.Fatal("accepted", raw)
		}
	}
	for _, addr := range []string{"127.0.0.1", "10.1.1.1", "172.16.1.1", "192.168.1.1", "169.254.169.254", "100.100.100.200", "0.0.0.0", "224.0.0.1", "198.18.0.1", "::1", "::ffff:127.0.0.1", "fc00::1", "fe80::1", "2002:7f00:1::", "64:ff9b::7f00:1"} {
		if publicIP(netip.MustParseAddr(addr)) {
			t.Fatal("accepted IP", addr)
		}
	}
	if !publicIP(netip.MustParseAddr("8.8.8.8")) || !publicIP(netip.MustParseAddr("2606:4700:4700::1111")) {
		t.Fatal("public IP rejected")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if conn, e := publicTransport().DialContext(ctx, "tcp", "127.0.0.1:80"); e == nil {
		conn.Close()
		t.Fatal("dialed loopback")
	}
	cases := []func(*SourceConfig){
		func(c *SourceConfig) { c.Kind = "legado" }, func(c *SourceConfig) { c.IntervalMS = 0 }, func(c *SourceConfig) { c.AllowedHosts = []string{"*.example.com"} },
		func(c *SourceConfig) { c.TOC.Items = "[" }, func(c *SourceConfig) { c.Chapter.Content = FieldRule{} },
	}
	for _, change := range cases {
		bad := c
		change(&bad)
		if validateSource(bad) == nil {
			t.Fatal("invalid rule accepted", bad)
		}
	}
	m, _ := fixture(t)
	s := ruleFixture(t, m, "html")
	calls := 0
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		res := response(302, nil)
		res.Header.Set("Location", "https://127.0.0.1/private")
		return res, nil
	})
	// The dial timeout above belongs to that dial only. Slow Windows filesystem
	// setup must not expire the context before this fixture transport is invoked.
	if _, _, err := m.Remote.SourcePage(context.Background(), s.snapshot(), "https://example.com/start", nil); err == nil || calls != 1 {
		t.Fatal("redirect escaped", err, calls)
	}
}
func TestSourceCRUDAndSnapshotSelection(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	first := ruleFixture(t, m, "html")
	second := ruleFixture(t, m, "json")
	j := enqueue(t, m, "search", Input{Query: "测试", SourceIDs: []string{first.ID}, SourceSnapshots: []SourceSnapshot{{ID: "untrusted"}}})
	if len(j.Input.SourceSnapshots) != 1 || j.Input.SourceSnapshots[0].ID != first.ID {
		t.Fatal("selection/snapshot", j.Input)
	}
	if _, e := m.SaveSource(ctx, first.ID, first.Version+1, false, first.Config); e != ErrConflict {
		t.Fatal("stale save", e)
	}
	disabled, e := m.SaveSource(ctx, second.ID, second.Version, false, second.Config)
	if e != nil || disabled.Enabled {
		t.Fatal(e)
	}
	if _, e = m.Enqueue(ctx, "search", Input{Query: "测试", SourceIDs: []string{disabled.ID}}); e == nil {
		t.Fatal("disabled searched")
	}
	if _, e = m.Enqueue(ctx, "collect", Input{URL: "https://example.com/book", SourceID: first.ID, SourceVersion: 99, MaxChapters: 2}); e != ErrConflict {
		t.Fatal(e)
	}
	c := first.Config
	c.Chapter.Content = css("#edited")
	if _, e = m.SaveSource(ctx, first.ID, first.Version, true, c); e != nil {
		t.Fatal(e)
	}
	old, _ := m.Job(ctx, j.ID)
	if old.Input.SourceSnapshots[0].Config.Chapter.Content.Selector != "#content" {
		t.Fatal("queued snapshot changed")
	}
}
func TestHTMLCollectionPagingCheckpointAndPublication(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	s := pagedSource(t, m)
	pages := htmlPages()
	calls := map[string]int{}
	delete(pages, "/c2")
	servePages(m, pages, calls)
	j := enqueue(t, m, "collect", Input{SourceID: s.ID, URL: "https://example.com/book", MaxChapters: 2, Metadata: Metadata{Title: "测试长篇", Author: "测试作者"}})
	m.RunOne(ctx)
	failed := state(t, m, j.ID, "failed")
	if !strings.Contains(failed.Message, "第 2 章") {
		t.Fatal(failed.Message)
	}
	pages["/c2"] = htmlPages()["/c2"]
	changed := s.Config
	changed.Chapter.Content = css("#wrong")
	if _, err := m.SaveSource(ctx, s.ID, s.Version, true, changed); err != nil {
		t.Fatal(err)
	}
	if err := m.Action(ctx, j.ID, "retry"); err != nil {
		t.Fatal(err)
	}
	m.DB.Write.Exec(`UPDATE library_jobs SET next_at=0 WHERE id=?`, j.ID)
	m.RunOne(ctx)
	review := state(t, m, j.ID, "review")
	if calls["/c1"] != 1 || calls["/c1-2"] != 1 {
		t.Fatal("checkpoint redownloaded", calls)
	}
	var p Preview
	if err := json.Unmarshal(review.Result, &p); err != nil {
		t.Fatal(err)
	}
	if p.ChapterCount != 2 || p.Source.RuleVersion != s.Version || !p.Source.Complete || !strings.Contains(strings.Join(p.Warnings, ""), "重复链接") {
		t.Fatal(p)
	}
	raw, err := m.Collected.ReadFile(j.ID + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "广告") || strings.Contains(string(raw), "恶意脚本") || strings.Count(string(raw), "另一章的故事") != 1 {
		t.Fatal(string(raw))
	}
	var n int
	m.DB.Read.QueryRow(`SELECT count(*) FROM books`).Scan(&n)
	if n != 0 {
		t.Fatal("preview published")
	}
	if err := m.Action(ctx, j.ID, "confirm"); err != nil {
		t.Fatal(err)
	}
	m.RunOne(ctx)
	state(t, m, j.ID, "completed")
	var version int
	var sourceURL string
	if err := m.DB.Read.QueryRow(`SELECT rule_version,source_url FROM book_sources`).Scan(&version, &sourceURL); err != nil || version != s.Version || sourceURL != "https://example.com/book" {
		t.Fatal(version, sourceURL, err)
	}
}
func TestJSONRulesEncodingAndCollection(t *testing.T) {
	m, _ := fixture(t)
	s := ruleFixture(t, m, "json")
	ctx := context.Background()
	pages := map[string]string{
		"/book": `{"title":"接口小说","author":"作者","tocUrl":"/toc"}`,
		"/toc":  `{"chapters":[{"title":"第一章","url":"/c1"}]}`,
		"/c1":   `{"title":"第一章","content":"第一段。\n第二段。"}`,
	}
	servePages(m, pages, map[string]int{})
	j := enqueue(t, m, "collect", Input{SourceID: s.ID, URL: "https://example.com/book", MaxChapters: 1})
	m.RunOne(ctx)
	state(t, m, j.ID, "review")
	c := SourceTemplates()[0].Config
	c.Charset = "gb18030"
	raw, _ := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte("<h1>中文网页</h1>"))
	d, err := parseDocument(raw, c)
	if err != nil || d.text(css("h1"), false) != "中文网页" {
		t.Fatal(err)
	}
	c.Charset = "utf-8"
	if _, err := parseDocument(raw, c); err == nil {
		t.Fatal("garbled UTF8 accepted")
	}
	if v := pointer(map[string]any{"a/b": []any{"value"}}, "/a~1b/0"); v != "value" {
		t.Fatal(v)
	}
}
func TestSourcePaginationAndIdentityFailures(t *testing.T) {
	for _, scenario := range []string{"toc-loop", "chapter-loop", "wrong-title", "empty", "repeated-page", "wrong-book", "changed-toc"} {
		t.Run(scenario, func(t *testing.T) {
			m, _ := fixture(t)
			s := pagedSource(t, m)
			pages := htmlPages()
			in := Input{SourceID: s.ID, URL: "https://example.com/book", MaxChapters: 2}
			switch scenario {
			case "toc-loop":
				pages["/toc2"] += `<a class="next" href="/book">next</a>`
			case "chapter-loop":
				pages["/c1-2"] = strings.ReplaceAll(pages["/c1-2"], `href="/c2"`, `href="/c1"`)
			case "wrong-title":
				pages["/c1-2"] = strings.ReplaceAll(pages["/c1-2"], "第一章 开始", "第二章 继续")
			case "empty":
				pages["/c1"] = `<h1>第一章 开始</h1><div id="content"></div>`
			case "repeated-page":
				pages["/c1-2"] = pages["/c1"]
			case "wrong-book":
				in.Title = "另一本书"
			case "changed-toc":
				delete(pages, "/c2")
			}
			servePages(m, pages, map[string]int{})
			j := enqueue(t, m, "collect", in)
			m.RunOne(context.Background())
			state(t, m, j.ID, "failed")
			if scenario == "changed-toc" {
				pages["/c2"] = htmlPages()["/c2"]
				pages["/toc2"] = strings.ReplaceAll(pages["/toc2"], "继续", "新标题")
				m.Action(context.Background(), j.ID, "retry")
				m.DB.Write.Exec(`UPDATE library_jobs SET next_at=0`)
				m.RunOne(context.Background())
				got := state(t, m, j.ID, "failed")
				if !strings.Contains(got.Message, "检查点已变化") {
					t.Fatal(got.Message)
				}
			}
		})
	}
}
func TestChapterBookSuffixAndPageCounter(t *testing.T) {
	m, _ := fixture(t)
	s := pagedSource(t, m)
	pages := map[string]string{
		"/c1":   `<h1>第一章 开始-《测试长篇》</h1><div id="content">第(1/2)页<br>第一段。</div><a class="next" href="/c1-2">下一页</a>`,
		"/c1-2": `<h1>第一章 开始-《测试长篇》</h1><div id="content">第(2/2)页<br>第二段。</div><a class="next" href="/c2">下一章</a>`,
	}
	servePages(m, pages, map[string]int{})
	chapter := sourceChapter{URL: "https://example.com/c1", Title: "第一章 开始"}
	content, _, err := m.fetchSourceChapter(context.Background(), s.snapshot(), chapter, map[string]bool{"https://example.com/c2": true})
	if err != nil || content != "第一段。\n第二段。" {
		t.Fatal(content, err)
	}
	chapter.Title = "第二章 继续"
	if _, _, err := m.fetchSourceChapter(context.Background(), s.snapshot(), chapter, nil); err == nil {
		t.Fatal("accepted a different chapter title")
	}
}
func TestSearchIsolationAndSourceChecks(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	a := pagedSource(t, m)
	b := ruleFixture(t, m, "json")
	pages := htmlPages()
	servePages(m, pages, map[string]int{})
	j := enqueue(t, m, "search", Input{Query: "测试", Author: "不同作者", SourceIDs: []string{a.ID, b.ID}})
	m.RunOne(ctx)
	completed := state(t, m, j.ID, "completed")
	var result SearchResult
	json.Unmarshal(completed.Result, &result)
	if len(result.Sources) != 2 || len(result.Candidates) != 1 || !result.Candidates[0].NeedsReview {
		t.Fatal(string(completed.Result))
	}
	check := enqueue(t, m, "source-check", Input{SourceID: a.ID, URL: "https://example.com/book", Query: "测试"})
	m.RunOne(ctx)
	state(t, m, check.ID, "completed")
	updated, _ := m.Source(ctx, a.ID)
	var report SourceCheck
	json.Unmarshal(updated.Check, &report)
	if !report.Passed || report.Chapters != 2 || report.SampleWords == 0 || report.SearchCount == nil || *report.SearchCount != 1 || updated.CheckVersion != a.Version {
		t.Fatal(string(updated.Check))
	}
}

// Opt-in, low-volume integration check: metadata, directory, first chapter only.
// No publication or whole-book download. Fixed fixtures remain the CI baseline.
func TestLiveSourceSamples(t *testing.T) {
	if os.Getenv("LIBRARY_SOURCE_LIVE") != "1" {
		t.Skip("set LIBRARY_SOURCE_LIVE=1 for current online source observations")
	}
	samples := map[string]struct{ URL, Title, Author string }{
		"shuhaige": {"https://www.shuhaige.net/57169/", "万道龙皇", "牧童听竹"},
		"xiangshu": {"http://www.ibiqugu.net/53/53211/", "仙工开物", "蛊真人"},
	}
	for _, tpl := range SourceTemplates() {
		sample, ok := samples[tpl.ID]
		if !ok {
			continue
		}
		t.Run(tpl.ID, func(t *testing.T) {
			m, _ := fixture(t)
			m.Remote.Interval = 5 * time.Second
			s, e := m.SaveSource(context.Background(), "", 0, true, tpl.Config)
			if e != nil {
				t.Fatal(e)
			}
			j := enqueue(t, m, "source-check", Input{SourceID: s.ID, URL: sample.URL, Query: sample.Title})
			m.RunOne(context.Background())
			got := state(t, m, j.ID, "completed")
			var result struct {
				Check SourceCheck `json:"sourceCheck"`
			}
			json.Unmarshal(got.Result, &result)
			t.Log(string(got.Result))
			if !result.Check.Passed || result.Check.Title != sample.Title || result.Check.Author != sample.Author {
				t.Fatal(fmt.Sprintf("sample check did not pass: %+v", result.Check))
			}
		})
	}
}

func TestSourceSearchFormEncoding(t *testing.T) {
	m, _ := fixture(t)
	s := ruleFixture(t, m, "html")
	s.Config.Search.Form = map[string]string{"searchkey": "{query}"}
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.Method != "POST" {
			t.Fatal(r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("searchkey") != "中文 & +" {
			t.Fatal(r.Form)
		}
		return response(200, []byte(htmlPages()["/search"])), nil
	})
	if _, err := m.searchOne(context.Background(), s.snapshot(), "中文 & +", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := url.Parse(s.Config.BaseURL); err != nil {
		t.Fatal(err)
	}
}

func TestCollectConfirmationKeepsCoverUploadedAfterPreview(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	if _, err := m.DB.Write.Exec(`INSERT INTO books(id,title,author,tag1,tag2,size,intro,status,chapter_count,word_count,has_content,created_at,updated_at)
		VALUES(42,'测试书','作者','','','','','APPROVED',0,0,0,0,0)`); err != nil {
		t.Fatal(err)
	}
	s := pagedSource(t, m)
	config := s.Config
	config.Book.Cover = attr(`meta[property="og:image"]`, "content")
	s, err := m.SaveSource(ctx, s.ID, s.Version, true, config)
	if err != nil {
		t.Fatal(err)
	}
	rawCover := uploadImage(t)
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Path {
		case "/book":
			return response(200, []byte(`<meta property="og:image" content="/cover.png"><h1>测试书</h1><span class="author">作者</span><div id="list"><a href="/c1">第一章</a></div>`)), nil
		case "/cover.png":
			return response(200, rawCover), nil
		case "/c1":
			return response(200, []byte(`<h1>第一章</h1><div id="content">测试正文。</div>`)), nil
		default:
			return response(404, nil), nil
		}
	})
	job := enqueue(t, m, "collect", Input{BookID: 42, SourceID: s.ID, URL: "https://example.com/book", MaxChapters: 1})
	m.RunOne(ctx)
	review := state(t, m, job.ID, "review")
	var p Preview
	if err := json.Unmarshal(review.Result, &p); err != nil || p.Cover == nil {
		t.Fatalf("expected cover in collection preview: %+v, %v", p, err)
	}
	if _, err := m.SetCover(ctx, 42, rawCover); err != nil {
		t.Fatal(err)
	}
	var manualPath string
	if err := m.DB.Read.QueryRow(`SELECT path FROM cover_assets WHERE book_id=42`).Scan(&manualPath); err != nil || manualPath == p.Cover.Path {
		t.Fatalf("manual cover path %q: %v", manualPath, err)
	}
	if err := m.Action(ctx, job.ID, "confirm"); err != nil {
		t.Fatal(err)
	}
	m.RunOne(ctx)
	state(t, m, job.ID, "completed")
	var hasContent, chapters int
	var currentPath string
	if err := m.DB.Read.QueryRow(`SELECT b.has_content,(SELECT count(*) FROM chapters WHERE book_id=b.id),a.path
		FROM books b JOIN cover_assets a ON a.book_id=b.id WHERE b.id=42`).Scan(&hasContent, &chapters, &currentPath); err != nil {
		t.Fatal(err)
	}
	if hasContent != 1 || chapters != 1 || currentPath != manualPath {
		t.Fatalf("content=%d chapters=%d cover=%q, want manual cover %q", hasContent, chapters, currentPath, manualPath)
	}
}

func TestSearchRedirectResilientItemsAndNonBlockingWorker(t *testing.T) {
	m, _ := fixture(t)
	ctx := context.Background()
	s := pagedSource(t, m)
	c := s.Config
	c.Book.Cover = attr(`meta[property="og:image"]`, "content")
	c.Chapter.DropPatterns = []string{`【测试广告\d+】`}
	s, err := m.SaveSource(ctx, s.ID, s.Version, true, c)
	if err != nil {
		t.Fatal(err)
	}
	// Test invalid regex rejection
	bad := c
	bad.Chapter.DropPatterns = []string{"["}
	if _, err := m.SaveSource(ctx, s.ID, s.Version, true, bad); err == nil {
		t.Fatal("invalid regex accepted")
	}

	// Test 302 redirect to book page on search + resilient item skipping
	s2 := ruleFixture(t, m, "html")
	c2 := s2.Config
	c2.BaseURL = "https://other.example.com/"
	c2.AllowedHosts = []string{"other.example.com"}
	c2.Search.URL = "https://other.example.com/search?q={query}"
	s2, err = m.SaveSource(ctx, s2.ID, s2.Version, true, c2)
	if err != nil {
		t.Fatal(err)
	}

	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 120, 180))
	img.Set(1, 1, color.Black)
	_ = png.Encode(&imgBuf, img)

	// Block heavy worker via qidian collect while search runs concurrently via Start()
	heavyStarted := make(chan struct{})
	heavyRelease := make(chan struct{})
	m.Remote.Client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Host {
		case "www.qidian.com", "m.qidian.com":
			select {
			case <-heavyStarted:
			default:
				close(heavyStarted)
			}
			<-heavyRelease
			return response(500, nil), nil
		case "other.example.com":
			if strings.HasPrefix(r.URL.Path, "/search") {
				res := response(302, nil)
				res.Header.Set("Location", "https://other.example.com/book/99")
				return res, nil
			}
			return response(200, []byte(`<h1>精确命中</h1><span class="author">作者甲</span><div id="list"><a href="/c1">第一章</a></div>`)), nil
		case "example.com":
			if strings.HasPrefix(r.URL.Path, "/search") {
				return response(200, []byte(`<div class="book"><a class="title" href="http://127.0.0.1/bad">坏项</a><span class="author">A</span></div><div class="book"><a class="title" href="/book">精确命中</a><span class="author">作者甲</span></div>`)), nil
			}
			if r.URL.Path == "/book" {
				return response(200, []byte(`<meta property="og:image" content="/cover.png"><h1>精确命中</h1><span class="author">作者甲</span><div id="list"><a href="/c1">第一章</a></div>`)), nil
			}
			if r.URL.Path == "/cover.png" {
				return response(200, imgBuf.Bytes()), nil
			}
			if r.URL.Path == "/c1" {
				return response(200, []byte(`<h1>第一章</h1><div id="content">正文内容【测试广告123】结束。</div>`)), nil
			}
		}
		return response(404, nil), nil
	})

	stop, err := m.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	heavy := enqueue(t, m, "collect", Input{URL: "https://www.qidian.com/book/123/", MaxChapters: 1})
	<-heavyStarted

	searchJob := enqueue(t, m, "search", Input{Query: "精确命中", SourceIDs: []string{s.ID, s2.ID}})
	deadline := time.Now().Add(5 * time.Second)
	var completed SearchResult
	for time.Now().Before(deadline) {
		got, _ := m.Job(ctx, searchJob.ID)
		if got.Status == "completed" {
			_ = json.Unmarshal(got.Result, &completed)
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	close(heavyRelease)
	_ = heavy
	if len(completed.Candidates) != 2 {
		t.Fatalf("expected 2 candidates (resilient + 302 redirect) while heavy job blocked, got %+v", completed)
	}
	stop()

	// Verify cover extraction + DropPatterns + tail-appended TOC checkpoint resume
	collectJob := enqueue(t, m, "collect", Input{SourceID: s.ID, URL: "https://example.com/book", MaxChapters: 5})
	m.RunOne(ctx)
	review := state(t, m, collectJob.ID, "review")
	var p Preview
	if err := json.Unmarshal(review.Result, &p); err != nil || p.Cover == nil {
		t.Fatalf("expected extracted cover in preview: %+v err=%v", p, err)
	}
	raw, _ := m.Collected.ReadFile(collectJob.ID + ".txt")
	if strings.Contains(string(raw), "测试广告") || !strings.Contains(string(raw), "正文内容结束。") {
		t.Fatalf("dropPatterns did not clean content: %q", string(raw))
	}
	m.Action(ctx, collectJob.ID, "confirm")
	m.RunOne(ctx)
	completedCollect := state(t, m, collectJob.ID, "completed")
	json.Unmarshal(completedCollect.Result, &p)
	if f, _, err := m.Cover(ctx, p.BookID); err != nil {
		t.Fatalf("confirmed book missing cover: %v", err)
	} else {
		f.Close()
	}

	// Verify DeleteSource
	if err := m.DeleteSource(ctx, "qidian"); err == nil {
		t.Fatal("deleted qidian builtin source")
	}
	if err := m.DeleteSource(ctx, s2.ID); err != nil {
		t.Fatalf("delete custom source failed: %v", err)
	}
	if _, err := m.Source(ctx, s2.ID); err == nil {
		t.Fatal("deleted source still exists")
	}
}
