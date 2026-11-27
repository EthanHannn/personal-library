package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EthanHannn/personal-library/internal/gateway"
	"github.com/EthanHannn/personal-library/internal/management"
	"github.com/EthanHannn/personal-library/internal/reader"
)

func TestManagedMetadataApprovalAndConcurrentChanges(t *testing.T) {
	h, db := serviceFixture(t)
	for _, path := range []string{"/manage", "/api/v1/manage/books", "/api/v1/manage/jobs", "/api/v1/books/42/cover"} {
		for user, want := range map[string]int{"": 401, "other": 403} {
			if w := call(h, "GET", path, user); w.Code != want {
				t.Fatal(path, w.Code)
			}
		}
	}
	w := call(h, "GET", "/api/v1/manage/books?filter=pending", "owner")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "待审书") {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, body := range []string{`{"title":"bad","status":"APPROVED","hasContent":true}`, `{"title":"","status":"APPROVED"}`, `{"title":"bad","status":"PUBLIC"}`, `{} {}`} {
		w := shelfRequest(h, "POST", "/api/v1/manage/books", body, "owner", "https://library.test")
		if w.Code != 400 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	body := `{"title":"新书","author":"新作者","status":"PENDING"}`
	if w := shelfRequest(h, "POST", "/api/v1/manage/books", body, "owner", "https://other.test"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	w = shelfRequest(h, "POST", "/api/v1/manage/books", body, "owner", "https://library.test")
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var id struct{ BookID int64 }
	json.Unmarshal(w.Body.Bytes(), &id)
	if w := call(h, "GET", fmt.Sprintf("/api/v1/books/%d", id.BookID), "owner"); w.Code != 404 {
		t.Fatal("pending published", w.Code)
	}
	var version int64
	db.Read.QueryRow(`SELECT updated_at FROM books WHERE id=?`, id.BookID).Scan(&version)
	body = fmt.Sprintf(`{"title":"新书","author":"新作者","intro":"补充简介","status":"APPROVED","expectedVersion":%d}`, version)
	path := fmt.Sprintf("/api/v1/manage/books/%d", id.BookID)
	if w := shelfRequest(h, "PUT", path, body, "owner", "https://library.test"); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := shelfRequest(h, "PUT", path, body, "owner", "https://library.test"); w.Code != 409 {
		t.Fatal("stale edit", w.Code, w.Body.String())
	}
	if w := call(h, "GET", fmt.Sprintf("/api/v1/books/%d", id.BookID), "owner"); w.Code != 200 || !strings.Contains(w.Body.String(), "补充简介") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := shelfRequest(h, "PUT", "/api/v1/manage/books/42", `{"title":"书名改","author":"作者","status":"APPROVED","expectedVersion":0}`, "owner", "https://library.test"); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var score float64
	var chapters, content int
	db.Read.QueryRow(`SELECT score,chapter_count,has_content FROM books JOIN rating_snapshots ON book_id=id WHERE id=42`).Scan(&score, &chapters, &content)
	if score != 10 || chapters != 1 || content != 1 {
		t.Fatal("metadata edit modified source/content", score, chapters, content)
	}
}

func TestDirectBookCoverUploadAndETag(t *testing.T) {
	h, db := serviceFixture(t)
	_ = h
	dir := t.TempDir()
	for _, sub := range []string{"novels", "covers", "collected"} {
		_ = os.Mkdir(filepath.Join(dir, sub), 0700)
	}
	r, err := reader.Open(filepath.Join(dir, "novels"), 1, filepath.Join(dir, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	mgr, err := management.Open(db, r, filepath.Join(dir, "novels"), filepath.Join(dir, "covers"), filepath.Join(dir, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	defer mgr.Close()
	cfg, _ := gateway.Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	mux := http.NewServeMux()
	manageAPI{store: nil, jobs: mgr}.register(mux)
	wrapped := cfg.Wrap(mux)

	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 120, 180))
	img.Set(1, 1, color.White)
	_ = png.Encode(&imgBuf, img)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("cover", "c.png")
	_, _ = part.Write(imgBuf.Bytes())
	_ = mw.Close()

	req := httptest.NewRequest("POST", "/api/v1/books/42/cover", &body)
	req.Header.Set("Remote-User", "owner")
	req.Header.Set("Origin", "https://library.test")
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, req)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "/api/v1/books/42/cover?v=") {
		t.Fatalf("upload cover failed: %d %s", w.Code, w.Body.String())
	}

	reqGet := httptest.NewRequest("GET", "/api/v1/books/42/cover", nil)
	reqGet.Header.Set("Remote-User", "owner")
	wGet := httptest.NewRecorder()
	wrapped.ServeHTTP(wGet, reqGet)
	if wGet.Code != 200 || wGet.Header().Get("ETag") == "" {
		t.Fatalf("get cover failed: %d %v", wGet.Code, wGet.Header())
	}
	req304 := httptest.NewRequest("GET", "/api/v1/books/42/cover", nil)
	req304.Header.Set("Remote-User", "owner")
	req304.Header.Set("If-None-Match", wGet.Header().Get("ETag"))
	w304 := httptest.NewRecorder()
	wrapped.ServeHTTP(w304, req304)
	if w304.Code != 304 {
		t.Fatalf("expected 304 on matching ETag, got %d", w304.Code)
	}
}
