package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"sort"
	"strings"

	"github.com/EthanHannn/personal-library/internal/gateway"
	"github.com/EthanHannn/personal-library/internal/storage"
	"github.com/EthanHannn/personal-library/internal/storage/dbgen"
)

type collectionAPI struct {
	store    *storage.Repository
	readerID string
}

type progressSummary struct {
	ChapterIdx int64   `json:"chapterIdx"`
	Percent    float64 `json:"percent"`
	UpdatedAt  int64   `json:"updatedAt"`
}

type collectionEntry struct {
	Book     Book             `json:"book"`
	InShelf  bool             `json:"inShelf"`
	AddedAt  *int64           `json:"addedAt"`
	Progress *progressSummary `json:"progress"`
}

type collectionCounts struct {
	Shelf   int64 `json:"shelf"`
	Reading int64 `json:"reading"`
}

type collectionPage struct {
	Entries    []collectionEntry `json:"entries"`
	NextCursor *string           `json:"nextCursor"`
	Counts     collectionCounts  `json:"counts"`
}

type collectionCursor struct {
	Kind string `json:"kind"`
	At   int64  `json:"at"`
	ID   string `json:"id"`
}

func parseCollectionCursor(raw, kind string) (collectionCursor, error) {
	c := collectionCursor{Kind: kind}
	if raw == "" {
		return c, nil
	}
	if len(raw) > 2048 {
		return c, errors.New("cursor too long")
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	if c.Kind != kind || c.ID == "" || len(c.ID) > 512 || c.At < 0 || c.At > 1<<53-1 {
		return c, errors.New("invalid cursor")
	}
	return c, nil
}

func nextCollectionCursor(kind string, at int64, id string) *string {
	b, _ := json.Marshal(collectionCursor{Kind: kind, At: at, ID: id})
	value := base64.RawURLEncoding.EncodeToString(b)
	return &value
}

func (a collectionAPI) page(ctx context.Context, kind string, cursor collectionCursor, limit int64) (collectionPage, error) {
	page := collectionPage{Entries: make([]collectionEntry, 0)}
	counts, err := a.store.Queries.CollectionCounts(ctx, a.readerID)
	if err != nil {
		return page, err
	}
	page.Counts = collectionCounts{Shelf: counts.Shelf, Reading: counts.Reading}
	hasCursor := 0
	if cursor.ID != "" {
		hasCursor = 1
	}
	if kind == "shelf" {
		rows, err := a.store.Queries.ShelfWindow(ctx, dbgen.ShelfWindowParams{ReaderID: a.readerID, HasCursor: hasCursor, AfterTime: cursor.At, AfterID: cursor.ID, PageLimit: limit + 1})
		if err != nil {
			return page, err
		}
		if int64(len(rows)) > limit {
			rows = rows[:limit]
			last := rows[len(rows)-1]
			page.NextCursor = nextCollectionCursor(kind, last.AddedAt, last.EntryID)
		}
		for _, b := range rows {
			entry := collectionEntry{Book: Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity}, InShelf: true, AddedAt: &b.AddedAt}
			if b.ProgressChapter > 0 {
				entry.Progress = &progressSummary{ChapterIdx: b.ProgressChapter, Percent: b.ProgressPercent, UpdatedAt: b.ProgressAt}
			}
			page.Entries = append(page.Entries, entry)
		}
	} else {
		rows, err := a.store.Queries.ReadingWindow(ctx, dbgen.ReadingWindowParams{ReaderID: a.readerID, HasCursor: hasCursor, AfterTime: cursor.At, AfterID: cursor.ID, PageLimit: limit + 1})
		if err != nil {
			return page, err
		}
		if int64(len(rows)) > limit {
			rows = rows[:limit]
			last := rows[len(rows)-1]
			page.NextCursor = nextCollectionCursor(kind, last.UpdatedAt, last.EntryID)
		}
		for _, b := range rows {
			page.Entries = append(page.Entries, collectionEntry{
				Book:    Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity},
				InShelf: b.InShelf != 0, Progress: &progressSummary{ChapterIdx: b.ChapterIdx, Percent: b.Percent, UpdatedAt: b.UpdatedAt},
			})
		}
	}
	return page, nil
}

func (a collectionAPI) list(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cursor, err := parseCollectionCursor(r.URL.Query().Get("cursor"), kind)
		if err != nil {
			gateway.Error(w, 400, "invalid_cursor", "翻页位置无效，请返回第一页")
			return
		}
		limit, err := integer(r.URL.Query().Get("limit"), 24, 1, 48)
		if err != nil {
			gateway.Error(w, 400, "invalid_window", "每次最多加载 48 本书")
			return
		}
		page, err := a.page(r.Context(), kind, cursor, limit)
		if err != nil {
			apiError(w, err)
			return
		}
		jsonResponse(w, page)
	}
}

