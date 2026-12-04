package tts

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/EthanHannn/personal-library/internal/storage"
)

var (
	ErrDisabled            = errors.New("cloud speech is disabled")
	ErrInvalidRequest      = errors.New("invalid speech request")
	ErrQuotaExceeded       = errors.New("speech quota exceeded")
	ErrBusy                = errors.New("speech synthesis is busy")
	ErrUpstreamRateLimited = errors.New("speech provider rate limited")
	ErrUpstreamTimeout     = errors.New("speech provider timed out")
	ErrUpstream            = errors.New("speech provider unavailable")
)

const (
	maxResponseBytes = 4 << 20
	maxFlights       = 4
)

type flightWaiter struct{ ctx context.Context }

type flight struct {
	done          chan struct{}
	waiters       int
	clients       map[*flightWaiter]struct{}
	cancelPreSend context.CancelFunc
	audio         []byte
	hit           bool
	err           error
}

type Service struct {
	cfg     Config
	db      *storage.Database
	cache   *diskCache
	client  *http.Client
	ctx     context.Context
	cancel  context.CancelFunc
	now     func() time.Time
	timeout time.Duration

	mu        sync.Mutex
	flights   map[string]*flight
	inFlight  int
	workers   sync.WaitGroup
	closeOnce sync.Once
	closeErr  error

	slot     chan struct{}
	tokens   float64
	refilled time.Time
}

func New(ctx context.Context, db *storage.Database, cfg Config, cachePath string) (*Service, error) {
	cfg.Enabled = cfg.APIKey != ""
	if cfg.DefaultVoice == "" {
		cfg.DefaultVoice = defaultVoice
	}
	voice, ok := findVoice(cfg.DefaultVoice)
	if ok && !voice.available(cfg.EnableGemini) {
		return nil, errors.New("GOOGLE_TTS_DEFAULT_VOICE requires GOOGLE_TTS_ENABLE_GEMINI=true for Gemini voices")
	}
	s := &Service{cfg: cfg, db: db, now: time.Now, timeout: 25 * time.Second}
	if !s.Enabled() {
		return s, nil
	}
	if !ok {
		return nil, ErrInvalidRequest
	}
	if s.cfg.BaseURL == "" {
		s.cfg.BaseURL = defaultBaseURL
	}
	proxy, err := proxyURL(cfg.ProxyURL)
	if err != nil {
		return nil, err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	if proxy != nil {
		transport.Proxy = http.ProxyURL(proxy)
	}
	s.client = &http.Client{
		Transport:     transport,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	s.cache, err = openCache(cachePath, cfg.CacheMaxMB*(1<<20), maxCacheFiles)
	if err != nil {
		return nil, err
	}
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.flights = make(map[string]*flight)
	s.slot = make(chan struct{}, 1)
	s.tokens = 6
	s.refilled = time.Now()
	return s, nil
}

func (s *Service) Enabled() bool {
	return s != nil && s.cfg.Enabled
}

func (s *Service) Close() error {
	if !s.Enabled() {
		return nil
	}
	s.closeOnce.Do(func() {
		s.mu.Lock()
		s.cancel()
		s.mu.Unlock()
		s.workers.Wait()
		s.client.CloseIdleConnections()
		s.closeErr = s.cache.root.Close()
	})
	return s.closeErr
}

func (s *Service) Synthesize(ctx context.Context, text, voiceID string, styleIDs ...string) ([]byte, bool, error) {
	if !s.Enabled() {
		return nil, false, ErrDisabled
	}
	text = strings.TrimSpace(text)
	chars := int64(utf8.RuneCountInString(text))
	if len(text) > 2400 || chars < 1 || chars > 600 || !utf8.ValidString(text) {
		return nil, false, ErrInvalidRequest
	}
	if voiceID == "" {
		voiceID = s.cfg.DefaultVoice
	}
	voice, ok := findVoice(voiceID)
	if !ok || !voice.available(s.cfg.EnableGemini) {
		return nil, false, ErrInvalidRequest
	}
	var styleID string
	if len(styleIDs) > 1 {
		return nil, false, ErrInvalidRequest
	}
	if len(styleIDs) == 1 {
		styleID = styleIDs[0]
	}
	style, ok := findStyle(styleID)
	if !ok {
		return nil, false, ErrInvalidRequest
	}
	key := styledCacheKey(voice, style, text)
	client := &flightWaiter{ctx: ctx}

	s.mu.Lock()
	if err := ctx.Err(); err != nil {
		s.mu.Unlock()
		return nil, false, err
	}
	if err := s.ctx.Err(); err != nil {
		s.mu.Unlock()
		return nil, false, err
	}
	if audio := s.cache.read(key); audio != nil {
		s.mu.Unlock()
		return audio, true, nil
	}
	call := s.flights[key]
	if call == nil {
		if s.inFlight >= maxFlights {
			s.mu.Unlock()
			return nil, false, ErrBusy
		}
		taskCtx, cancel := context.WithTimeout(s.ctx, s.timeout)
		call = &flight{
			done: make(chan struct{}), clients: make(map[*flightWaiter]struct{}), cancelPreSend: cancel,
		}
		s.flights[key] = call
		s.inFlight++
		s.workers.Add(1)
		go func() {
			defer s.workers.Done()
			defer cancel()
			call.audio, call.hit, call.err = s.synthesize(taskCtx, call, key, text, voice, style, chars)
			s.mu.Lock()
			if s.flights[key] == call {
				delete(s.flights, key)
			}
			s.inFlight--
			close(call.done)
			s.mu.Unlock()
		}()
	}
	call.clients[client] = struct{}{}
	call.waiters++
	s.mu.Unlock()

	select {
	case <-ctx.Done():
		s.mu.Lock()
		delete(call.clients, client)
		call.waiters--
		if call.waiters == 0 && call.cancelPreSend != nil && s.flights[key] == call {
			call.cancelPreSend()
			delete(s.flights, key)
		}
		s.mu.Unlock()
		return nil, false, ctx.Err()
	case <-call.done:
		return call.audio, call.hit, call.err
	}
}

// 即使等待方还未被调度到取消分支，也跳过已经取消的请求。
func (f *flight) hasLiveWaiter() bool {
	for client := range f.clients {
		if client.ctx.Err() == nil {
			return true
		}
	}
	return false
}

func (s *Service) synthesize(ctx context.Context, call *flight, key, text string, voice Voice, style Style, chars int64) ([]byte, bool, error) {
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	case <-ctx.Done():
		return nil, false, ErrBusy
	}
	if ctx.Err() != nil {
		return nil, false, ErrBusy
	}
	if audio := s.cache.read(key); audio != nil {
		return audio, true, nil
	}
	s.mu.Lock()
	allowed := ctx.Err() == nil && call.hasLiveWaiter() && s.takeToken(time.Now())
	s.mu.Unlock()
	if !allowed {
		return nil, false, ErrBusy
	}
	now := s.now()
	if s.expired(now) {
		return nil, false, ErrQuotaExceeded
	}
	periods := periodsAt(now)
	cost := max(chars*voice.MicroUSDPerChar, voice.minReserveMicroUSD)
	if err := s.reserve(ctx, now, periods, chars, cost); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			err = ErrUpstreamTimeout
		}
		return nil, false, err
	}
	audio, attempted, err := s.request(ctx, call, text, voice, style)
	if !attempted {
		s.refund(periods, chars, cost)
	}
	if err != nil {
		return nil, false, err
	}
	s.cache.write(key, audio)
	return audio, false, nil
}

