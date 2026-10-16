package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/EthanHannn/personal-library/internal/gateway"
	"github.com/EthanHannn/personal-library/internal/management"
	"github.com/EthanHannn/personal-library/internal/reader"
)

func TestUploadedBookHTTPPreviewConfirmAndCover(t *testing.T) {
	_, db := serviceFixture(t)
	ctx := context.Background()
	dir := t.TempDir()
	for _, name := range []string{"novels", "collected", "covers"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	r, err := reader.Open(filepath.Join(dir, "novels"), 2, filepath.Join(dir, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	m, err := management.Open(db, r, filepath.Join(dir, "novels"), filepath.Join(dir, "covers"), filepath.Join(dir, "collected"))
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	c, _ := gateway.Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	h, err := New(ctx, db, r, c, fstest.MapFS{"index.html": {Data: []byte("test")}}, m)
	if err != nil {
		t.Fatal(err)
	}
	var body, imageData bytes.Buffer
	png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 60, 80)))
	w := multipart.NewWriter(&body)
	w.WriteField("metadata", `{"title":"HTTP上传书","author":"HTTP作者","encoding":"utf-8","intro":"部分下载"}`)
	file, _ := w.CreateFormFile("txt", "../../outside.txt")
	file.Write([]byte("第1章 开始\n" + strings.Repeat("这是上传测试正文。\n", 60000) + "第2章 结束\n末章。\n"))
	file, _ = w.CreateFormFile("cover", "../../outside.png")
	file.Write(imageData.Bytes())
	w.Close()
	upload := func(user, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/v1/manage/uploads", bytes.NewReader(body.Bytes()))
		req.Header.Set("Content-Type", w.FormDataContentType())
		req.Header.Set("Remote-User", user)
		req.Header.Set("Origin", origin)
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		return out
	}
	if got := upload("", c.Origin); got.Code != 401 {
		t.Fatal(got.Code)
	}
	if got := upload("owner", "https://wrong.test"); got.Code != 403 {
		t.Fatal(got.Code)
	}
	got := upload("owner", c.Origin)
	if got.Code != 202 || !strings.HasPrefix(got.Header().Get("Content-Type"), "application/json") {
		t.Fatal(got.Code, got.Header(), got.Body.String())
	}
	var job management.Job
	json.Unmarshal(got.Body.Bytes(), &job)
	m.RunOne(ctx)
	got = call(h, "GET", "/api/v1/manage/jobs/"+job.ID, "owner")
	json.Unmarshal(got.Body.Bytes(), &job)
	var preview management.Preview
	json.Unmarshal(job.Result, &preview)
	if job.Status != "review" || preview.ChapterCount != 2 || preview.Cover == nil {
		t.Fatal(got.Body.String())
	}
	if got := call(h, "GET", "/api/v1/manage/jobs/"+job.ID+"/cover", ""); got.Code != 401 {
		t.Fatal(got.Code)
	}
	if got := call(h, "GET", "/api/v1/manage/jobs/"+job.ID+"/cover", "owner"); got.Code != 200 || got.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatal(got.Code, got.Body.String())
	}
	got = shelfRequest(h, "POST", "/api/v1/manage/jobs/"+job.ID+"/confirm", `{}`, "owner", c.Origin)
	if got.Code != 200 {
		t.Fatal(got.Code, got.Body.String())
	}
	m.RunOne(ctx)
	job, _ = m.Job(ctx, job.ID)
	json.Unmarshal(job.Result, &preview)
	if job.Status != "completed" {
		t.Fatal(job)
	}
	for _, path := range []string{fmt.Sprintf("/api/v1/books/%d", preview.BookID), fmt.Sprintf("/api/v1/books/%d/cover", preview.BookID), fmt.Sprintf("/api/v1/books/%d/chapters/2/content", preview.BookID)} {
		if got := call(h, "GET", path, "owner"); got.Code != 200 {
			t.Fatal(path, got.Code, got.Body.String())
		}
	}
	got = upload("owner", c.Origin)
	var retry management.Job
	json.Unmarshal(got.Body.Bytes(), &retry)
	if retry.ID != job.ID || retry.Status != "completed" {
		t.Fatal("repeat did not return receipt", got.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "outside.txt")); !os.IsNotExist(err) {
		t.Fatal("client filename used as path")
	}
	coverJobPath := fmt.Sprintf("/api/v1/books/%d/cover-jobs", preview.BookID)
	if got := shelfRequest(h, "POST", coverJobPath, `{"refresh":true}`, "owner", "https://wrong.test"); got.Code != 403 {
		t.Fatal("cross-origin cover refresh accepted", got.Code)
	}
	got = shelfRequest(h, "POST", coverJobPath, `{"refresh":true}`, "owner", c.Origin)
	var refresh management.Job
	if err := json.Unmarshal(got.Body.Bytes(), &refresh); err != nil || got.Code != 202 || !refresh.Input.Refresh || refresh.Input.BookID != preview.BookID {
		t.Fatal("explicit refresh not persisted", got.Code, got.Body.String(), err)
	}
}
