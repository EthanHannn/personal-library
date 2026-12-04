package tts

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/EthanHannn/personal-library/internal/storage"
)

const testKey = "fake-cloud-speech-key"

func newTestService(t *testing.T, handler http.HandlerFunc, configure func(*Config)) *Service {
	t.Helper()
	ctx := context.Background()
	upstream := httptest.NewServer(handler)
	t.Cleanup(upstream.Close)
	dir := t.TempDir()
	path := filepath.Join(dir, "library.db")
	if err := storage.Migrate(ctx, path); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	cfg := Config{
		APIKey: testKey, BaseURL: upstream.URL, DefaultVoice: defaultVoice,
		DailyCharLimit: 200000, MonthlyCharLimit: 3000000, TotalBudgetMicroUSD: 250000000, CacheMaxMB: 1,
	}
	if configure != nil {
		configure(&cfg)
	}
	s, err := New(ctx, db, cfg, filepath.Join(dir, "tts-cache"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func replyAudio(w http.ResponseWriter, _ *http.Request) {
	_, _ = io.WriteString(w, `{"audioContent":"SUQz"}`)
}

func usageNow(t *testing.T, s *Service) Usage {
	t.Helper()
	u, err := readUsage(t.Context(), s.db.Read, periodsAt(s.now()))
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestValidateVoiceAndText(t *testing.T) {
	s := newTestService(t, replyAudio, func(cfg *Config) { cfg.EnableGemini = true })
	for _, input := range []struct{ text, voice string }{
		{" \n　", ""}, {strings.Repeat("中", 601), ""}, {strings.Repeat("😀", 601), ""},
		{string([]byte{0xff}), ""}, {"正常", "unknown-voice"},
	} {
		if _, _, err := s.Synthesize(t.Context(), input.text, input.voice); err != ErrInvalidRequest {
			t.Errorf("expected input validation error, got %v", err)
		}
	}
	if got := usageNow(t, s); got != (Usage{}) {
		t.Fatalf("invalid input reserved usage: %+v", got)
	}
	if _, _, err := s.Synthesize(t.Context(), strings.Repeat("😀", 600), "cmn-CN-Standard-D"); err != nil {
		t.Fatal(err)
	}
	if got := usageNow(t, s); got != (Usage{600, 600, 2400}) {
		t.Fatalf("incorrect UTF-8 character count or voice cost: %+v", got)
	}
	config, err := s.PublicConfig(t.Context())
	if err != nil || len(config.Voices) != 28 || len(config.Styles) != 4 || config.DefaultStyle != defaultStyle {
		t.Fatalf("voice list: %+v, %v", config, err)
	}
	seen := make(map[string]bool)
	for i, voice := range config.Voices {
		rate := map[string]int64{"chirp3-hd": 30, "wavenet": 4, "standard": 4, "gemini-flash": 150, "gemini-pro": 300}[voice.Tier]
		if seen[voice.ID] || voice.Name == "" || voice.Lang != "cmn-CN" || rate == 0 || voice.MicroUSDPerChar != rate ||
			voice.SupportsStyle != (i >= 16) || (i < 16 && voice.upstreamName != voice.ID) {
			t.Fatalf("invalid whitelist entry: %+v", voice)
		}
		seen[voice.ID] = true
	}
	for _, style := range config.Styles {
		if n := len(style.prompt); n == 0 || n > 4000 || (style.ID == defaultStyle && n > 120) {
			t.Errorf("风格 %s 的提示词长度为 %d 字节", style.ID, n)
		}
	}
}

func TestRequestShapeAndCacheBypassBudget(t *testing.T) {
	var calls atomic.Int32
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.RequestURI() != "/v1/text:synthesize" || r.Method != http.MethodPost ||
			r.Header.Get("X-Goog-Api-Key") != testKey || r.Header.Get("Content-Type") != "application/json" {
			t.Error("unexpected speech request method, path or headers")
		}
		want := map[string]map[string]string{
			"input": {"text": "你好"}, "voice": {"languageCode": "cmn-CN", "name": defaultVoice},
			"audioConfig": {"audioEncoding": "MP3"},
		}
		var got map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("unexpected speech request body: %v, %v", got, err)
		}
		replyAudio(w, r)
	}, func(cfg *Config) { cfg.DailyCharLimit = 2 })
	for _, input := range []struct {
		text, voice string
		hit         bool
	}{
		{"　你好 \n", "", false}, {"你好", defaultVoice, true},
	} {
		got, hit, err := s.Synthesize(t.Context(), input.text, input.voice, "calm")
		if string(got) != "ID3" || hit != input.hit || err != nil {
			t.Fatalf("unexpected synthesis result: %q, %v, %v", got, hit, err)
		}
	}
	if got := usageNow(t, s); calls.Load() != 1 || got != (Usage{2, 2, 60}) {
		t.Fatalf("cache hit should be free: calls=%d usage=%+v", calls.Load(), got)
	}
}

type waitingContext struct {
	context.Context
	waiting chan struct{}
}

func (c waitingContext) Done() <-chan struct{} {
	close(c.waiting)
	return c.Context.Done()
}

func TestSingleFlightSurvivesOneWaiterCancellation(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
		}
		select {
		case <-release:
			replyAudio(w, r)
		case <-r.Context().Done():
		}
	}, func(cfg *Config) { cfg.CacheMaxMB = 0 })
	defer close(release)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	first, second := make(chan error, 1), make(chan error, 1)
	go func() {
		_, _, err := s.Synthesize(ctx, "相同正文", "")
		first <- err
	}()
	<-started
	waiter := waitingContext{Context: t.Context(), waiting: make(chan struct{})}
	go func() {
		audio, hit, err := s.Synthesize(waiter, "相同正文", "")
		if err == nil && (string(audio) != "ID3" || hit) {
			err = fmt.Errorf("unexpected shared audio: %q, %v", audio, hit)
		}
		second <- err
	}()
	<-waiter.waiting
	cancel()
	if err := <-first; err != context.Canceled {
		t.Errorf("expected canceled waiter, got %v", err)
	}
	// 上游仍在等待时，数据库写连接应可供其他业务使用。
	if _, err := s.db.Write.ExecContext(t.Context(), "UPDATE tts_usage SET updated_at=updated_at"); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	if err := <-second; err != nil {
		t.Fatal(err)
	}
	if got := usageNow(t, s); calls.Load() != 1 || got != (Usage{4, 4, 120}) {
		t.Fatalf("shared call used quota more than once: calls=%d usage=%+v", calls.Load(), got)
	}
}

