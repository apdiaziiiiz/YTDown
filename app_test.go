package main

import (
	"context"
	"path/filepath"
	"testing"
)

func TestExtractSupportedVideoURL(t *testing.T) {
	valid := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"  https://youtu.be/dQw4w9WgXcQ  ",
		"https://vimeo.com/123456",
		"https://www.tiktok.com/@user/video/12345",
	}
	for _, u := range valid {
		if got := extractSupportedVideoURL(u); got == "" {
			t.Errorf("expected supported URL for %q, got empty", u)
		}
	}

	invalid := []string{
		"",
		"not a url",
		"https://example.com/page",
		"https://www.youtube.com/watch?v=1 extra text",
		"ftp://youtube.com/watch?v=1",
	}
	for _, u := range invalid {
		if got := extractSupportedVideoURL(u); got != "" {
			t.Errorf("expected empty for %q, got %q", u, got)
		}
	}
}

func TestAppStartupAndShutdownLifecycle(t *testing.T) {
	app := NewApp()
	app.emitFn = func(string, ...interface{}) {}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	app.startup(ctx)
	cfg := app.GetConfig()
	if cfg.DownloadDir == "" {
		t.Fatal("expected non-empty default DownloadDir on startup")
	}

	status := app.GetToolStatus()
	if status.YtDlp.Name != "yt-dlp" || status.Ffmpeg.Name != "FFmpeg" {
		t.Fatalf("unexpected tool status names: %+v", status)
	}

	app.shutdown(ctx)
}

func TestOpenMissingFileAndFolderReturnError(t *testing.T) {
	app := NewApp()
	missingDir := filepath.Join(t.TempDir(), "does-not-exist")
	if err := app.OpenFolder(missingDir); err == nil {
		t.Fatalf("expected OpenFolder to return error for missing directory %s", missingDir)
	}
	if err := app.OpenFile(filepath.Join(missingDir, "video.mp4"), missingDir, "Missing Video"); err == nil {
		t.Fatalf("expected OpenFile to return error for missing file")
	}
}
