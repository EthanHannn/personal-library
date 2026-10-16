package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/EthanHannn/personal-library/internal/gateway"
)

func TestOnlyUploadReceivesLongRequestBudget(t *testing.T) {
	mux := http.NewServeMux()
	check := func(w http.ResponseWriter, r *http.Request) {
		deadline, ok := r.Context().Deadline()
		left := time.Until(deadline)
		long := r.Method == "POST" && r.URL.Path == "/api/v1/manage/uploads"
		if !ok || (long && left < 29*time.Minute) || (!long && left > 5*time.Second) {
			t.Errorf("%s %s: deadline %s", r.Method, r.URL.Path, left)
		}
		w.WriteHeader(204)
	}
	mux.HandleFunc("POST /api/v1/manage/uploads", check)
	mux.HandleFunc("POST /api/v1/manage/jobs", check)
	mux.HandleFunc("GET /api/v1/me", check)
	app := &App{requests: make(chan struct{}, 8)}
	c, _ := gateway.Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	h := app.Handler(c, mux, "test")
	for _, item := range []struct{ method, path, media string }{{"POST", "/api/v1/manage/uploads", "multipart/form-data; boundary=test"}, {"POST", "/api/v1/manage/jobs", "application/json"}, {"GET", "/api/v1/me", ""}} {
		r := httptest.NewRequest(item.method, item.path, nil)
		r.Header.Set("Remote-User", "owner")
		r.Header.Set("Origin", c.Origin)
		r.Header.Set("Content-Type", item.media)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 204 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
