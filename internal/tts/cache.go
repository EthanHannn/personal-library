package tts

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	maxAudioBytes = 2 << 20
	maxCacheFiles = 2000
)

type diskCache struct {
	root     *os.Root
	maxBytes int64
	maxFiles int
	// 读写与淘汰互斥，防止删除仍在使用的条目。
	mu sync.Mutex
}

func openCache(path string, maxBytes int64, maxFiles int) (*diskCache, error) {
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	c := &diskCache{root: root, maxBytes: maxBytes, maxFiles: maxFiles}
	entries, err := c.entries()
	if err != nil {
		root.Close()
		return nil, err
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".tmp") {
			_ = root.Remove(entry.Name())
		}
	}
	c.makeRoom(entries, 0, 0)
	return c, nil
}

func cacheKey(voiceID, text string) string {
	sum := sha256.Sum256([]byte("v1\x00mp3\x00" + voiceID + "\x00" + text))
	return hex.EncodeToString(sum[:]) + ".mp3"
}

func styledCacheKey(voice Voice, style Style, text string) string {
	if voice.modelName == "" {
		return cacheKey(voice.ID, text)
	}
	fingerprint := sha256.Sum256([]byte(style.prompt))
	sum := sha256.Sum256([]byte(strings.Join([]string{
		"v2", "mp3", voice.ID, voice.modelName, style.ID, hex.EncodeToString(fingerprint[:4]), text,
	}, "\x00")))
	return hex.EncodeToString(sum[:]) + ".mp3"
}

func (c *diskCache) entries() ([]os.DirEntry, error) {
	dir, err := c.root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return dir.ReadDir(-1)
}

func (c *diskCache) read(name string) []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.readLocked(name)
}

func (c *diskCache) readLocked(name string) []byte {
	info, err := c.root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > maxAudioBytes {
		return nil
	}
	f, err := c.root.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil
	}
	audio, err := io.ReadAll(io.LimitReader(f, maxAudioBytes+1))
	if err != nil || len(audio) == 0 || len(audio) > maxAudioBytes {
		return nil
	}
	if now := time.Now(); now.Sub(opened.ModTime()) > 10*time.Minute {
		_ = c.root.Chtimes(name, now, now)
	}
	return audio
}

func (c *diskCache) write(name string, audio []byte) {
	if len(audio) == 0 || len(audio) > maxAudioBytes || int64(len(audio)) > c.maxBytes {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.readLocked(name) != nil {
		return
	}
	entries, err := c.entries()
	if err != nil || !c.makeRoom(entries, int64(len(audio)), 1) {
		return
	}
	temp := rand.Text() + ".tmp"
	f, err := c.root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer c.root.Remove(temp)
	_, writeErr := f.Write(audio)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return
	}
	if c.readLocked(name) != nil {
		return
	}
	if err := c.root.Rename(temp, name); err != nil {
		// Windows 上发布遇到已存在的文件时，保留可用目标。
		_ = c.readLocked(name)
	}
}

func (c *diskCache) makeRoom(entries []os.DirEntry, extraBytes int64, extraFiles int) bool {
	var files []os.FileInfo
	var size int64
	for _, entry := range entries {
		name := entry.Name()
		if len(name) != 68 || !strings.HasSuffix(name, ".mp3") {
			continue
		}
		if _, err := hex.DecodeString(name[:64]); err != nil {
			continue
		}
		info, err := c.root.Lstat(name)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return false
		}
		if !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > maxAudioBytes {
			if c.root.Remove(name) == nil {
				continue
			}
		}
		files = append(files, info)
		size += info.Size()
	}
	sort.Slice(files, func(i, j int) bool { return files[i].ModTime().Before(files[j].ModTime()) })
	count := len(files)
	for _, info := range files {
		if size <= c.maxBytes-extraBytes && count <= c.maxFiles-extraFiles {
			break
		}
		if c.root.Remove(info.Name()) == nil {
			size -= info.Size()
			count--
		}
	}
	return size <= c.maxBytes-extraBytes && count <= c.maxFiles-extraFiles
}
