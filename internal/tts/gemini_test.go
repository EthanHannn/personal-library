package tts

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

func TestGeminiDisabledRejectsDefaultVoice(t *testing.T) {
	for _, key := range []string{testKey, ""} {
		s, err := New(t.Context(), nil, Config{APIKey: key, DefaultVoice: "gemini-flash:Aoede"}, t.TempDir())
		if s != nil || err == nil || !strings.Contains(err.Error(), "GOOGLE_TTS_ENABLE_GEMINI") {
			t.Fatalf("关闭开关时接受了 Gemini 默认音色：%v", err)
		}
	}
}

func TestGeminiDisabledRejectsSynthesis(t *testing.T) {
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("关闭开关时请求了上游")
		replyAudio(w, r)
	}, nil)
	for _, voice := range voices {
		if voice.modelName == "" {
			continue
		}
		if _, _, err := s.Synthesize(t.Context(), "正文", voice.ID); !errors.Is(err, ErrInvalidRequest) {
			t.Errorf("关闭开关时未拒绝音色 %q：%v", voice.ID, err)
		}
	}
	if got := usageNow(t, s); got != (Usage{}) {
		t.Fatalf("拒绝的请求占用了额度：%+v", got)
	}
}

func TestGeminiPayloadCostAndCache(t *testing.T) {
	payloads := make(chan map[string]map[string]string, 4)
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		payloads <- body
		replyAudio(w, r)
	}, func(cfg *Config) {
		cfg.EnableGemini = true
		cfg.DefaultVoice = "gemini-flash:Aoede"
	})

	for _, tc := range []struct {
		voice, style, model, short, text string
		hit                              bool
	}{
		{"", "", "gemini-2.5-flash-tts", "Aoede", "甲😀", false},
		{"gemini-flash:Aoede", "story", "", "", "甲😀", true},
		{"gemini-flash:Aoede", "calm", "gemini-2.5-flash-tts", "Aoede", "甲😀", false},
		{"gemini-pro:Charon", "calm", "gemini-2.5-pro-tts", "Charon", "甲😀", false},
		{"gemini-flash:Aoede", "plain", "gemini-2.5-flash-tts", "Aoede", strings.Repeat("乙", 30), false},
	} {
		got, hit, err := s.Synthesize(t.Context(), tc.text, tc.voice, tc.style)
		if string(got) != "ID3" || hit != tc.hit || err != nil {
			t.Fatalf("合成结果 %q, hit=%v, err=%v", got, hit, err)
		}
		if hit {
			continue
		}
		body := <-payloads
		style, _ := findStyle(tc.style)
		if len(body) != 3 || len(body["voice"]) != 3 || body["voice"]["modelName"] != tc.model ||
			body["voice"]["name"] != tc.short || body["voice"]["languageCode"] != "cmn-CN" ||
			len(body["input"]) != 2 || body["input"]["text"] != tc.text || body["input"]["prompt"] != style.prompt ||
			len(body["audioConfig"]) != 1 || body["audioConfig"]["audioEncoding"] != "MP3" {
			t.Fatalf("上游请求不符合契约：%v", body)
		}
	}
	if u := usageNow(t, s); u != (Usage{36, 36, 16500}) {
		t.Fatalf("最低预留或按字计费错误：%+v", u)
	}
}

func TestStyledCacheKeyVersionAndPrompt(t *testing.T) {
	const body = "小说😀"
	voice, _ := findVoice("gemini-flash:Aoede")
	style, _ := findStyle(defaultStyle)
	prompt := sha256.Sum256([]byte(style.prompt))
	raw := strings.Join([]string{"v2", "mp3", voice.ID, voice.modelName, style.ID, fmt.Sprintf("%x", prompt[:4]), body}, "\x00")
	key := styledCacheKey(voice, style, body)
	if want := fmt.Sprintf("%x.mp3", sha256.Sum256([]byte(raw))); key != want {
		t.Fatalf("缓存键 %s，预期 %s", key, want)
	}
	style.prompt += "。"
	if styledCacheKey(voice, style, body) == key {
		t.Fatal("风格提示词更新后复用了旧音频")
	}
	legacy, _ := findVoice(defaultVoice)
	if want := fmt.Sprintf("%x.mp3", sha256.Sum256([]byte("v1\x00mp3\x00"+defaultVoice+"\x00"+body))); styledCacheKey(legacy, style, body) != want {
		t.Fatal("旧音色缓存键发生变化")
	}
}

func TestQueuedFlightsAreBoundedAndOrphanDoesNotSend(t *testing.T) {
	var sent atomic.Int32
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		sent.Add(1)
		replyAudio(w, r)
	}, nil)
	s.slot <- struct{}{}
	defer func() { <-s.slot }()
	results := make(chan error, maxFlights)
	cancels := make([]context.CancelFunc, 0, maxFlights)
	for i := range maxFlights {
		ctx, cancel := context.WithCancel(t.Context())
		cancels = append(cancels, cancel)
		defer cancel()
		waiter := waitingContext{Context: ctx, waiting: make(chan struct{})}
		go func() {
			_, _, err := s.Synthesize(waiter, fmt.Sprintf("排队%d", i), "")
			results <- err
		}()
		<-waiter.waiting
	}
	if _, _, err := s.Synthesize(t.Context(), "超过上限", ""); !errors.Is(err, ErrBusy) {
		t.Fatalf("超限请求得到了 %v", err)
	}
	for _, cancel := range cancels {
		cancel()
	}
	for range maxFlights {
		if err := <-results; !errors.Is(err, context.Canceled) {
			t.Fatalf("取消后得到 %v", err)
		}
	}
	s.workers.Wait()
	s.mu.Lock()
	flights, workers := len(s.flights), s.inFlight
	s.mu.Unlock()
	if flights != 0 || workers != 0 || sent.Load() != 0 || usageNow(t, s) != (Usage{}) {
		t.Fatalf("仍有在途任务、发送或扣费：任务=%d 存活=%d 发送=%d", flights, workers, sent.Load())
	}
}

func TestSentFlightFinishesAfterLastWaiterLeaves(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	s := newTestService(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-release:
			replyAudio(w, r)
		case <-r.Context().Done():
		}
	}, nil)
	defer close(release)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, _, err := s.Synthesize(ctx, "已经发送", "")
		result <- err
	}()
	<-started
	cancel()
	if err := <-result; !errors.Is(err, context.Canceled) {
		t.Fatalf("等待方没有及时离开：%v", err)
	}
	s.mu.Lock()
	call := s.flights[cacheKey(defaultVoice, "已经发送")]
	s.mu.Unlock()
	if call == nil {
		t.Fatal("已发出的共享任务被移除")
	}
	release <- struct{}{}
	<-call.done
	if audio, hit, err := s.Synthesize(t.Context(), "已经发送", ""); err != nil || !hit || string(audio) != "ID3" {
		t.Fatalf("已发出的任务没有写入缓存：%q, %v, %v", audio, hit, err)
	}
	if got := usageNow(t, s); got != (Usage{4, 4, 120}) {
		t.Fatalf("计账未保留：%+v", got)
	}
}
