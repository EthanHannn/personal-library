package tts

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func configFile(t *testing.T, content string) string {
	t.Helper()
	for _, suffix := range []string{"API_KEY", "BASE_URL", "PROXY_URL", "DEFAULT_VOICE", "DAILY_CHAR_LIMIT",
		"MONTHLY_CHAR_LIMIT", "TOTAL_BUDGET_USD", "EXPIRES_AT", "CACHE_MAX_MB", "ENABLE_GEMINI"} {
		env := "GOOGLE_TTS_" + suffix
		t.Setenv(env, "")
		if err := os.Unsetenv(env); err != nil {
			t.Fatal(err)
		}
	}
	name := filepath.Join(t.TempDir(), "speech.json")
	if err := os.WriteFile(name, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOOGLE_TTS_CONFIG_FILE", name)
	return name
}

func TestConfigDefaultsAndOverrides(t *testing.T) {
	configFile(t, "{}")
	cfg, err := LoadConfig()
	if err != nil || cfg != (Config{
		BaseURL: defaultBaseURL, DefaultVoice: defaultVoice, DailyCharLimit: 200000, MonthlyCharLimit: 3000000,
		TotalBudgetMicroUSD: 250000000, CacheMaxMB: 128,
	}) {
		t.Fatalf("unexpected disabled defaults: %+v, %v", cfg, err)
	}

	configFile(t, `{"apiKey":"placeholder","baseUrl":"https://speech.test/","proxyUrl":"http://proxy.test:3128",
		"defaultVoice":"cmn-CN-Wavenet-A","dailyCharLimit":0,"monthlyCharLimit":99,
		"totalBudgetUsd":2.000001,"expiresAt":"2026-12-03","cacheMaxMb":8}`)
	t.Setenv("GOOGLE_TTS_MONTHLY_CHAR_LIMIT", "100")
	t.Setenv("GOOGLE_TTS_API_KEY", testKey)
	cfg, err = LoadConfig()
	if err != nil || cfg != (Config{
		Enabled: true, APIKey: testKey, BaseURL: "https://speech.test/", ProxyURL: "http://proxy.test:3128",
		DefaultVoice: "cmn-CN-Wavenet-A", DailyCharLimit: 0, MonthlyCharLimit: 100, TotalBudgetMicroUSD: 2000001,
		ExpiresAt: time.Date(2026, 12, 4, 0, 0, 0, 0, beijing), CacheMaxMB: 8,
	}) {
		t.Fatalf("unexpected merged config: %+v, %v", cfg, err)
	}
	t.Setenv("GOOGLE_TTS_API_KEY", "")
	if cfg, err = LoadConfig(); err != nil || cfg.Enabled {
		t.Fatalf("empty environment key did not disable speech: %v", err)
	}
}

func TestGeminiDefaultVoiceFromFileAndEnvironment(t *testing.T) {
	configFile(t, `{"defaultVoice":"gemini-flash:Aoede","enableGemini":true}`)
	if cfg, err := LoadConfig(); err != nil || !cfg.EnableGemini || cfg.DefaultVoice != "gemini-flash:Aoede" {
		t.Fatalf("配置文件音色或开关错误：%q, %v, %v", cfg.DefaultVoice, cfg.EnableGemini, err)
	}
	t.Setenv("GOOGLE_TTS_DEFAULT_VOICE", "gemini-pro:Charon")
	t.Setenv("GOOGLE_TTS_ENABLE_GEMINI", "0")
	if cfg, err := LoadConfig(); err != nil || cfg.EnableGemini || cfg.DefaultVoice != "gemini-pro:Charon" {
		t.Fatalf("环境变量未覆盖配置：%q, %v, %v", cfg.DefaultVoice, cfg.EnableGemini, err)
	}

	configFile(t, `{"enableGemini":false}`)
	t.Setenv("GOOGLE_TTS_ENABLE_GEMINI", " TRUE ")
	if cfg, err := LoadConfig(); err != nil || !cfg.EnableGemini {
		t.Fatalf("环境变量未开启 Gemini：%v, %v", cfg.EnableGemini, err)
	}
}

func TestConfigRejectsInvalidValuesAndFiles(t *testing.T) {
	for _, invalid := range []struct{ name, value string }{
		{"BASE_URL", "http://speech.test"}, {"BASE_URL", "https://sensitive@speech.test"},
		{"PROXY_URL", "file:///secret"}, {"DEFAULT_VOICE", "unknown"}, {"DAILY_CHAR_LIMIT", "-1"},
		{"MONTHLY_CHAR_LIMIT", "-1"}, {"TOTAL_BUDGET_USD", "-1"}, {"TOTAL_BUDGET_USD", "1.0000001"},
		{"CACHE_MAX_MB", "9223372036854775807"}, {"EXPIRES_AT", "2026-02-30"},
		{"ENABLE_GEMINI", "yes"}, {"ENABLE_GEMINI", ""},
	} {
		t.Run(invalid.name+"="+invalid.value, func(t *testing.T) {
			configFile(t, "{}")
			t.Setenv("GOOGLE_TTS_"+invalid.name, invalid.value)
			if _, err := LoadConfig(); err == nil || !strings.Contains(err.Error(), "GOOGLE_TTS_"+invalid.name) {
				t.Fatalf("invalid setting did not fail: %v", err)
			}
		})
	}
	for _, content := range []string{"null", `{"apiKey":"placeholder"}{}`, `{"enableGemini":"true"}`, strings.Repeat(" ", maxConfigBytes+1)} {
		configFile(t, content)
		if _, err := LoadConfig(); err == nil {
			t.Fatal("invalid config file was accepted")
		}
	}
}

func TestConfigRejectsSymlink(t *testing.T) {
	files := fstest.MapFS{
		"speech.json": {Data: []byte("{}")},
		"link.json":   {Data: []byte("speech.json"), Mode: fs.ModeSymlink},
	}
	if _, err := readConfig(files, "link.json"); err == nil || err.Error() != "invalid config file" {
		t.Fatalf("config symlink was not rejected by Lstat: %v", err)
	}
}
