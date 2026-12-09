//go:build windows

package tools

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed embedded/yt-dlp.exe embedded/ffmpeg.exe embedded/ffprobe.exe
var embeddedTools embed.FS

var embeddedFiles = []string{
	"yt-dlp.exe",
	"ffmpeg.exe",
	"ffprobe.exe",
}

var (
	extractOnce sync.Once
	extracted   map[string]string
)

func resolveEmbeddedExecutable(defaultName string) string {
	exeName := strings.ToLower(strings.TrimSpace(defaultName))
	if !strings.HasSuffix(exeName, ".exe") {
		exeName += ".exe"
	}

	extractOnce.Do(func() {
		extracted = extractAllEmbeddedTools()
	})

	return extracted[exeName]
}

func extractAllEmbeddedTools() map[string]string {
	result := make(map[string]string, len(embeddedFiles))
	dir, err := embeddedToolsDir()
	if err != nil {
		return result
	}

	for _, name := range embeddedFiles {
		embedPath := "embedded/" + name
		targetPath := filepath.Join(dir, name)
		if err := ensureExtractedFile(embedPath, targetPath); err == nil {
			result[strings.ToLower(name)] = targetPath
		}
	}
	return result
}

func embeddedToolsDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil || strings.TrimSpace(base) == "" {
		base = os.TempDir()
	}
	dir := filepath.Join(base, "VideoDownloader", "tools")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func ensureExtractedFile(embedPath, targetPath string) error {
	f, err := embeddedTools.Open(embedPath)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	expectedSize := info.Size()

	sum, err := sha256Stream(f)
	if err != nil {
		return err
	}

	stampPath := targetPath + ".sha256"
	if diskInfo, err := os.Stat(targetPath); err == nil && !diskInfo.IsDir() && diskInfo.Size() == expectedSize {
		if stampBytes, err := os.ReadFile(stampPath); err == nil && strings.TrimSpace(string(stampBytes)) == sum {
			return nil
		}
	}

	src, err := embeddedTools.Open(embedPath)
	if err != nil {
		return err
	}
	defer src.Close()

	tmpPath := targetPath + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, src)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	_ = os.WriteFile(stampPath, []byte(sum), 0o644)
	return nil
}

func sha256Stream(r fs.File) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
