package config

import (
	"os"
	"path/filepath"
	"testing"

	"YoutubeDownloader/internal/models"
)

func TestManagerSaveLoadAndReset(t *testing.T) {
	tmpDir := t.TempDir()
	mgr := &Manager{
		configPath: filepath.Join(tmpDir, "config.json"),
		cfg:        DefaultConfig(),
	}

	if err := mgr.Load(); err != nil {
		t.Fatalf("Load() on missing file failed: %v", err)
	}

	if _, err := os.Stat(mgr.ConfigPath()); err != nil {
		t.Fatalf("expected config file to be created: %v", err)
	}

	updated, err := mgr.Save(models.AppConfig{
		DownloadDir:            tmpDir,
		DefaultMode:            "audio",
		DefaultQuality:         "1080p",
		DefaultVideoFormat:     "MKV",
		DefaultAudioFormat:     "M4A",
		MaxConcurrentDownloads: 99, // should clamp to 5
		Theme:                  "dark",
		CheckClipboard:         false,
	})
	if err != nil {
		t.Fatalf("Save() failed: %v", err)
	}
	if updated.MaxConcurrentDownloads != 5 {
		t.Fatalf("expected clamped MaxConcurrentDownloads=5, got %d", updated.MaxConcurrentDownloads)
	}

	reloaded := &Manager{configPath: mgr.ConfigPath()}
	if err := reloaded.Load(); err != nil {
		t.Fatalf("reloaded.Load() failed: %v", err)
	}
	got := reloaded.Get()
	if got.DefaultMode != "audio" || got.Theme != "dark" || got.DownloadDir != tmpDir {
		t.Fatalf("unexpected reloaded config: %+v", got)
	}

	resetCfg, err := reloaded.Reset()
	if err != nil {
		t.Fatalf("Reset() failed: %v", err)
	}
	if resetCfg.DefaultMode != "video" || resetCfg.Theme != "light" {
		t.Fatalf("unexpected reset config: %+v", resetCfg)
	}
}
