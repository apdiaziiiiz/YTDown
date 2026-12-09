package downloader

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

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

func TestBuildYtDlpArgsAudioMode(t *testing.T) {
	item := &models.QueueItem{
		URL:     "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Mode:    "audio",
		Quality: "Audio",
		Format:  "MP3",
		SaveDir: t.TempDir(),
	}
	args := buildYtDlpArgs(item, models.ToolInfo{})
	if !slices.Contains(args, "-x") || !slices.Contains(args, "--audio-format") || !slices.Contains(args, "mp3") {
		t.Fatalf("expected audio extraction args, got %v", args)
	}
}

func TestAnalyzeURLValidationErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := AnalyzeURL(ctx, "", ""); err == nil {
		t.Fatal("expected error for empty URL")
	}
	if _, err := AnalyzeURL(ctx, "", "not-a-url"); err == nil {
		t.Fatal("expected error for invalid URL scheme")
	}
}

func TestQueuePauseResumeRetryFailureAndShutdown(t *testing.T) {
	tmpDir := t.TempDir()
	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}

	mgr := &Manager{
		ctx:         context.Background(),
		cfgMgr:      cfgMgr,
		cancels:     make(map[string]context.CancelFunc),
		lastEmit:    make(map[string]time.Time),
		historyPath: filepath.Join(tmpDir, "history.json"),
	}

	cancelled := false
	mgr.cancels["q-1"] = func() { cancelled = true }
	mgr.queue = []*models.QueueItem{
		{
			ID:     "q-1",
			Title:  "Active Job",
			URL:    "https://example.com/1",
			Status: "downloading",
		},
		{
			ID:     "q-2",
			Title:  "Failed Job",
			URL:    "https://example.com/2",
			Status: "failed",
			Error:  "network timeout",
		},
		{
			ID:     "q-3",
			Title:  "Done Job",
			URL:    "https://example.com/3",
			Status: "completed",
		},
	}

	mgr.Pause("q-1")
	if !cancelled {
		t.Fatal("expected Pause to cancel active context")
	}
	if mgr.queue[0].Status != "paused" {
		t.Fatalf("expected status=paused, got %s", mgr.queue[0].Status)
	}

	mgr.ClearCompleted()
	if len(mgr.queue) != 2 {
		t.Fatalf("expected 2 items after ClearCompleted, got %d", len(mgr.queue))
	}

	mgr.failItem("q-1", "test failure")
	if len(mgr.GetHistory()) != 1 || mgr.GetHistory()[0].Status != "failed" {
		t.Fatalf("expected failed history entry, got %+v", mgr.GetHistory())
	}

	// Shutdown should safely cancel any remaining active contexts.
	shutdownCancelled := false
	mgr.cancels["q-shut"] = func() { shutdownCancelled = true }
	mgr.Shutdown()
	if !shutdownCancelled || len(mgr.cancels) != 0 {
		t.Fatal("expected Shutdown to cancel and clear all active contexts")
	}
}

func TestHistoryPersistenceAndQueueOperations(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	tmpDir := t.TempDir()
	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}
	cfg := cfgMgr.Get()
	cfg.HistoryRetention = 7
	if _, err := cfgMgr.Save(cfg); err != nil {
		t.Fatalf("cfgMgr.Save failed: %v", err)
	}

	mgr := &Manager{
		cfgMgr:      cfgMgr,
		cancels:     make(map[string]context.CancelFunc),
		lastEmit:    make(map[string]time.Time),
		historyPath: filepath.Join(tmpDir, "history.json"),
	}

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