func (a collectionAPI) setShelf(w http.ResponseWriter, r *http.Request) {
	id, err := integer(r.PathValue("id"), 0, 1, 1<<53-1)
	if err != nil {
		gateway.Error(w, 400, "invalid_book", "作品编号无效")
		return
	}
	// No reader ID or toggle instruction comes from the browser. PUT and DELETE
	// express the desired state, so a lost acknowledgement can be retried safely.
	var body map[string]json.RawMessage
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	var trailing any
	if dec.Decode(&body) != nil || body == nil || len(body) != 0 || dec.Decode(&trailing) != io.EOF {
		gateway.Error(w, 400, "invalid_shelf", "收藏请求格式无效")
		return
	}
	added := r.Method == http.MethodPut
	if err := a.store.SetShelf(r.Context(), a.readerID, id, added); err != nil {
		apiError(w, err)
		return
	}
	jsonResponse(w, map[string]any{"bookId": id, "inShelf": added})
}

type featuredBook struct {
	Book
	XiancaoCount int64 `json:"xiancaoCount"`
}

type homeRecommendedBook struct {
	Book
	Reason string `json:"reason"`
}

type homeCategoryPick struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
	Books []Book `json:"books"`
}

type homeResponse struct {
	Stats struct {
		Books      int64 `json:"books"`
		Authors    int64 `json:"authors"`
		Categories int64 `json:"categories"`
		Readable   int64 `json:"readable"`
	} `json:"stats"`
	Featured      []featuredBook        `json:"featured"`
	HighRated     []Book                `json:"highRated"`
	Latest        []Book                `json:"latest"`
	Reading       []collectionEntry     `json:"reading"`
	Recommended   []homeRecommendedBook `json:"recommended"`
	CategoryPicks []homeCategoryPick    `json:"categoryPicks"`
}

