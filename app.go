package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	goruntime "runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/downloader"
	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct exposes backend services to the React frontend via Wails bindings.
type App struct {
	ctx              context.Context
	cfgManager       *config.Manager
	dlManager        *downloader.Manager
	emitFn           func(event string, data ...interface{})
	closingConfirmed atomic.Bool

	toolsMu    sync.RWMutex
	toolStatus models.ToolsStatus
}

// NewApp creates a new App application struct.
func NewApp() *App {
	return &App{}
}

func (a *App) emit(event string, data ...interface{}) {
	if a.emitFn != nil {
		a.emitFn(event, data...)
		return
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, event, data...)
	}
}

// startup is called when the app starts. It initializes configuration, download manager, and detects external tools.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	mgr, err := config.NewManager()
	if err != nil && a.emitFn == nil {
		runtime.LogWarningf(ctx, "Failed to load config, using defaults: %v", err)
	}
	a.cfgManager = mgr

	a.dlManager = downloader.NewManager(
		mgr,
		func(items []models.QueueItem) {
			a.emit("queue:updated", items)
		},
		func(items []models.HistoryItem) {
			a.emit("history:updated", items)
		},
	)
	a.dlManager.SetPlaylistCallbacks(
		func(items []models.PlaylistQueue) {
			a.emit("playlist_queue:updated", items)
		},
		func(items []models.PlaylistHistoryItem) {
			a.emit("playlist_history:updated", items)
		},
	)
	a.dlManager.SetContext(ctx)

	a.toolsMu.Lock()
	a.toolStatus = models.ToolsStatus{
		YtDlp:  models.ToolInfo{Name: "yt-dlp"},
		Ffmpeg: models.ToolInfo{Name: "FFmpeg"},
	}
	a.toolsMu.Unlock()

	go a.RefreshToolStatus()
	go a.watchClipboard()
}

// shutdown cleans up active download processes when the application exits.
func (a *App) shutdown(_ context.Context) {
	if a.dlManager != nil {
		a.dlManager.Shutdown()
	}
}

// beforeClose intercepts OS-level close requests (e.g. Alt+F4 or taskbar close)
// when downloads are still running.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	if a.closingConfirmed.Load() || a.dlManager == nil || !a.dlManager.HasActiveDownloads() {
		return false
	}

	choice, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:          runtime.QuestionDialog,
		Title:         "Active Downloads in Progress",
		Message:       "Downloads are currently running. Closing now will stop them, delete temporary files, and save them as failed in History. Close anyway?",
		Buttons:       []string{"Keep Downloading", "Stop & Close"},
		DefaultButton: "Keep Downloading",
		CancelButton:  "Keep Downloading",
	})
	if err != nil || choice != "Stop & Close" {
		return true
	}

	a.dlManager.StopActiveAndSaveFailed("Download stopped because the application was closed.")
	a.closingConfirmed.Store(true)
	return false
}

