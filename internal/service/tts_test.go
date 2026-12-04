package service

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/EthanHannn/personal-library/internal/storage"
	"github.com/EthanHannn/personal-library/internal/tts"
)

type speechResponse struct {
	*httptest.ResponseRecorder
	deadline time.Time
}

func (w *speechResponse) SetWriteDeadline(deadline time.Time) error {
	w.deadline = deadline
	return nil
}

func postSpeech(handler http.Handler, body string) *speechResponse {
	r := httptest.NewRequest("POST", "/api/v1/tts/synthesize", strings.NewReader(body))
	r.Header.Set("Remote-User", "owner")
	r.Header.Set("Origin", "https://library.test")
	r.Header.Set("Content-Type", "application/json")
	w := &speechResponse{ResponseRecorder: httptest.NewRecorder()}
	handler.ServeHTTP(w, r)
	return w
}

func TestTTSDisabledAndMediaPolicy(t *testing.T) {
	h, _ := serviceFixture(t)
	config := call(h, "GET", "/api/v1/tts/config", "owner")
	if config.Code != 200 || strings.TrimSpace(config.Body.String()) != `{"enabled":false}` {
		t.Fatalf("unexpected disabled config: %d %s", config.Code, config.Body.String())
	}
	w := postSpeech(h, `{"text":"正文"}`)
	if w.Code != 503 || !strings.Contains(w.Body.String(), `"tts_disabled"`) {
		t.Fatalf("unexpected disabled synthesis: %d %s", w.Code, w.Body.String())
	}
	csp := call(h, "GET", "/read/42", "owner").Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "media-src 'self' blob:;") {
		t.Fatalf("reader CSP does not allow blob audio: %q", csp)
	}
}

func TestTTSConfigAndSynthesisHTTPContract(t *testing.T) {
	const fakeKey = "fake-speech-key-for-test"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		for word, code := range map[string]int{"拒绝": 401, "禁止": 403} {
			if strings.Contains(string(body), word) {
				w.WriteHeader(code)
				_, _ = io.WriteString(w, fakeKey+" "+word)
				return
			}
		}
		_, _ = io.WriteString(w, `{"audioContent":"SUQz"}`)
	}))
	t.Cleanup(upstream.Close)
	newHandler := func(t *testing.T, enableGemini bool) http.Handler {
		t.Helper()
		h, _ := serviceFixture(t, func(db *storage.Database) *tts.Service {
			speech, err := tts.New(t.Context(), db, tts.Config{
				APIKey: fakeKey, BaseURL: upstream.URL, CacheMaxMB: 1, EnableGemini: enableGemini,
				DailyCharLimit: 100, MonthlyCharLimit: 500, TotalBudgetMicroUSD: 10000,
			}, filepath.Join(t.TempDir(), "tts-cache"))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { speech.Close() })
			return speech
		})
		return h
	}
	h := newHandler(t, false)
	const geminiRequest = `{"text":"正文","voice":"gemini-flash:Aoede","style":"calm"}`
	for _, tc := range []struct {
		body   string
		status int
		code   string
	}{
		{`{"text":"正文","other":true}`, 400, "invalid_tts_request"},
		{`{"text":"正文"} {}`, 400, "invalid_tts_request"},
		{`{"text":100}`, 400, "invalid_tts_request"},
		{`{"text":"正文","voice":"unknown"}`, 400, "invalid_tts_request"},
		{geminiRequest, 400, "invalid_tts_request"},
		{`{"text":"正文","style":"unknown"}`, 400, "invalid_tts_request"},
		{`{"text":"正文","style":123}`, 400, "invalid_tts_request"},
		{strings.Repeat(" ", ttsBodyLimit+1), 413, "payload_too_large"},
		{`{"text":"拒绝"}`, 502, "tts_upstream"},
		{`{"text":"禁止"}`, 502, "tts_upstream"},
	} {
		w := postSpeech(h, tc.body)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.code) ||
			strings.Contains(w.Body.String(), fakeKey) || strings.Contains(w.Body.String(), "拒绝") || strings.Contains(w.Body.String(), "禁止") {
			t.Fatalf("unexpected error response: status=%d body=%s", w.Code, w.Body.String())
		}
	}
	valid := `{"text":"正文","style":"calm"}`
	for _, cache := range []string{"miss", "hit"} {
		w := postSpeech(h, valid+strings.Repeat(" ", ttsBodyLimit-len(valid)))
		if w.Code != 200 || w.Body.String() != "ID3" || w.Header().Get("X-TTS-Cache") != cache ||
			w.Header().Get("Cache-Control") != "private, no-store" ||
			w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("Content-Type") != "audio/mpeg" {
			t.Fatalf("invalid %s response: %d %v %s", cache, w.Code, w.Header(), w.Body.String())
		}
		if left := time.Until(w.deadline); left < 34*time.Second || left > 35*time.Second {
			t.Fatalf("unexpected write deadline: %s", left)
		}
	}
	w := call(h, "GET", "/api/v1/tts/config", "owner")
	var cfg tts.PublicConfig
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &cfg) != nil || !cfg.Enabled || len(cfg.Voices) != 16 ||
		strings.Contains(w.Body.String(), `"styles"`) || strings.Contains(w.Body.String(), `"defaultStyle"`) ||
		cfg.Usage == nil || *cfg.Usage != (tts.Usage{DailyChars: 6, MonthlyChars: 6, TotalMicroUSD: 180}) ||
		cfg.DefaultVoice != "cmn-CN-Chirp3-HD-Aoede" || strings.Contains(w.Body.String(), fakeKey) ||
		!strings.Contains(w.Body.String(), `"dailyCharLimit":100`) {
		t.Fatalf("unexpected enabled config: %d %s", w.Code, w.Body.String())
	}
	for _, voice := range cfg.Voices {
		switch voice.Tier {
		case "chirp3-hd", "wavenet", "standard":
		default:
			t.Errorf("unexpected voice in default config: %+v", voice)
		}
	}

	t.Run("Gemini enabled", func(t *testing.T) {
		h := newHandler(t, true)
		w := call(h, "GET", "/api/v1/tts/config", "owner")
		var cfg tts.PublicConfig
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &cfg) != nil || !cfg.Enabled || len(cfg.Voices) != 28 ||
			len(cfg.Styles) != 4 || cfg.DefaultStyle != "story" ||
			strings.Contains(w.Body.String(), `"modelName"`) || strings.Contains(w.Body.String(), `"prompt"`) {
			t.Fatalf("unexpected Gemini config: %d %s", w.Code, w.Body.String())
		}
		audio := postSpeech(h, geminiRequest)
		if audio.Code != 200 || audio.Body.String() != "ID3" || audio.Header().Get("X-TTS-Cache") != "miss" {
			t.Fatalf("unexpected Gemini synthesis: %d %s", audio.Code, audio.Body.String())
		}
	})
}