// 调用方持有 s.mu。
func (s *Service) takeToken(now time.Time) bool {
	s.tokens = min(6, s.tokens+now.Sub(s.refilled).Seconds()/2)
	s.refilled = now
	if s.tokens < 1 {
		return false
	}
	s.tokens--
	return true
}

func (s *Service) request(ctx context.Context, call *flight, text string, voice Voice, style Style) ([]byte, bool, error) {
	input := map[string]string{"text": text}
	selection := map[string]string{"languageCode": voice.Lang, "name": voice.upstreamName}
	if voice.modelName != "" {
		input["prompt"] = style.prompt
		selection["modelName"] = voice.modelName
	}
	body, err := json.Marshal(map[string]map[string]string{
		"input": input, "voice": selection, "audioConfig": {"audioEncoding": "MP3"},
	})
	if err != nil {
		return nil, false, ErrUpstream
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(s.cfg.BaseURL, "/")+"/v1/text:synthesize", bytes.NewReader(body))
	if err != nil {
		return nil, false, ErrUpstream
	}
	req.Header.Set("X-Goog-Api-Key", s.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")
	s.mu.Lock()
	err = ctx.Err()
	sent := err == nil && call.hasLiveWaiter()
	if sent {
		// 从此处交给传输层，等待方离开时保留共享任务与预扣。
		call.cancelPreSend = nil
	}
	s.mu.Unlock()
	if !sent {
		return nil, false, upstreamError(err)
	}
	response, err := s.client.Do(req)
	if err != nil {
		return nil, true, upstreamError(err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests {
		return nil, true, ErrUpstreamRateLimited
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || response.ContentLength > maxResponseBytes {
		return nil, true, ErrUpstream
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return nil, true, upstreamError(err)
	}
	var result struct {
		Audio string `json:"audioContent"`
	}
	if len(data) > maxResponseBytes || json.Unmarshal(data, &result) != nil ||
		base64.StdEncoding.DecodedLen(len(result.Audio)) > maxAudioBytes {
		return nil, true, ErrUpstream
	}
	audio, err := base64.StdEncoding.DecodeString(result.Audio)
	if err != nil || len(audio) == 0 || len(audio) > maxAudioBytes {
		return nil, true, ErrUpstream
	}
	return audio, true, nil
}

func upstreamError(err error) error {
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return ErrUpstreamTimeout
	}
	return ErrUpstream
}