func (a collectionAPI) home(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := a.store.Queries
	stats, err := q.HomeStats(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	featured, err := q.FeaturedCandidates(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	high, err := q.HighRatedBooks(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	latest, err := q.LatestBooks(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	reading, err := a.page(ctx, "reading", collectionCursor{}, 3)
	if err != nil {
		apiError(w, err)
		return
	}
	recommended, err := a.homeRecommendations(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	categoryPicks, err := a.homeCategoryPicks(ctx)
	if err != nil {
		apiError(w, err)
		return
	}
	response := homeResponse{
		Featured:      make([]featuredBook, 0),
		HighRated:     make([]Book, 0),
		Latest:        make([]Book, 0),
		Reading:       reading.Entries,
		Recommended:   recommended,
		CategoryPicks: categoryPicks,
	}
	response.Stats.Books, response.Stats.Authors, response.Stats.Categories, response.Stats.Readable = stats.Books, stats.Authors, stats.Categories, stats.Readable
	// Sample only the bounded top-vote pool; never ORDER BY random() over the library.
	rand.Shuffle(len(featured), func(i, j int) { featured[i], featured[j] = featured[j], featured[i] })
	for _, b := range featured[:min(5, len(featured))] {
		response.Featured = append(response.Featured, featuredBook{Book: Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity, Intro: b.Intro}, XiancaoCount: b.XiancaoCount})
	}
	for _, b := range high {
		response.HighRated = append(response.HighRated, Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity})
	}
	for _, b := range latest {
		response.Latest = append(response.Latest, Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity})
	}
	jsonResponse(w, response)
}

func (a collectionAPI) homeCategoryPicks(ctx context.Context) ([]homeCategoryPick, error) {
	cats, err := a.store.Queries.TopReadableCategories(ctx, 6)
	if err != nil {
		return nil, err
	}
	picks := make([]homeCategoryPick, 0, len(cats))
	for _, cat := range cats {
		rows, err := a.store.Queries.CategoryTopBooks(ctx, dbgen.CategoryTopBooksParams{Tag1: cat.Tag1, PageLimit: 6})
		if err != nil {
			return nil, err
		}
		if len(rows) == 0 {
			continue
		}
		books := make([]Book, 0, len(rows))
		for _, b := range rows {
			books = append(books, Book{ID: b.ID, CoverURL: coverURL(b.ID, b.HasCover), Title: b.Title, Author: b.Author, Tag1: b.Tag1, Tag2: b.Tag2, WordCount: b.WordCount, ChapterCount: b.ChapterCount, HasContent: b.HasContent == 1, Score: b.Score, Popularity: b.Popularity})
		}
		picks = append(picks, homeCategoryPick{Name: cat.Tag1, Count: cat.Total, Books: books})
	}
	return picks, nil
}

func (a collectionAPI) homeRecommendations(ctx context.Context) ([]homeRecommendedBook, error) {
	excluded := make(map[int64]bool)
	authorWeights := make(map[string]float64)
	tag2Weights := make(map[string]float64)
	tag1Weights := make(map[string]float64)
	tag1SeedTitle := make(map[string]string)

	addSignal := func(title, author, tag1, tag2 string, weight float64) {
		if weight <= 0 {
			return
		}
		if v := recommendationIdentity(author); v != "" {
			authorWeights[v] += weight
		}
		if v := recommendationIdentity(tag2); v != "" {
			tag2Weights[v] += weight
		}
		if v := recommendationIdentity(tag1); v != "" {
			tag1Weights[v] += weight
			if _, ok := tag1SeedTitle[v]; !ok && strings.TrimSpace(title) != "" {
				tag1SeedTitle[v] = title
			}
		}
	}

	readRows, err := a.store.DB.Read.QueryContext(ctx, `SELECT b.id,b.title,b.author,b.tag1,b.tag2 FROM reading_progress p JOIN books b ON b.id=p.book_id WHERE p.reader_id=? AND b.status='APPROVED' ORDER BY p.updated_at DESC LIMIT 15`, a.readerID)
	if err != nil {
		return nil, err
	}
	idx := 0
	for readRows.Next() {
		var id int64
		var title, author, tag1, tag2 string
		if err := readRows.Scan(&id, &title, &author, &tag1, &tag2); err != nil {
			readRows.Close()
			return nil, err
		}
		excluded[id] = true
		w := 1.0
		if idx < 3 {
			w = 3.0
		} else if idx < 8 {
			w = 2.0
		}
		addSignal(title, author, tag1, tag2, w)
		idx++
	}
	if err := readRows.Err(); err != nil {
		readRows.Close()
		return nil, err
	}
	readRows.Close()

	shelfRows, err := a.store.DB.Read.QueryContext(ctx, `SELECT b.id,b.title,b.author,b.tag1,b.tag2 FROM shelf_entries s JOIN books b ON b.id=s.book_id WHERE s.reader_id=? AND b.status='APPROVED' ORDER BY s.added_at DESC LIMIT 20`, a.readerID)
	if err != nil {
		return nil, err
	}
	for shelfRows.Next() {
		var id int64
		var title, author, tag1, tag2 string
		if err := shelfRows.Scan(&id, &title, &author, &tag1, &tag2); err != nil {
			shelfRows.Close()
			return nil, err
		}
		excluded[id] = true
		addSignal(title, author, tag1, tag2, 2.0)
	}
	if err := shelfRows.Err(); err != nil {
		shelfRows.Close()
		return nil, err
	}
	shelfRows.Close()

	voteRows, err := a.store.DB.Read.QueryContext(ctx, `SELECT b.id,v.type,b.title,b.author,b.tag1,b.tag2 FROM votes v JOIN books b ON b.id=v.book_id WHERE v.reader_id=? AND b.status='APPROVED' AND v.type<>'' ORDER BY v.created_at DESC LIMIT 30`, a.readerID)
	if err != nil {
		return nil, err
	}
	for voteRows.Next() {
		var id int64
		var voteType, title, author, tag1, tag2 string
		if err := voteRows.Scan(&id, &voteType, &title, &author, &tag1, &tag2); err != nil {
			voteRows.Close()
			return nil, err
		}
		excluded[id] = true
		switch voteType {
		case "XIANCAO":
			addSignal(title, author, tag1, tag2, 4.0)
		case "LIANGCAO":
			addSignal(title, author, tag1, tag2, 2.0)
		}
	}
	if err := voteRows.Err(); err != nil {
		voteRows.Close()
		return nil, err
	}
	voteRows.Close()

	if len(authorWeights) == 0 && len(tag2Weights) == 0 && len(tag1Weights) == 0 {
		return []homeRecommendedBook{}, nil
	}

	topAuthors := topWeightedKeys(authorWeights, 6)
	topTag2s := topWeightedKeys(tag2Weights, 8)
	topTag1s := topWeightedKeys(tag1Weights, 6)

	candidates, err := a.queryRecommendationCandidates(ctx, topAuthors, topTag2s, topTag1s, true)
	if err != nil {
		return nil, err
	}
	// Filter out excluded books first to check if we need the relaxed fallback.
	filtered := filterExcludedCandidates(candidates, excluded)
	if len(filtered) < 6 {
		fallback, err := a.queryRecommendationCandidates(ctx, topAuthors, topTag2s, topTag1s, false)
		if err != nil {
			return nil, err
		}
		filtered = filterExcludedCandidates(fallback, excluded)
	}
	if len(filtered) == 0 {
		return []homeRecommendedBook{}, nil
	}

	type scoredCandidate struct {
		book   Book
		reason string
		rank   float64
	}
	scored := make([]scoredCandidate, 0, len(filtered))
	for _, b := range filtered {
		aw := authorWeights[b.Author]
		t2w := tag2Weights[b.Tag2]
		t1w := tag1Weights[b.Tag1]
		aff := aw*3.0 + t2w*2.0 + t1w*1.0
		if aff <= 0 {
			continue
		}
		qual := b.Score*0.6 + math.Log1p(float64(max(0, b.Popularity)))*0.8
		reason := ""
		if aw > 0 {
			reason = "常读作者 · " + b.Author
		} else if t2w > 0 {
			reason = "偏好「" + b.Tag2 + "」"
		} else if seed := tag1SeedTitle[b.Tag1]; seed != "" {
			reason = "与《" + seed + "》同类"
		} else {
			reason = "偏好「" + b.Tag1 + "」"
		}
		scored = append(scored, scoredCandidate{book: b, reason: reason, rank: aff + qual})
	}
	sort.Slice(scored, func(i, j int) bool {
		if scored[i].rank != scored[j].rank {
			return scored[i].rank > scored[j].rank
		}
		if scored[i].book.Score != scored[j].book.Score {
			return scored[i].book.Score > scored[j].book.Score
		}
		if scored[i].book.Popularity != scored[j].book.Popularity {
			return scored[i].book.Popularity > scored[j].book.Popularity
		}
		return scored[i].book.ID > scored[j].book.ID
	})

	result := make([]homeRecommendedBook, 0, 6)
	authorCounts := make(map[string]int)
	tag2Counts := make(map[string]int)
	for _, item := range scored {
		if item.book.Author != "" && authorCounts[item.book.Author] >= 2 {
			continue
		}
		if item.book.Tag2 != "" && tag2Counts[item.book.Tag2] >= 3 {
			continue
		}
		if item.book.Author != "" {
			authorCounts[item.book.Author]++
		}
		if item.book.Tag2 != "" {
			tag2Counts[item.book.Tag2]++
		}
		result = append(result, homeRecommendedBook{Book: item.book, Reason: item.reason})
		if len(result) == 6 {
			break
		}
	}
	return result, nil
}

func (a collectionAPI) queryRecommendationCandidates(ctx context.Context, authors, tag2s, tag1s []string, minScore bool) ([]Book, error) {
	var clauses []string
	var args []any
	addIn := func(col string, vals []string) {
		if len(vals) == 0 {
			return
		}
		ph := strings.Repeat("?,", len(vals))
		ph = ph[:len(ph)-1]
		clauses = append(clauses, col+" IN ("+ph+")")
		for _, v := range vals {
			args = append(args, v)
		}
	}
	addIn("b.author", authors)
	addIn("b.tag2", tag2s)
	addIn("b.tag1", tag1s)
	if len(clauses) == 0 {
		return nil, nil
	}
	scoreFilter := ""
	if minScore {
		scoreFilter = " AND r.score>=7.0"
	}
	query := `SELECT ` + realCoverPredicate + `,
b.id,b.title,b.author,b.tag1,b.tag2,b.word_count,b.chapter_count,b.has_content,r.score,r.popularity
FROM books b JOIN rating_snapshots r ON r.book_id=b.id
WHERE b.status='APPROVED' AND b.has_content=1` + scoreFilter + ` AND (` + strings.Join(clauses, " OR ") + `)
ORDER BY (r.popularity>=10) DESC, r.score DESC, r.popularity DESC, b.id DESC LIMIT 80`
	rows, err := a.store.DB.Read.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	books := make([]Book, 0)
	for rows.Next() {
		var hasCover, hasContent int64
		var b Book
		if err := rows.Scan(&hasCover, &b.ID, &b.Title, &b.Author, &b.Tag1, &b.Tag2, &b.WordCount, &b.ChapterCount, &hasContent, &b.Score, &b.Popularity); err != nil {
			return nil, err
		}
		b.CoverURL = coverURL(b.ID, hasCover)
		b.HasContent = hasContent == 1
		books = append(books, b)
	}
	return books, rows.Err()
}

func filterExcludedCandidates(candidates []Book, excluded map[int64]bool) []Book {
	out := make([]Book, 0, len(candidates))
	for _, b := range candidates {
		if !excluded[b.ID] {
			out = append(out, b)
		}
	}
	return out
}

func topWeightedKeys(weights map[string]float64, limit int) []string {
	type kv struct {
		k string
		w float64
	}
	list := make([]kv, 0, len(weights))
	for k, w := range weights {
		list = append(list, kv{k, w})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].w != list[j].w {
			return list[i].w > list[j].w
		}
		return list[i].k < list[j].k
	})
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]string, len(list))
	for i, item := range list {
		out[i] = item.k
	}
	return out
}
