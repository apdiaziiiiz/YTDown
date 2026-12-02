package downloader

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/models"
)

func TestBuildYtDlpArgsIncludesContinueAndFfmpeg(t *testing.T) {
	item := &models.QueueItem{
		URL:     "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Mode:    "video",
		Quality: "1080p",
		Format:  "MP4",
		SaveDir: t.TempDir(),
	}
	ffmpeg := models.ToolInfo{
		Name:      "FFmpeg",
		Available: true,
		Path:      `C:\tools\ffmpeg\bin\ffmpeg.exe`,
	}

	args := buildYtDlpArgs(item, ffmpeg)
	if !slices.Contains(args, "--continue") {
		t.Fatalf("expected --continue in yt-dlp args: %v", args)
	}
	if !slices.Contains(args, "--ffmpeg-location") {
		t.Fatalf("expected --ffmpeg-location in yt-dlp args: %v", args)
	}
	if !slices.Contains(args, "--merge-output-format") {
		t.Fatalf("expected --merge-output-format in yt-dlp args: %v", args)
	}
}

func TestHistoryPersistenceAndQueueOperations(t *testing.T) {
	tmpDir := t.TempDir()
	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}

	mgr := &Manager{
		cfgMgr:      cfgMgr,
		cancels:     make(map[string]context.CancelFunc),
		historyPath: filepath.Join(tmpDir, "history.json"),
	}

	// Manually add a completed item and verify history persistence.
	item := &models.QueueItem{
		ID:      "q-test-1",
		Title:   "Test Video",
		URL:     "https://example.com/watch?v=1",
		Format:  "MP4",
		Quality: "720p",
		SaveDir: tmpDir,
		Status:  "downloading",
	}
	mgr.queue = append(mgr.queue, item)
	mgr.completeItem(item.ID, "")

	reloaded := &Manager{
		cfgMgr:      cfgMgr,
		historyPath: mgr.historyPath,
	}
	reloaded.loadHistory()
	if len(reloaded.GetHistory()) != 1 {
		t.Fatalf("expected 1 persisted history item, got %d", len(reloaded.GetHistory()))
	}

	reloaded.ClearHistory()
	if len(reloaded.GetHistory()) != 0 {
		t.Fatalf("expected 0 history items after ClearHistory")
	}
}
