package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/EthanHannn/personal-library/internal/gateway"
)

func TestRequestBudgets(t *testing.T) {
	c, _ := gateway.Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	for _, item := range []struct {
		method, path, media string
		budget              time.Duration
	}{
		{"POST", "/api/v1/manage/uploads", "multipart/form-data; boundary=test", 30 * time.Minute},
		{"POST", "/api/v1/books/42/cover", "multipart/form-data; boundary=test", 2 * time.Minute},
		{"GET", "/api/v1/books/42/cover", "", 5 * time.Second},
		{"POST", "/api/v1/books/42/other/cover", "application/json", 5 * time.Second},
		{"POST", "/api/v1/manage/jobs", "application/json", 5 * time.Second},
		{"GET", "/api/v1/me", "", 5 * time.Second},
	} {
		t.Run(item.method+" "+item.path, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc(item.method+" "+item.path, func(w http.ResponseWriter, r *http.Request) {
				deadline, ok := r.Context().Deadline()
				left := time.Until(deadline)
				if !ok || left <= item.budget-time.Second || left > item.budget {
					t.Errorf("deadline in %s, want about %s", left, item.budget)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			app := &App{requests: make(chan struct{}, 8)}
			r := httptest.NewRequest(item.method, item.path, nil)
			r.Header.Set("Remote-User", "owner")
			r.Header.Set("Origin", c.Origin)
			r.Header.Set("Content-Type", item.media)
			w := httptest.NewRecorder()
			app.Handler(c, mux, "test").ServeHTTP(w, r)
			if w.Code != http.StatusNoContent {
				t.Fatal(w.Code, w.Body.String())
			}
		})
	}
}
