package tts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL    = "https://texttospeech.googleapis.com"
	defaultConfigPath = "/run/secrets/library/google-tts.json"
	maxConfigBytes    = 16 << 10
)

var beijing = time.FixedZone("UTC+8", 8*60*60)

type Config struct {
	Enabled                                               bool
	EnableGemini                                          bool
	APIKey, BaseURL, ProxyURL, DefaultVoice               string
	DailyCharLimit, MonthlyCharLimit, TotalBudgetMicroUSD int64
	ExpiresAt                                             time.Time
	CacheMaxMB                                            int64
}

func LoadConfig() (Config, error) {
	file := struct {
		APIKey           string      `json:"apiKey"`
		BaseURL          string      `json:"baseUrl"`
		ProxyURL         string      `json:"proxyUrl"`
		DefaultVoice     string      `json:"defaultVoice"`
		EnableGemini     bool        `json:"enableGemini"`
		DailyCharLimit   json.Number `json:"dailyCharLimit"`
		MonthlyCharLimit json.Number `json:"monthlyCharLimit"`
		TotalBudgetUSD   json.Number `json:"totalBudgetUsd"`
		ExpiresAt        string      `json:"expiresAt"`
		CacheMaxMB       json.Number `json:"cacheMaxMb"`
	}{DailyCharLimit: "200000", MonthlyCharLimit: "3000000", TotalBudgetUSD: "250", CacheMaxMB: "128"}
	path := os.Getenv("GOOGLE_TTS_CONFIG_FILE")
	auto := path == ""
	if auto {
		path = defaultConfigPath
	}
	data, err := readConfig(os.DirFS(filepath.Dir(path)), filepath.Base(path))
	if err == nil {
		if json.Unmarshal(data, &file) != nil || strings.TrimSpace(string(data)) == "null" {
			return Config{}, errors.New("invalid Google TTS config JSON")
		}
	} else if !auto || !errors.Is(err, os.ErrNotExist) {
		return Config{}, errors.New("cannot read Google TTS config file")
	}
	env := func(name, fallback string) string {
		if value, ok := os.LookupEnv("GOOGLE_TTS_" + name); ok {
			return strings.TrimSpace(value)
		}
		return strings.TrimSpace(fallback)
	}
	cfg := Config{
		APIKey: env("API_KEY", file.APIKey), BaseURL: env("BASE_URL", file.BaseURL),
		ProxyURL: env("PROXY_URL", file.ProxyURL), DefaultVoice: env("DEFAULT_VOICE", file.DefaultVoice),
		EnableGemini: file.EnableGemini,
	}
	if value, ok := os.LookupEnv("GOOGLE_TTS_ENABLE_GEMINI"); ok {
		cfg.EnableGemini, err = strconv.ParseBool(strings.TrimSpace(value))
		if err != nil {
			return Config{}, errors.New("invalid GOOGLE_TTS_ENABLE_GEMINI")
		}
	}
	cfg.Enabled = cfg.APIKey != ""
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(cfg.BaseURL, "#") {
		return Config{}, errors.New("invalid GOOGLE_TTS_BASE_URL")
	}
	if _, err := proxyURL(cfg.ProxyURL); err != nil {
		return Config{}, err
	}
	if cfg.DefaultVoice == "" {
		cfg.DefaultVoice = defaultVoice
	}
	if _, ok := findVoice(cfg.DefaultVoice); !ok {
		return Config{}, errors.New("invalid GOOGLE_TTS_DEFAULT_VOICE")
	}
	for _, item := range []struct {
		name  string
		value json.Number
		dest  *int64
	}{
		{"DAILY_CHAR_LIMIT", file.DailyCharLimit, &cfg.DailyCharLimit},
		{"MONTHLY_CHAR_LIMIT", file.MonthlyCharLimit, &cfg.MonthlyCharLimit},
		{"CACHE_MAX_MB", file.CacheMaxMB, &cfg.CacheMaxMB},
	} {
		n, err := strconv.ParseInt(env(item.name, string(item.value)), 10, 64)
		if err != nil || n < 0 {
			return Config{}, fmt.Errorf("invalid GOOGLE_TTS_%s", item.name)
		}
		*item.dest = n
	}
	if cfg.CacheMaxMB > math.MaxInt64/(1<<20) {
		return Config{}, errors.New("invalid GOOGLE_TTS_CACHE_MAX_MB")
	}
	cfg.TotalBudgetMicroUSD, err = parseBudget(env("TOTAL_BUDGET_USD", string(file.TotalBudgetUSD)))
	if err != nil {
		return Config{}, err
	}
	if date := env("EXPIRES_AT", file.ExpiresAt); date != "" {
		day, err := time.ParseInLocation(time.DateOnly, date, beijing)
		if err != nil || day.Format(time.DateOnly) != date {
			return Config{}, errors.New("invalid GOOGLE_TTS_EXPIRES_AT")
		}
		cfg.ExpiresAt = day.AddDate(0, 0, 1)
	}
	return cfg, nil
}

func readConfig(files fs.FS, name string) ([]byte, error) {
	info, err := fs.Lstat(files, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxConfigBytes {
		return nil, errors.New("invalid config file")
	}
	f, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, errors.New("config file changed")
	}
	data, err := io.ReadAll(io.LimitReader(f, maxConfigBytes+1))
	if len(data) > maxConfigBytes {
		return nil, errors.New("config file too large")
	}
	return data, err
}

func proxyURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "socks5" && u.Scheme != "socks5h") ||
		(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.ForceQuery || strings.Contains(raw, "#") {
		return nil, errors.New("invalid GOOGLE_TTS_PROXY_URL")
	}
	return u, nil
}

func parseBudget(raw string) (int64, error) {
	whole, fraction, _ := strings.Cut(raw, ".")
	if whole != "" && len(fraction) <= 6 &&
		strings.IndexFunc(whole+fraction, func(r rune) bool { return r < '0' || r > '9' }) == -1 {
		if value, err := strconv.ParseInt(whole+fraction+strings.Repeat("0", 6-len(fraction)), 10, 64); err == nil {
			return value, nil
		}
	}
	return 0, errors.New("invalid GOOGLE_TTS_TOTAL_BUDGET_USD")
}
