package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/EthanHannn/personal-library/internal/gateway"
	"github.com/EthanHannn/personal-library/internal/tts"
)

const ttsBodyLimit = 16 << 10

type ttsAPI struct{ service *tts.Service }

func (a ttsAPI) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/tts/config", a.config)
	mux.HandleFunc("POST /api/v1/tts/synthesize", a.synthesize)
}

func (a ttsAPI) config(w http.ResponseWriter, r *http.Request) {
	config, err := a.service.PublicConfig(r.Context())
	if err != nil {
		gateway.Error(w, 503, "tts_unavailable", "暂时无法读取云端朗读配置")
		return
	}
	jsonResponse(w, config)
}

func (a ttsAPI) synthesize(w http.ResponseWriter, r *http.Request) {
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(35 * time.Second))
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, ttsBodyLimit))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		gateway.Error(w, 413, "payload_too_large", "朗读请求超过 16 KiB")
		return
	}
	if err != nil || !utf8.Valid(raw) {
		invalidTTS(w)
		return
	}
	var input struct {
		Text  string `json:"text"`
		Voice string `json:"voice"`
		Style string `json:"style"`
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		invalidTTS(w)
		return
	}
	audio, hit, err := a.service.Synthesize(r.Context(), input.Text, input.Voice, input.Style)
	if err != nil {
		switch {
		case errors.Is(err, tts.ErrInvalidRequest):
			invalidTTS(w)
		case errors.Is(err, tts.ErrDisabled):
			gateway.Error(w, 503, "tts_disabled", "云端朗读未启用")
		case errors.Is(err, tts.ErrQuotaExceeded):
			gateway.Error(w, 429, "tts_quota_exceeded", "云端朗读额度已满或已到期")
		case errors.Is(err, tts.ErrBusy), errors.Is(err, tts.ErrUpstreamRateLimited):
			w.Header().Set("Retry-After", "1")
			gateway.Error(w, 429, "tts_busy", "云端朗读繁忙，请稍后重试")
		case errors.Is(err, tts.ErrUpstreamTimeout), errors.Is(err, context.DeadlineExceeded):
			gateway.Error(w, 504, "tts_upstream_timeout", "云端朗读响应超时")
		case errors.Is(err, tts.ErrUpstream):
			gateway.Error(w, 502, "tts_upstream", "云端语音服务暂时不可用")
		default:
			gateway.Error(w, 503, "tts_unavailable", "暂时无法使用云端朗读")
		}
		return
	}
	cache := "miss"
	if hit {
		cache = "hit"
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-TTS-Cache", cache)
	_, _ = w.Write(audio)
}

func invalidTTS(w http.ResponseWriter) {
	gateway.Error(w, 400, "invalid_tts_request", "朗读正文、音色或风格无效")
}
