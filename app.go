package main

import (
	"context"
	"os"
	"os/exec"
	goruntime "runtime"
	"sync"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct exposes backend services to the React frontend via Wails bindings.
type App struct {
	ctx        context.Context
	cfgManager *config.Manager

	toolsMu    sync.RWMutex
	toolStatus models.ToolsStatus
}

// NewApp creates a new App application struct.
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. It initializes configuration and detects external tools.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	mgr, err := config.NewManager()
	if err != nil {
		runtime.LogWarningf(ctx, "Failed to load config, using defaults: %v", err)
	}
	a.cfgManager = mgr

	a.RefreshToolStatus()
}

// GetConfig returns the current application configuration.
func (a *App) GetConfig() models.AppConfig {
	if a.cfgManager == nil {
		return config.DefaultConfig()
	}
	return a.cfgManager.Get()
}

// GetConfigPath returns the path to the persisted configuration file.
func (a *App) GetConfigPath() string {
	if a.cfgManager == nil {
		return ""
	}
	return a.cfgManager.ConfigPath()
}

// SaveConfig validates and persists the application configuration, refreshing tool detection.
func (a *App) SaveConfig(cfg models.AppConfig) (models.AppConfig, error) {
	if a.cfgManager == nil {
		var err error
		a.cfgManager, err = config.NewManager()
		if err != nil {
			return cfg, err
		}
	}

	saved, err := a.cfgManager.Save(cfg)
	if err != nil {
		return saved, err
	}

	a.RefreshToolStatus()
	return saved, nil
}

// ResetConfig restores default settings and persists them.
func (a *App) ResetConfig() (models.AppConfig, error) {
	if a.cfgManager == nil {
		return config.DefaultConfig(), nil
	}
	saved, err := a.cfgManager.Reset()
	if err != nil {
		return saved, err
	}
	a.RefreshToolStatus()
	return saved, nil
}

// SelectDownloadDirectory opens a native OS folder picker and returns the chosen path.
func (a *App) SelectDownloadDirectory() (string, error) {
	cfg := a.GetConfig()
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "Select Download Folder",
		DefaultDirectory: cfg.DownloadDir,
	})
}

// GetToolStatus returns the latest cached detection status for yt-dlp and FFmpeg.
func (a *App) GetToolStatus() models.ToolsStatus {
	a.toolsMu.RLock()
	defer a.toolsMu.RUnlock()
	return a.toolStatus
}

// RefreshToolStatus re-detects yt-dlp and FFmpeg availability and versions.
func (a *App) RefreshToolStatus() models.ToolsStatus {
	cfg := a.GetConfig()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}

	status := tools.DetectAll(ctx, cfg.YtDlpPath, cfg.FfmpegPath)

	a.toolsMu.Lock()
	a.toolStatus = status
	a.toolsMu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "tools:updated", status)
	}
	return status
}

// OpenFolder opens the specified directory in the OS file manager.
func (a *App) OpenFolder(path string) error {
	if path == "" {
		path = a.GetConfig().DownloadDir
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		_ = os.MkdirAll(path, 0o755)
	}

	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", path)
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	return cmd.Start()
}