// ConfirmCloseAndQuit stops active downloads, removes partial files, records them as failed, and quits.
func (a *App) ConfirmCloseAndQuit() {
	if a.dlManager != nil {
		a.dlManager.StopActiveAndSaveFailed("Download stopped because the application was closed.")
	}
	a.closingConfirmed.Store(true)
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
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

	if saved.DownloadDir != "" {
		_ = os.MkdirAll(saved.DownloadDir, 0o755)
	}
	if a.dlManager != nil {
		if saved.HistoryRetention > 0 {
			a.dlManager.PruneExpiredHistory()
		}
		a.dlManager.Dispatch()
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
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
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

	a.emit("tools:updated", status)
	return status
}

// AnalyzeURL extracts video metadata and available streams using yt-dlp.
func (a *App) AnalyzeURL(rawURL string) (models.VideoInfo, error) {
	cfg := a.GetConfig()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return downloader.AnalyzeURL(ctx, cfg.YtDlpPath, rawURL)
}

// AnalyzeLink automatically detects whether rawURL is a single video or a playlist and returns metadata.
func (a *App) AnalyzeLink(rawURL string) (models.AnalyzeResult, error) {
	cfg := a.GetConfig()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return downloader.AnalyzeLink(ctx, cfg.YtDlpPath, rawURL)
}

// StartPlaylistDownload enqueues a playlist download job into the playlist queue.
func (a *App) StartPlaylistDownload(req models.PlaylistDownloadRequest) (models.PlaylistQueue, error) {
	if a.dlManager == nil {
		return models.PlaylistQueue{}, fmt.Errorf("download manager is not initialized")
	}
	return a.dlManager.EnqueuePlaylist(req)
}

// GetPlaylistQueue returns the current playlist queue.
func (a *App) GetPlaylistQueue() []models.PlaylistQueue {
	if a.dlManager == nil {
		return []models.PlaylistQueue{}
	}
	return a.dlManager.GetPlaylistQueue()
}

// MovePlaylistQueueItem moves a playlist up or down in the queue.
func (a *App) MovePlaylistQueueItem(plID, direction string) {
	if a.dlManager != nil {
		a.dlManager.MovePlaylistQueueItem(plID, direction)
	}
}

// PausePlaylist pauses an active or waiting playlist.
func (a *App) PausePlaylist(plID string) {
	if a.dlManager != nil {
		a.dlManager.PausePlaylist(plID)
	}
}

// ResumePlaylist resumes a paused playlist.
func (a *App) ResumePlaylist(plID string) {
	if a.dlManager != nil {
		a.dlManager.ResumePlaylist(plID)
	}
}

// CancelPlaylist stops and removes a playlist from the queue.
func (a *App) CancelPlaylist(plID string) {
	if a.dlManager != nil {
		a.dlManager.CancelPlaylist(plID)
	}
}

// PausePlaylistItem pauses a single video inside a playlist.
func (a *App) PausePlaylistItem(plID, itemID string) {
	if a.dlManager != nil {
		a.dlManager.PausePlaylistItem(plID, itemID)
	}
}

// ResumePlaylistItem resumes a single video inside a playlist.
func (a *App) ResumePlaylistItem(plID, itemID string) {
	if a.dlManager != nil {
		a.dlManager.ResumePlaylistItem(plID, itemID)
	}
}

// CancelPlaylistItem cancels a single video inside a playlist.
func (a *App) CancelPlaylistItem(plID, itemID string) {
	if a.dlManager != nil {
		a.dlManager.CancelPlaylistItem(plID, itemID)
	}
}

// RetryPlaylistItem retries a failed or cancelled video inside a playlist.
func (a *App) RetryPlaylistItem(plID, itemID string) {
	if a.dlManager != nil {
		a.dlManager.RetryPlaylistItem(plID, itemID)
	}
}

// RetryPlaylistFailed retries all failed videos inside a queued playlist.
func (a *App) RetryPlaylistFailed(plID string) {
	if a.dlManager != nil {
		a.dlManager.RetryPlaylistFailed(plID)
	}
}

// ClearCompletedPlaylists removes completed playlists from the queue.
func (a *App) ClearCompletedPlaylists() {
	if a.dlManager != nil {
		a.dlManager.ClearCompletedPlaylists()
	}
}

// ClearPlaylistQueue clears all playlists from the queue.
func (a *App) ClearPlaylistQueue() {
	if a.dlManager != nil {
		a.dlManager.ClearPlaylistQueue()
	}
}

// GetPlaylistHistory returns persisted playlist download history.
func (a *App) GetPlaylistHistory() []models.PlaylistHistoryItem {
	if a.dlManager == nil {
		return []models.PlaylistHistoryItem{}
	}
	return a.dlManager.GetPlaylistHistory()
}

// RemovePlaylistHistoryItem deletes one entry from playlist history.
func (a *App) RemovePlaylistHistoryItem(id string) {
	if a.dlManager != nil {
		a.dlManager.RemovePlaylistHistoryItem(id)
	}
}

// ClearPlaylistHistory deletes all playlist history entries.
func (a *App) ClearPlaylistHistory() {
	if a.dlManager != nil {
		a.dlManager.ClearPlaylistHistory()
	}
}

// RetryPlaylistHistoryFailed re-enqueues failed videos from a playlist history entry.
func (a *App) RetryPlaylistHistoryFailed(histID string) (models.PlaylistQueue, error) {
	if a.dlManager == nil {
		return models.PlaylistQueue{}, nil
	}
	return a.dlManager.RetryPlaylistHistoryFailed(histID)
}

// StartDownload enqueues a new download job and begins processing it.
func (a *App) StartDownload(req models.DownloadRequest) (models.QueueItem, error) {
	if a.dlManager == nil {
		return models.QueueItem{}, fmt.Errorf("download manager is not initialized")
	}
	return a.dlManager.Enqueue(req)
}

// GetQueue returns the current download queue.
func (a *App) GetQueue() []models.QueueItem {
	if a.dlManager == nil {
		return []models.QueueItem{}
	}
	return a.dlManager.GetQueue()
}

// CancelDownload stops an active or waiting download.
func (a *App) CancelDownload(id string) {
	if a.dlManager != nil {
		a.dlManager.Cancel(id)
	}
}

// PauseDownload pauses an active or waiting download while preserving partial files.
func (a *App) PauseDownload(id string) {
	if a.dlManager != nil {
		a.dlManager.Pause(id)
	}
}

// ResumeDownload resumes a paused download.
func (a *App) ResumeDownload(id string) {
	if a.dlManager != nil {
		a.dlManager.Resume(id)
	}
}

// CheckToolUpdates checks whether a newer version of yt-dlp is available upstream.
func (a *App) CheckToolUpdates() models.ToolUpdateInfo {
	status := a.GetToolStatus()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return tools.CheckYtDlpUpdate(ctx, status.YtDlp.Version)
}

// CheckClipboardURL inspects the system clipboard and returns a supported video URL if present.
func (a *App) CheckClipboardURL() string {
	if a.ctx == nil {
		return ""
	}
	text, err := runtime.ClipboardGetText(a.ctx)
	if err != nil {
		return ""
	}
	return extractSupportedVideoURL(text)
}

func (a *App) watchClipboard() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	var lastSeen string
	for {
		select {
		case <-a.ctx.Done():
			return
		case <-ticker.C:
			if !a.GetConfig().CheckClipboard {
				continue
			}
			detected := a.CheckClipboardURL()
			if detected != "" && detected != lastSeen {
				lastSeen = detected
				a.emit("clipboard:url", detected)
			}
		}
	}
}

