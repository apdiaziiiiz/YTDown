//go:build windows

package tools

import (
	"compress/gzip"
	"embed"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

//go:embed embedded/yt-dlp.exe.gz embedded/ffmpeg.exe.gz embedded/ffprobe.exe.gz embedded/hashes.txt
var embeddedTools embed.FS

type embeddedToolMeta struct {
	name   string
	size   int64
	sha256 string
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
	metas := parseEmbeddedManifest()
	result := make(map[string]string, len(metas))
	if len(metas) == 0 {
		return result
	}

	dir, err := embeddedToolsDir()
	if err != nil {
		return result
	}

	for _, meta := range metas {
		targetPath := filepath.Join(dir, meta.name)
		if err := ensureExtractedFile(meta, targetPath); err == nil {
			result[strings.ToLower(meta.name)] = targetPath
		}
	}
	return result
}

func parseEmbeddedManifest() []embeddedToolMeta {
	raw, err := embeddedTools.ReadFile("embedded/hashes.txt")
	if err != nil {
		return nil
	}
	var metas []embeddedToolMeta
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) != 3 {
			continue
		}
		size, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || size <= 0 {
			continue
		}
		metas = append(metas, embeddedToolMeta{
			name:   fields[0],
			size:   size,
			sha256: strings.ToLower(fields[2]),
		})
	}
	return metas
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

func ensureExtractedFile(meta embeddedToolMeta, targetPath string) error {
	stampPath := targetPath + ".sha256"
	if diskInfo, err := os.Stat(targetPath); err == nil && !diskInfo.IsDir() && diskInfo.Size() == meta.size {
		if stampBytes, err := os.ReadFile(stampPath); err == nil && strings.TrimSpace(string(stampBytes)) == meta.sha256 {
			return nil
		}
	}

	gzFile, err := embeddedTools.Open("embedded/" + meta.name + ".gz")
	if err != nil {
		return err
	}
	defer gzFile.Close()

	gzReader, err := gzip.NewReader(gzFile)
	if err != nil {
		return err
	}
	defer gzReader.Close()

	tmpPath := targetPath + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(out, gzReader)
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

	_ = os.WriteFile(stampPath, []byte(meta.sha256), 0o644)
	return nil
}
