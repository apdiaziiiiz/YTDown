package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"YoutubeDownloader/internal/models"
)

const commandTimeout = 5 * time.Second

// DetectAll checks availability and versions for both yt-dlp and FFmpeg concurrently.
func DetectAll(ctx context.Context, ytDlpCustomPath, ffmpegCustomPath string) models.ToolsStatus {
	var (
		wg     sync.WaitGroup
		status models.ToolsStatus
	)
	wg.Add(2)
	go func() {
		defer wg.Done()
		status.YtDlp = DetectYtDlp(ctx, ytDlpCustomPath)
	}()
	go func() {
		defer wg.Done()
		status.Ffmpeg = DetectFfmpeg(ctx, ffmpegCustomPath)
	}()
	wg.Wait()
	return status
}

// ResolveYtDlpPath resolves the yt-dlp executable path without spawning a version subprocess.
func ResolveYtDlpPath(customPath string) (string, error) {
	return resolveExecutable("yt-dlp", customPath)
}

// ResolveFfmpegPath resolves the FFmpeg executable path without spawning a version subprocess.
func ResolveFfmpegPath(customPath string) (string, error) {
	return resolveExecutable("ffmpeg", customPath)
}

// DetectYtDlp checks whether yt-dlp is available and retrieves its version.
func DetectYtDlp(ctx context.Context, customPath string) models.ToolInfo {
	info := models.ToolInfo{
		Name: "yt-dlp",
	}

	resolved, err := resolveExecutable("yt-dlp", customPath)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.Path = resolved

	out, err := runVersionCommand(ctx, resolved, "--version")
	if err != nil {
		info.Error = fmt.Sprintf("Failed to read yt-dlp version: %v", err)
		return info
	}

	version := parseFirstLine(out)
	if version == "" {
		info.Error = "yt-dlp returned an empty version string"
		return info
	}

	info.Available = true
	info.Version = version
	return info
}

// DetectFfmpeg checks whether FFmpeg is available and retrieves its version.
func DetectFfmpeg(ctx context.Context, customPath string) models.ToolInfo {
	info := models.ToolInfo{
		Name: "FFmpeg",
	}

	resolved, err := resolveExecutable("ffmpeg", customPath)
	if err != nil {
		info.Error = err.Error()
		return info
	}
	info.Path = resolved

	out, err := runVersionCommand(ctx, resolved, "-version")
	if err != nil {
		info.Error = fmt.Sprintf("Failed to read FFmpeg version: %v", err)
		return info
	}

	version := parseFfmpegVersion(out)
	if version == "" {
		info.Error = "FFmpeg returned an unrecognized version output"
		return info
	}

	info.Available = true
	info.Version = version
	return info
}

func resolveExecutable(defaultName, customPath string) (string, error) {
	trimmed := strings.TrimSpace(customPath)
	if trimmed != "" {
		stat, err := os.Stat(trimmed)
		if err != nil {
			return "", fmt.Errorf("configured path not found: %s", trimmed)
		}
		if stat.IsDir() {
			candidate := filepath.Join(trimmed, defaultName)
			if _, err := exec.LookPath(candidate); err != nil {
				return "", fmt.Errorf("directory does not contain %s: %s", defaultName, trimmed)
			}
			trimmed = candidate
		}
		abs, err := filepath.Abs(trimmed)
		if err == nil {
			return abs, nil
		}
		return trimmed, nil
	}

	if embedded := resolveEmbeddedExecutable(defaultName); embedded != "" {
		if abs, err := filepath.Abs(embedded); err == nil {
			return abs, nil
		}
		return embedded, nil
	}

	found, err := exec.LookPath(defaultName)
	if err != nil {
		if fallback := findFallbackExecutable(defaultName); fallback != "" {
			found = fallback
		} else {
			return "", fmt.Errorf("%s not found in system PATH or standard Windows install folders", defaultName)
		}
	}
	abs, err := filepath.Abs(found)
	if err == nil {
		return abs, nil
	}
	return found, nil
}

func runVersionCommand(ctx context.Context, exePath string, args ...string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, exePath, args...)
	configureCmd(cmd)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return string(output), nil
}

func parseFirstLine(output string) string {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func parseFfmpegVersion(output string) string {
	firstLine := parseFirstLine(output)
	if firstLine == "" {
		return ""
	}
	// Typical output: "ffmpeg version 7.1-essentials_build-www.gyan.dev Copyright ..."
	// or "ffmpeg version N-125875-g5d4d3bdc61-20260401 Copyright ..."
	const prefix = "ffmpeg version "
	lower := strings.ToLower(firstLine)
	if idx := strings.Index(lower, prefix); idx != -1 {
		rest := strings.TrimSpace(firstLine[idx+len(prefix):])
		fields := strings.Fields(rest)
		if len(fields) > 0 {
			ver := fields[0]
			// Trim overly long build suffixes like "-essentials_build-www.gyan.dev"
			if cut := strings.Index(ver, "-essentials"); cut > 0 {
				ver = ver[:cut]
			}
			if cut := strings.Index(ver, "-full_build"); cut > 0 {
				ver = ver[:cut]
			}
			return ver
		}
	}
	return firstLine
}

// CheckYtDlpUpdate queries GitHub Releases to see if a newer yt-dlp version is available.
func CheckYtDlpUpdate(ctx context.Context, currentVersion string) models.ToolUpdateInfo {
	result := models.ToolUpdateInfo{
		Name:           "yt-dlp",
		CurrentVersion: strings.TrimSpace(currentVersion),
	}

	reqCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, "https://api.github.com/repos/yt-dlp/yt-dlp/releases/latest", nil)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "VideoDownloader")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		result.Error = fmt.Sprintf("Failed to check updates: %v", err)
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Sprintf("Update check returned HTTP %d", resp.StatusCode)
		return result
	}

	var release struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		result.Error = fmt.Sprintf("Failed to parse update response: %v", err)
		return result
	}

	latest := strings.TrimSpace(release.TagName)
	result.LatestVersion = latest
	result.ReleaseURL = release.HTMLURL
	if latest != "" && result.CurrentVersion != "" && latest != result.CurrentVersion {
		result.UpdateAvailable = latest > result.CurrentVersion
	}
	return result
}
