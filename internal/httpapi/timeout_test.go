package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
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
		{"POST", "/api/v1/tts/synthesize", "application/json", 30 * time.Second},
		{"GET", "/api/v1/tts/config", "", 5 * time.Second},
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

func TestTTSRequestsUseAtMostTwoGlobalSlots(t *testing.T) {
	c, _ := gateway.Parse("owner", "https://library.test", "https://auth.test", "https://portal.test")
	app := &App{requests: make(chan struct{}, 8)}
	ttsStarted, readsStarted := make(chan struct{}, 3), make(chan struct{}, 6)
	release := make(chan struct{})
	defer close(release)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/tts/synthesize", func(w http.ResponseWriter, _ *http.Request) {
		ttsStarted <- struct{}{}
		<-release
	})
	mux.HandleFunc("GET /api/v1/books", func(w http.ResponseWriter, _ *http.Request) {
		readsStarted <- struct{}{}
		<-release
	})
	mux.HandleFunc("GET /api/v1/tts/config", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	handler := app.Handler(c, mux, "test")
	request := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Remote-User", "owner")
		r.Header.Set("Origin", c.Origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	wait := func(started <-chan struct{}) {
		t.Helper()
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("request did not enter its handler")
		}
	}
	for range 2 {
		go request("POST", "/api/v1/tts/synthesize")
		wait(ttsStarted)
	}
	if w := request("GET", "/api/v1/tts/config"); w.Code != 204 {
		t.Fatalf("configuration blocked by synthesis slots: %d", w.Code)
	}
	for range 5 {
		go request("GET", "/api/v1/books")
		wait(readsStarted)
	}
	busy := make(chan *httptest.ResponseRecorder, 1)
	go func() { busy <- request("POST", "/api/v1/tts/synthesize") }()
	select {
	case w := <-busy:
		if w.Code != 429 || !strings.Contains(w.Body.String(), `"code":"tts_busy"`) || w.Header().Get("Retry-After") != "1" {
			t.Fatalf("unexpected TTS overload result: %d %s", w.Code, w.Body.String())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("overloaded TTS request waited for a slot")
	}
	go request("GET", "/api/v1/books")
	wait(readsStarted)
	w := request("GET", "/api/v1/tts/config")
	if w.Code != 429 || !strings.Contains(w.Body.String(), `"code":"busy"`) || len(app.requests) != 8 {
		t.Fatalf("global request budget not enforced: %d %s", w.Code, w.Body.String())
	}
}
