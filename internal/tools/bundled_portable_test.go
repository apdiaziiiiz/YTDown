//go:build windows && portable

package tools

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestBundledToolsExtractAndExecute(t *testing.T) {
	// Clear PATH to prove we do not depend on development-machine PATH variables.
	t.Setenv("PATH", "")

	ytDlpPath, err := ResolveYtDlpPath("")
	if err != nil {
		t.Fatalf("ResolveYtDlpPath failed: %v", err)
	}
	ffmpegPath, err := ResolveFfmpegPath("")
	if err != nil {
		t.Fatalf("ResolveFfmpegPath failed: %v", err)
	}
	ffprobePath, err := resolveExecutable("ffprobe", "")
	if err != nil {
		t.Fatalf("resolveExecutable(ffprobe) failed: %v", err)
	}

	if filepath.Dir(ffmpegPath) != filepath.Dir(ffprobePath) {
		t.Fatalf("expected ffmpeg and ffprobe in same dir, got %s vs %s", ffmpegPath, ffprobePath)
	}

	for _, p := range []string{ytDlpPath, ffmpegPath, ffprobePath} {
		st, statErr := os.Stat(p)
		if statErr != nil || st.Size() == 0 {
			t.Fatalf("expected valid extracted binary at %s: %v", p, statErr)
		}
	}

	ctx := context.Background()
	status := DetectAll(ctx, "", "")
	if !status.YtDlp.Available || status.YtDlp.Version == "" {
		t.Fatalf("expected bundled yt-dlp to execute, got %+v", status.YtDlp)
	}
	if !status.Ffmpeg.Available || status.Ffmpeg.Version == "" {
		t.Fatalf("expected bundled ffmpeg to execute, got %+v", status.Ffmpeg)
	}

	out, err := runVersionCommand(ctx, ffprobePath, "-version")
	if err != nil || out == "" {
		t.Fatalf("expected bundled ffprobe to execute, err=%v", err)
	}
}