func TestConcurrentLastQuota(t *testing.T) {
	for _, period := range []string{"daily", "monthly", "total"} {
		t.Run(period, func(t *testing.T) {
			var calls atomic.Int32
			s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				replyAudio(w, r)
			}, func(cfg *Config) {
				switch period {
				case "daily":
					cfg.DailyCharLimit = 1
				case "monthly":
					cfg.MonthlyCharLimit = 1
				case "total":
					cfg.TotalBudgetMicroUSD = 30
				}
			})
			start := make(chan struct{})
			results := make(chan error, 2)
			for _, word := range []string{"甲", "乙"} {
				go func() {
					<-start
					_, _, err := s.Synthesize(t.Context(), word, "")
					results <- err
				}()
			}
			close(start)
			a, b := <-results, <-results
			if !((a == nil && b == ErrQuotaExceeded) || (a == ErrQuotaExceeded && b == nil)) ||
				calls.Load() != 1 || usageNow(t, s) != (Usage{1, 1, 30}) {
				t.Fatalf("last quota allowed more or less than one call: %v, %v, calls=%d", a, b, calls.Load())
			}
		})
	}
}

func TestZeroQuotaAndBeijingExpiry(t *testing.T) {
	for _, scenario := range []struct {
		name      string
		configure func(*Config)
	}{
		{"daily", func(c *Config) { c.DailyCharLimit = 0 }},
		{"monthly", func(c *Config) { c.MonthlyCharLimit = 0 }},
		{"total", func(c *Config) { c.TotalBudgetMicroUSD = 0 }},
		{"expired", func(c *Config) { c.ExpiresAt = time.Date(2026, 12, 1, 0, 0, 0, 0, beijing) }},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			s := newTestService(t, func(http.ResponseWriter, *http.Request) {
				t.Error("quota rejection contacted the provider")
			}, scenario.configure)
			s.now = func() time.Time { return time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC) }
			if _, _, err := s.Synthesize(t.Context(), "字", ""); err != ErrQuotaExceeded {
				t.Fatalf("expected quota rejection: %v", err)
			}
			if got := usageNow(t, s); got != (Usage{}) {
				t.Fatalf("rejected request reserved usage: %+v", got)
			}
		})
	}

	boundary := time.Date(2026, 12, 1, 0, 0, 0, 0, beijing)
	s := newTestService(t, replyAudio, func(c *Config) { c.ExpiresAt = boundary })
	now := boundary.Add(-time.Nanosecond)
	s.now = func() time.Time { return now.UTC() }
	if _, _, err := s.Synthesize(t.Context(), "月底", ""); err != nil {
		t.Fatal(err)
	}
	oldPeriods := periodsAt(now.UTC())
	if oldPeriods != ([3]string{"day:2026-11-30", "month:2026-11", "total"}) || usageNow(t, s) != (Usage{2, 2, 60}) {
		t.Fatalf("invalid accounting before Beijing midnight: %v", oldPeriods)
	}
	now = boundary
	if _, hit, err := s.Synthesize(t.Context(), "月底", ""); !hit || err != nil {
		t.Fatalf("expired cache hit: %v, %v", hit, err)
	}
	if got := usageNow(t, s); got != (Usage{0, 0, 60}) || periodsAt(now.UTC())[0] != "day:2026-12-01" {
		t.Fatalf("invalid accounting after Beijing midnight: %+v", got)
	}
}

