//go:build windows

package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveAndDetectEmbeddedTools(t *testing.T) {
	ytDlpPath, err := ResolveYtDlpPath("")
	if err != nil {
		t.Fatalf("ResolveYtDlpPath(\"\") failed: %v", err)
	}
	if _, err := os.Stat(ytDlpPath); err != nil {
		t.Fatalf("resolved yt-dlp path does not exist (%s): %v", ytDlpPath, err)
	}

	ffmpegPath, err := ResolveFfmpegPath("")
	if err != nil {
		t.Fatalf("ResolveFfmpegPath(\"\") failed: %v", err)
	}
	if _, err := os.Stat(ffmpegPath); err != nil {
		t.Fatalf("resolved ffmpeg path does not exist (%s): %v", ffmpegPath, err)
	}

	ffprobePath := filepath.Join(filepath.Dir(ffmpegPath), "ffprobe.exe")
	if _, err := os.Stat(ffprobePath); err != nil {
		t.Fatalf("expected ffprobe.exe alongside ffmpeg.exe (%s): %v", ffprobePath, err)
	}

	ctx := context.Background()
	status := DetectAll(ctx, "", "")
	if !status.YtDlp.Available || status.YtDlp.Version == "" {
		t.Fatalf("expected embedded yt-dlp to be available with version, got %+v", status.YtDlp)
	}
	if !status.Ffmpeg.Available || status.Ffmpeg.Version == "" {
		t.Fatalf("expected embedded FFmpeg to be available with version, got %+v", status.Ffmpeg)
	}
}
