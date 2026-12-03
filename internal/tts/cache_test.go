package tts

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiskCacheEvictionAndStartupCleanup(t *testing.T) {
	for _, limits := range []struct {
		name  string
		bytes int64
		files int
	}{
		{"size", 6, 10}, {"files", 30, 2},
	} {
		t.Run(limits.name, func(t *testing.T) {
			path := t.TempDir()
			temp := filepath.Join(path, "leftover.tmp")
			if err := os.WriteFile(temp, []byte("old"), 0600); err != nil {
				t.Fatal(err)
			}
			cache, err := openCache(path, limits.bytes, limits.files)
			if err != nil {
				t.Fatal(err)
			}
			defer cache.root.Close()
			if _, err := os.Stat(temp); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("startup did not remove staging file: %v", err)
			}
			a, b, c := cacheKey(defaultVoice, "甲"), cacheKey(defaultVoice, "乙"), cacheKey(defaultVoice, "丙")
			cache.write(a, []byte("111"))
			cache.write(b, []byte("222"))
			old := time.Now().Add(-time.Hour)
			for name, mtime := range map[string]time.Time{a: old, b: old.Add(time.Minute)} {
				if err := cache.root.Chtimes(name, mtime, mtime); err != nil {
					t.Fatal(err)
				}
			}
			if got := string(cache.read(a)); got != "111" {
				t.Fatalf("cache read failed: %q", got)
			}
			cache.write(c, []byte("333"))
			if cache.read(b) != nil || string(cache.read(a)) != "111" || string(cache.read(c)) != "333" {
				t.Fatal("cache did not evict the least recently used entry")
			}
			cache.write(c, []byte("new"))
			if got := string(cache.read(c)); got != "333" {
				t.Fatalf("valid target was replaced: %q", got)
			}
		})
	}
}

func TestDiskCacheRejectsOversizedEntry(t *testing.T) {
	cache, err := openCache(t.TempDir(), 10*maxAudioBytes, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.root.Close()
	name := cacheKey(defaultVoice, "过大")
	cache.write(name, make([]byte, maxAudioBytes+1))
	if _, err := cache.root.Lstat(name); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("oversized payload was published: %v", err)
	}
}
