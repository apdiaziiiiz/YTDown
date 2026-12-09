//go:build windows && portable

package tools

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

//go:embed bundled/tools_windows_amd64.zip
var bundledToolsZip []byte

var (
	bundledMu      sync.Mutex
	bundledDirOnce string
)

func bundledToolsDir() (string, error) {
	bundledMu.Lock()
	defer bundledMu.Unlock()

	if bundledDirOnce != "" {
		if _, err := os.Stat(filepath.Join(bundledDirOnce, ".ready")); err == nil {
			return bundledDirOnce, nil
		}
	}

	sum := sha256.Sum256(bundledToolsZip)
	hashTag := hex.EncodeToString(sum[:6])

	cacheBase, err := os.UserCacheDir()
	if err != nil || cacheBase == "" {
		cacheBase = os.TempDir()
	}

	targetDir := filepath.Join(cacheBase, "VideoDownloader", "tools", hashTag)
	readyFile := filepath.Join(targetDir, ".ready")

	if _, err := os.Stat(readyFile); err == nil && allBundledFilesPresent(targetDir) {
		bundledDirOnce = targetDir
		return targetDir, nil
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", err
	}

	zr, err := zip.NewReader(bytes.NewReader(bundledToolsZip), int64(len(bundledToolsZip)))
	if err != nil {
		return "", err
	}

	for _, f := range zr.File {
		name := filepath.Base(f.Name)
		if name == "" || name == "." || f.FileInfo().IsDir() {
			continue
		}
		destPath := filepath.Join(targetDir, name)
		if err := extractZipEntry(f, destPath); err != nil {
			return "", err
		}
	}

	if err := os.WriteFile(readyFile, []byte(hashTag), 0o644); err != nil {
		return "", err
	}

	bundledDirOnce = targetDir
	return targetDir, nil
}

func allBundledFilesPresent(dir string) bool {
	for _, name := range []string{"yt-dlp.exe", "ffmpeg.exe", "ffprobe.exe"} {
		info, err := os.Stat(filepath.Join(dir, name))
		if err != nil || info.IsDir() || info.Size() == 0 {
			return false
		}
	}
	return true
}

func extractZipEntry(f *zip.File, destPath string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	tmpPath := destPath + ".tmp"
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, destPath)
}

func findBundledExecutable(defaultName string) string {
	exeName := strings.TrimSpace(defaultName)
	if exeName == "" {
		return ""
	}
	if !strings.HasSuffix(strings.ToLower(exeName), ".exe") {
		exeName += ".exe"
	}

	dir, err := bundledToolsDir()
	if err != nil {
		return ""
	}
	candidate := filepath.Join(dir, exeName)
	if info, err := os.Stat(candidate); err == nil && !info.IsDir() && info.Size() > 0 {
		return candidate
	}
	return ""
}