func TestProviderErrorsAreSanitizedAndKeepReservation(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	oldLog := log.Writer()
	oldFlags := log.Flags()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() {
		slog.SetDefault(old)
		log.SetOutput(oldLog)
		log.SetFlags(oldFlags)
	})
	for _, scenario := range []struct {
		status int
		want   error
	}{
		{401, ErrUpstream}, {403, ErrUpstream}, {429, ErrUpstreamRateLimited}, {500, ErrUpstream},
	} {
		t.Run(fmt.Sprint(scenario.status), func(t *testing.T) {
			s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(scenario.status)
				_, _ = io.WriteString(w, r.Header.Get("X-Goog-Api-Key")+" 需要保密的正文")
			}, nil)
			if _, _, err := s.Synthesize(t.Context(), "需要保密的正文", ""); err != scenario.want {
				t.Fatalf("unexpected provider error: %v", err)
			}
			if got := usageNow(t, s); got != (Usage{7, 7, 210}) {
				t.Fatalf("provider error released reservation: %+v", got)
			}
		})
	}
	if strings.Contains(logs.String(), testKey) || strings.Contains(logs.String(), "需要保密的正文") {
		t.Fatal("speech error exposed private request data in logs")
	}
}

func TestProviderTimeoutAndUnsentRefund(t *testing.T) {
	started := make(chan struct{})
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		close(started)
		<-r.Context().Done()
	}, nil)
	s.timeout = 500 * time.Millisecond
	if _, _, err := s.Synthesize(t.Context(), "等待", ""); err != ErrUpstreamTimeout {
		t.Fatalf("expected timeout: %v", err)
	}
	select {
	case <-started:
	default:
		t.Fatal("timeout occurred before reaching the test upstream")
	}
	if got := usageNow(t, s); got != (Usage{2, 2, 60}) {
		t.Fatalf("timed-out request released reservation: %+v", got)
	}

	unsent := newTestService(t, replyAudio, func(cfg *Config) { cfg.BaseURL = "://invalid" })
	if _, _, err := unsent.Synthesize(t.Context(), "退回", ""); err != ErrUpstream {
		t.Fatalf("unexpected invalid request error: %v", err)
	}
	if got := usageNow(t, unsent); got != (Usage{}) {
		t.Fatalf("unsent request kept reservation: %+v", got)
	}
}

func TestProviderRejectsRedirectAndResponseLimits(t *testing.T) {
	var redirectCalls atomic.Int32
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			redirectCalls.Add(1)
			replyAudio(w, r)
			return
		}
		switch r.Header.Get("Content-Type") {
		case "application/json":
			var input struct{ Input struct{ Text string } }
			_ = json.NewDecoder(r.Body).Decode(&input)
			switch input.Input.Text {
			case "redirect":
				http.Redirect(w, r, "/redirect", http.StatusTemporaryRedirect)
			case "body":
				_, _ = io.WriteString(w, strings.Repeat(" ", maxResponseBytes+1))
			case "audio":
				_ = json.NewEncoder(w).Encode(map[string]string{"audioContent": base64.StdEncoding.EncodeToString(make([]byte, maxAudioBytes+1))})
			case "empty":
				_, _ = io.WriteString(w, `{"audioContent":""}`)
			case "base64":
				_, _ = io.WriteString(w, `{"audioContent":"!"}`)
			}
		default:
			t.Error("unexpected request type")
		}
	}, nil)
	for _, text := range []string{"redirect", "body", "audio", "empty", "base64"} {
		if _, _, err := s.Synthesize(t.Context(), text, ""); !errors.Is(err, ErrUpstream) {
			t.Errorf("expected bad %s response rejection, got %v", text, err)
		}
	}
	if redirectCalls.Load() != 0 {
		t.Fatal("provider redirect was followed")
	}
}