var supportedVideoHosts = []string{
	"youtube.com",
	"youtu.be",
	"music.youtube.com",
	"vimeo.com",
	"twitch.tv",
	"tiktok.com",
	"twitter.com",
	"x.com",
	"soundcloud.com",
	"dailymotion.com",
	"facebook.com",
	"instagram.com",
	"reddit.com",
}

func extractSupportedVideoURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || strings.ContainsAny(trimmed, " \n\r\t") {
		return ""
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	for _, allowed := range supportedVideoHosts {
		if host == allowed || strings.HasSuffix(host, "."+allowed) {
			return trimmed
		}
	}
	return ""
}

// RetryDownload retries a failed download.
func (a *App) RetryDownload(id string) {
	if a.dlManager != nil {
		a.dlManager.Retry(id)
	}
}

// RemoveQueueItem removes an item from the queue.
func (a *App) RemoveQueueItem(id string) {
	if a.dlManager != nil {
		a.dlManager.RemoveQueueItem(id)
	}
}

// RetryAllFailed retries all failed items in the queue.
func (a *App) RetryAllFailed() {
	if a.dlManager != nil {
		a.dlManager.RetryAllFailed()
	}
}

// ClearCompleted clears all completed items from the queue.
func (a *App) ClearCompleted() {
	if a.dlManager != nil {
		a.dlManager.ClearCompleted()
	}
}

// GetHistory returns the persisted download history.
func (a *App) GetHistory() []models.HistoryItem {
	if a.dlManager == nil {
		return []models.HistoryItem{}
	}
	return a.dlManager.GetHistory()
}

// RemoveHistoryItem deletes one entry from download history.
func (a *App) RemoveHistoryItem(id string) {
	if a.dlManager != nil {
		a.dlManager.RemoveHistoryItem(id)
	}
}

// ClearHistory deletes all download history entries.
func (a *App) ClearHistory() {
	if a.dlManager != nil {
		a.dlManager.ClearHistory()
	}
}

// OpenFolder opens the specified directory in the OS file manager.
func (a *App) OpenFolder(path string) error {
	if path == "" {
		path = a.GetConfig().DownloadDir
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("folder not found: %s", path)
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

// OpenFile opens a downloaded media file with the OS default application.
func (a *App) OpenFile(filePath, saveDir, title string) error {
	if filePath == "" {
		return nil
	}
	resolved := downloader.ResolveDownloadedFilePath(saveDir, filePath, title)
	if st, err := os.Stat(resolved); err != nil || st.IsDir() {
		return fmt.Errorf("file not found: %s", filePath)
	}
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", resolved)
	case "darwin":
		cmd = exec.Command("open", resolved)
	default:
		cmd = exec.Command("xdg-open", resolved)
	}
	return cmd.Start()
}