func TestCleanupTempFilesAndStopActiveAndSaveFailed(t *testing.T) {
	tmpDir := t.TempDir()
	destPath := filepath.Join(tmpDir, "MyVideo.mp4")
	partFile := destPath + ".part"
	ytdlFile := destPath + ".ytdl"
	fragFile := filepath.Join(tmpDir, "MyVideo.f137.mp4.part")
	keepFile := filepath.Join(tmpDir, "OtherCompleted.mp4")

	for _, f := range []string{partFile, ytdlFile, fragFile, keepFile} {
		if err := os.WriteFile(f, []byte("data"), 0o644); err != nil {
			t.Fatalf("failed to create test file %s: %v", f, err)
		}
	}

	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}

	mgr := &Manager{
		ctx:         context.Background(),
		cfgMgr:      cfgMgr,
		cancels:     make(map[string]context.CancelFunc),
		doneChans:   make(map[string]chan struct{}),
		destPaths:   map[string]string{"q-active": destPath},
		lastEmit:    make(map[string]time.Time),
		historyPath: filepath.Join(tmpDir, "history.json"),
	}

	cancelled := false
	mgr.cancels["q-active"] = func() { cancelled = true }
	mgr.queue = []*models.QueueItem{
		{
			ID:      "q-active",
			Title:   "MyVideo",
			URL:     "https://youtube.com/watch?v=1",
			Mode:    "video",
			Quality: "1080p",
			Format:  "MP4",
			SaveDir: tmpDir,
			Status:  "downloading",
		},
	}

	mgr.StopActiveAndSaveFailed("Download stopped because the application was closed.")
	if !cancelled {
		t.Fatal("expected active download to be cancelled")
	}
	for _, removed := range []string{partFile, ytdlFile, fragFile} {
		if _, err := os.Stat(removed); !os.IsNotExist(err) {
			t.Fatalf("expected temp file %s to be deleted", removed)
		}
	}
	if _, err := os.Stat(keepFile); err != nil {
		t.Fatalf("expected unrelated file %s to be preserved", keepFile)
	}

	hist := mgr.GetHistory()
	if len(hist) != 1 || hist[0].Status != "failed" || hist[0].Mode != "video" || hist[0].Quality != "1080p" {
		t.Fatalf("unexpected failed history record: %+v", hist)
	}
}

func TestHumanizeErrorMessages(t *testing.T) {
	if got := HumanizeError("Unable to download webpage: <urlopen error [Errno 11001] getaddrinfo failed>"); !strings.Contains(got, "internet connection") {
		t.Fatalf("unexpected network error message: %q", got)
	}
	if got := HumanizeError("ERROR: Video unavailable"); !strings.Contains(got, "unavailable") {
		t.Fatalf("unexpected unavailable error message: %q", got)
	}
	if got := HumanizeError("HTTP Error 403: Forbidden"); !strings.Contains(got, "403/429") {
		t.Fatalf("unexpected 403 error message: %q", got)
	}
}

func TestUpdateProgressDoesNotOverwritePausedStatus(t *testing.T) {
	mgr := &Manager{
		lastEmit: make(map[string]time.Time),
		queue: []*models.QueueItem{
			{
				ID:       "q-paused",
				Status:   "paused",
				Progress: 42,
			},
		},
	}

	mgr.updateProgress("q-paused", 45, "5.0 MB/s", "00:20")
	if mgr.queue[0].Status != "paused" || mgr.queue[0].Progress != 42 {
		t.Fatalf("expected paused item to remain untouched, got %+v", mgr.queue[0])
	}
}

func TestHistoryRetentionCleanup(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	tmpDir := t.TempDir()
	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}

	updatedCfg := cfgMgr.Get()
	updatedCfg.HistoryRetention = 2
	if _, err := cfgMgr.Save(updatedCfg); err != nil {
		t.Fatalf("Save config failed: %v", err)
	}

	recentTS := time.Now().Add(-12 * time.Hour).Format("2006-01-02 15:04")
	expiredTS := time.Now().Add(-72 * time.Hour).Format("2006-01-02 15:04")

	mgr := &Manager{
		ctx:                context.Background(),
		cfgMgr:             cfgMgr,
		historyPath:        filepath.Join(tmpDir, "history.json"),
		playlistHistoryPath: filepath.Join(tmpDir, "pl_history.json"),
		history: []models.HistoryItem{
			{ID: "h-recent", Title: "Recent", CreatedAt: recentTS},
			{ID: "h-old", Title: "Old", CreatedAt: expiredTS},
		},
		playlistHistory: []models.PlaylistHistoryItem{
			{ID: "ph-recent", Title: "Recent PL", CreatedAt: recentTS},
			{ID: "ph-old", Title: "Old PL", CreatedAt: expiredTS},
		},
	}

	mgr.PruneExpiredHistory()

	if len(mgr.history) != 1 || mgr.history[0].ID != "h-recent" {
		t.Fatalf("expected only h-recent to remain, got %+v", mgr.history)
	}
	if len(mgr.playlistHistory) != 1 || mgr.playlistHistory[0].ID != "ph-recent" {
		t.Fatalf("expected only ph-recent to remain, got %+v", mgr.playlistHistory)
	}
}
