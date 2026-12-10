package downloader

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"
)

func newTestManager(t *testing.T, retention int) *Manager {
	t.Helper()
	tmpDir := t.TempDir()
	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatalf("config.NewManager failed: %v", err)
	}
	cfg := cfgMgr.Get()
	cfg.HistoryRetention = retention
	cfg.DownloadDir = tmpDir
	if _, err := cfgMgr.Save(cfg); err != nil {
		t.Fatalf("cfgMgr.Save failed: %v", err)
	}

	return &Manager{
		ctx:                 context.Background(),
		cfgMgr:              cfgMgr,
		cancels:             make(map[string]context.CancelFunc),
		doneChans:           make(map[string]chan struct{}),
		destPaths:           make(map[string]string),
		lastEmit:            make(map[string]time.Time),
		plLastEmit:          make(map[string]time.Time),
		historyPath:         filepath.Join(tmpDir, "history.json"),
		playlistQueuePath:   filepath.Join(tmpDir, "playlist_queue.json"),
		playlistHistoryPath: filepath.Join(tmpDir, "playlist_history.json"),
	}
}

func TestManagerStateTransitions_PauseResumeCancelRetry(t *testing.T) {
	mgr := newTestManager(t, -1)

	item := &models.QueueItem{
		ID:      "q-state-1",
		Title:   "State Transition Test",
		URL:     "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Mode:    "video",
		Format:  "MP4",
		Quality: "1080p",
		SaveDir: t.TempDir(),
		Status:  "downloading",
	}
	mgr.mu.Lock()
	mgr.queue = append(mgr.queue, item)
	mgr.mu.Unlock()

	// Pause from downloading -> paused
	mgr.Pause(item.ID)
	if got := mgr.GetQueue()[0].Status; got != "paused" {
		t.Fatalf("expected paused after Pause, got %q", got)
	}

	// Resume from paused -> waiting (or downloading if dispatched)
	mgr.Resume(item.ID)
	status := mgr.GetQueue()[0].Status
	if status != "waiting" && status != "downloading" && status != "failed" {
		t.Fatalf("expected waiting/downloading after Resume, got %q", status)
	}

	// Force failed -> RetryAllFailed -> ClearCompleted
	mgr.failItem(item.ID, "simulated network interruption")
	if got := mgr.GetQueue()[0].Status; got != "failed" {
		t.Fatalf("expected failed after failItem, got %q", got)
	}

	mgr.completeItem(item.ID, "")
	if got := mgr.GetQueue()[0].Status; got != "completed" {
		t.Fatalf("expected completed after completeItem, got %q", got)
	}

	mgr.ClearCompleted()
	if len(mgr.GetQueue()) != 0 {
		t.Fatalf("expected empty queue after ClearCompleted, got %d", len(mgr.GetQueue()))
	}
}

func TestRunDownloadInvalidSaveDirError(t *testing.T) {
	mgr := newTestManager(t, -1)

	// Point SaveDir to an existing regular file so os.MkdirAll fails.
	fileAsDir := filepath.Join(t.TempDir(), "not_a_directory")
	if err := os.WriteFile(fileAsDir, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	item := &models.QueueItem{
		ID:      "q-err-dir",
		Title:   "Bad Dir Test",
		URL:     "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		Mode:    "video",
		Format:  "MP4",
		Quality: "720p",
		SaveDir: fileAsDir,
		Status:  "downloading",
	}
	mgr.mu.Lock()
	mgr.queue = append(mgr.queue, item)
	mgr.mu.Unlock()

	mgr.runDownload(item)

	q := mgr.GetQueue()
	if len(q) != 1 || q[0].Status != "failed" {
		t.Fatalf("expected failed status for invalid saveDir, got %+v", q)
	}
	if !strings.Contains(q[0].Error, "Cannot create download folder") && !strings.Contains(q[0].Error, "yt-dlp not found") {
		t.Fatalf("unexpected error message: %q", q[0].Error)
	}
}

func TestProcessManagementIntegration_KillProcessTree(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/c", "ping -n 30 127.0.0.1 >nul")
	} else {
		cmd = exec.CommandContext(ctx, "sleep", "30")
	}
	tools.ConfigureCmd(cmd)
	cmd.Cancel = func() error {
		return tools.KillProcessTree(cmd)
	}
	cmd.WaitDelay = 2 * time.Second

	if err := cmd.Start(); err != nil {
		t.Fatalf("cmd.Start failed: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	time.Sleep(150 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected non-nil error after cancelling running process")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("process tree did not terminate within 5s after cancel")
	}
}

func TestHumanizeErrorExtended(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"ERROR: No space left on device", "Cannot write to the download folder"},
		{"ERROR: Permission denied", "Cannot write to the download folder"},
		{"HTTP Error 429: Too Many Requests", "rate-limited"},
		{"This playlist is private", "playlist is private"},
		{"ffmpeg not found", "FFmpeg is required"},
		{"", "unexpected error"},
	}
	for _, tc := range cases {
		got := HumanizeError(tc.raw)
		if !strings.Contains(strings.ToLower(got), strings.ToLower(tc.want)) {
			t.Errorf("HumanizeError(%q) = %q, expected substring %q", tc.raw, got, tc.want)
		}
	}
}
