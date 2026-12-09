package downloader

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"
)

var (
	idSeq      atomic.Uint64
	progressRe = regexp.MustCompile(`\[download\]\s+(\d+(?:\.\d+)?)%(?:\s+of\s+~\s*|\s+of\s+)?(?:[^\s]+)?(?:\s+at\s+([^\s]+))?(?:\s+ETA\s+([^\s]+))?`)
	destRe     = regexp.MustCompile(`\[download\] Destination:\s+(.+)$`)
	mergerRe   = regexp.MustCompile(`\[Merger\] Merging formats into "(.+)"`)
	extractRe  = regexp.MustCompile(`\[ExtractAudio\] Destination:\s+(.+)$`)
)

type ytDlpJSON struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Uploader  string  `json:"uploader"`
	Channel   string  `json:"channel"`
	Duration  float64 `json:"duration"`
	Thumbnail string  `json:"thumbnail"`
	Formats   []struct {
		Height int    `json:"height"`
		VCodec string `json:"vcodec"`
		ACodec string `json:"acodec"`
	} `json:"formats"`
}

// AnalyzeURL runs yt-dlp to extract metadata and available streams for a video URL.
func AnalyzeURL(ctx context.Context, ytDlpPath, rawURL string) (models.VideoInfo, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return models.VideoInfo{}, errors.New("please enter a video URL")
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return models.VideoInfo{}, errors.New("URL must start with http:// or https://")
	}

	resolvedYtDlp, err := tools.ResolveYtDlpPath(ytDlpPath)
	if err != nil {
		return models.VideoInfo{}, fmt.Errorf("yt-dlp is not available: %v", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, resolvedYtDlp,
		"--dump-single-json",
		"--no-playlist",
		"--no-warnings",
		"--no-config",
		trimmed,
	)
	tools.ConfigureCmd(cmd)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := parseYtDlpError(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return models.VideoInfo{}, fmt.Errorf("%s", HumanizeError(errMsg))
	}

	var parsed ytDlpJSON
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		return models.VideoInfo{}, fmt.Errorf("failed to parse video metadata: %w", err)
	}

	channel := parsed.Channel
	if channel == "" {
		channel = parsed.Uploader
	}
	if channel == "" {
		channel = "Unknown channel"
	}

	resSet := make(map[int]bool)
	hasAudio := false
	for _, f := range parsed.Formats {
		if f.ACodec != "" && f.ACodec != "none" {
			hasAudio = true
		}
		if f.VCodec != "" && f.VCodec != "none" && f.Height > 0 {
			resSet[f.Height] = true
		}
	}

	var heights []int
	for h := range resSet {
		heights = append(heights, h)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(heights)))

	var resolutions []string
	for _, h := range heights {
		resolutions = append(resolutions, fmt.Sprintf("%dp", h))
	}
	if len(resolutions) == 0 {
		resolutions = []string{"Best available"}
	}

	return models.VideoInfo{
		ID:              parsed.ID,
		URL:             trimmed,
		Title:           parsed.Title,
		Channel:         channel,
		Duration:        formatDuration(int(parsed.Duration)),
		Thumbnail:       parsed.Thumbnail,
		Resolutions:     resolutions,
		HasAudioStreams: hasAudio,
	}, nil
}

// Manager coordinates concurrent yt-dlp downloads, queue state, and persistent history.
type Manager struct {
	mu                     sync.Mutex
	ctx                    context.Context
	cfgMgr                 *config.Manager
	queue                  []*models.QueueItem
	history                []models.HistoryItem
	playlistQueue          []*models.PlaylistQueue
	playlistHistory        []models.PlaylistHistoryItem
	cancels                map[string]context.CancelFunc
	doneChans              map[string]chan struct{}
	destPaths              map[string]string
	lastEmit               map[string]time.Time
	plLastEmit             map[string]time.Time
	historyPath            string
	playlistQueuePath      string
	playlistHistoryPath    string
	onQueueChange          func([]models.QueueItem)
	onHistoryChange        func([]models.HistoryItem)
	onPlaylistQueueChange  func([]models.PlaylistQueue)
	onPlaylistHistoryChange func([]models.PlaylistHistoryItem)
}

// NewManager creates a download Manager and loads persisted history and playlist state.
func NewManager(cfgMgr *config.Manager, onQueueChange func([]models.QueueItem), onHistoryChange func([]models.HistoryItem)) *Manager {
	configBase, err := os.UserConfigDir()
	if err != nil || configBase == "" {
		configBase = "."
	}
	baseDir := filepath.Join(configBase, "VideoDownloader")
	histPath := filepath.Join(baseDir, "history.json")
	plQueuePath := filepath.Join(baseDir, "playlist_queue.json")
	plHistPath := filepath.Join(baseDir, "playlist_history.json")

	m := &Manager{
		ctx:                 context.Background(),
		cfgMgr:              cfgMgr,
		cancels:             make(map[string]context.CancelFunc),
		doneChans:           make(map[string]chan struct{}),
		destPaths:           make(map[string]string),
		lastEmit:            make(map[string]time.Time),
		plLastEmit:          make(map[string]time.Time),
		historyPath:         histPath,
		playlistQueuePath:   plQueuePath,
		playlistHistoryPath: plHistPath,
		onQueueChange:       onQueueChange,
		onHistoryChange:     onHistoryChange,
	}
	m.loadHistory()
	m.loadPlaylistState()
	return m
}

// SetPlaylistCallbacks registers callbacks for playlist queue and playlist history updates.
func (m *Manager) SetPlaylistCallbacks(onQueue func([]models.PlaylistQueue), onHistory func([]models.PlaylistHistoryItem)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onPlaylistQueueChange = onQueue
	m.onPlaylistHistoryChange = onHistory
}

// SetContext sets the application context used for child processes.
func (m *Manager) SetContext(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ctx = ctx
}

// GetQueue returns a snapshot of all queue items.
func (m *Manager) GetQueue() []models.QueueItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotQueueLocked()
}

// GetHistory returns a snapshot of all history items.
func (m *Manager) GetHistory() []models.HistoryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.HistoryItem, len(m.history))
	copy(out, m.history)
	return out
}

// Enqueue adds a new download job and starts it if concurrency allows.
func (m *Manager) Enqueue(req models.DownloadRequest) (models.QueueItem, error) {
	urlStr := strings.TrimSpace(req.URL)
	if urlStr == "" {
		return models.QueueItem{}, errors.New("video URL is required")
	}

	cfg := m.cfgMgr.Get()
	saveDir := strings.TrimSpace(req.SaveDir)
	if saveDir == "" {
		saveDir = cfg.DownloadDir
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = urlStr
	}
	mode := req.Mode
	if mode != "audio" {
		mode = "video"
	}
	quality := req.Quality
	if quality == "" {
		quality = cfg.DefaultQuality
	}
	format := req.Format
	if format == "" {
		if mode == "audio" {
			format = cfg.DefaultAudioFormat
		} else {
			format = cfg.DefaultVideoFormat
		}
	}

	if strings.TrimSpace(req.PlaylistTitle) != "" {
		folderName := SanitizeFilename(req.PlaylistTitle)
		if filepath.Base(saveDir) != folderName {
			saveDir = filepath.Join(saveDir, folderName)
		}
	}

	item := &models.QueueItem{
		ID:            nextID("q"),
		Title:         title,
		URL:           urlStr,
		Mode:          mode,
		Quality:       quality,
		Format:        format,
		SaveDir:       saveDir,
		PlaylistIndex: req.PlaylistIndex,
		Status:        "waiting",
	}

	m.mu.Lock()
	m.queue = append([]*models.QueueItem{item}, m.queue...)
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.dispatch()

	return *item, nil
}

// Cancel stops an active or waiting download, cleans up temporary files, and removes it from the queue.
func (m *Manager) Cancel(id string) {
	m.mu.Lock()
	var saveDir, destPath string
	if cancel, ok := m.cancels[id]; ok {
		cancel()
		delete(m.cancels, id)
	}
	doneCh := m.doneChans[id]
	destPath = m.destPaths[id]
	delete(m.destPaths, id)

	filtered := m.queue[:0]
	for _, item := range m.queue {
		if item.ID == id {
			saveDir = item.SaveDir
		} else {
			filtered = append(filtered, item)
		}
	}
	m.queue = filtered
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	if saveDir != "" {
		cleanupTempFiles(saveDir, destPath)
	}

	m.emitQueue(snapshot)
	m.dispatch()
}

// HasActiveDownloads reports whether any download is currently downloading or processing.
func (m *Manager) HasActiveDownloads() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, item := range m.queue {
		if item.Status == "downloading" || item.Status == "processing" {
			return true
		}
	}
	return m.hasActivePlaylistDownloadsLocked()
}

// StopActiveAndSaveFailed stops all active downloads, deletes their temporary files,
// and records them as failed in history before closing the application.
func (m *Manager) StopActiveAndSaveFailed(reason string) {
	if reason == "" {
		reason = "Download stopped because the application was closed."
	}

	m.mu.Lock()
	type activeTarget struct {
		id       string
		saveDir  string
		destPath string
		doneCh   chan struct{}
	}
	var targets []activeTarget

	for _, item := range m.queue {
		if item.Status == "downloading" || item.Status == "processing" {
			if cancel, ok := m.cancels[item.ID]; ok {
				cancel()
				delete(m.cancels, item.ID)
			}
			targets = append(targets, activeTarget{
				id:       item.ID,
				saveDir:  item.SaveDir,
				destPath: m.destPaths[item.ID],
				doneCh:   m.doneChans[item.ID],
			})
			item.Status = "failed"
			item.Speed = ""
			item.Eta = ""
			item.StatusText = ""
			item.Error = reason

			m.appendHistoryLocked(models.HistoryItem{
				ID:        nextID("h"),
				Title:     item.Title,
				URL:       item.URL,
				Mode:      item.Mode,
				Format:    item.Format,
				Quality:   item.Quality,
				SaveDir:   item.SaveDir,
				Status:    "failed",
				Error:     reason,
				CreatedAt: time.Now().Format("2006-01-02 15:04"),
			})
		}
	}
	plTargets := m.stopActivePlaylistsAndSaveLocked("Paused because the application was closed.")
	m.mu.Unlock()

	for _, t := range targets {
		if t.doneCh != nil {
			select {
			case <-t.doneCh:
			case <-time.After(1500 * time.Millisecond):
			}
		}
		if t.saveDir != "" {
			cleanupTempFiles(t.saveDir, t.destPath)
		}
	}
	for _, t := range plTargets {
		if t.doneCh != nil {
			select {
			case <-t.doneCh:
			case <-time.After(1500 * time.Millisecond):
			}
		}
	}
}

// Dispatch triggers queue scheduling up to MaxConcurrentDownloads.
func (m *Manager) Dispatch() {
	m.dispatch()
	m.dispatchPlaylists()
}

// Shutdown cancels all active download processes cleanly during application exit.
func (m *Manager) Shutdown() {
	m.mu.Lock()
	for id, cancel := range m.cancels {
		cancel()
		delete(m.cancels, id)
	}
	doneList := make([]chan struct{}, 0, len(m.doneChans))
	for _, ch := range m.doneChans {
		if ch != nil {
			doneList = append(doneList, ch)
		}
	}
	m.mu.Unlock()

	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()
	for _, ch := range doneList {
		select {
		case <-ch:
		case <-deadline.C:
			return
		}
	}
}

// Pause stops an active download while preserving partial files so it can be resumed.
func (m *Manager) Pause(id string) {
	m.mu.Lock()
	for _, item := range m.queue {
		if item.ID == id && (item.Status == "downloading" || item.Status == "waiting") {
			item.Status = "paused"
			item.Speed = ""
			item.Eta = ""
			break
		}
	}
	if cancel, ok := m.cancels[id]; ok {
		cancel()
		delete(m.cancels, id)
	}
	doneCh := m.doneChans[id]
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	m.dispatch()
}

// Resume re-queues a paused download so yt-dlp continues from partial data.
func (m *Manager) Resume(id string) {
	m.mu.Lock()
	for _, item := range m.queue {
		if item.ID == id && item.Status == "paused" {
			item.Status = "waiting"
			item.Error = ""
			break
		}
	}
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.dispatch()
}

// Retry resets a failed download back to waiting and dispatches it.
func (m *Manager) Retry(id string) {
	m.mu.Lock()
	for _, item := range m.queue {
		if item.ID == id && item.Status == "failed" {
			item.Status = "waiting"
			item.Progress = 0
			item.Speed = ""
			item.Eta = ""
			item.StatusText = ""
			item.CurrentStage = ""
			item.FailedStage = ""
			item.Stages = nil
			item.Error = ""
			break
		}
	}
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.dispatch()
}

// RemoveQueueItem removes a non-active item from the queue.
func (m *Manager) RemoveQueueItem(id string) {
	m.Cancel(id)
}

// RetryAllFailed resets all failed items to waiting.
func (m *Manager) RetryAllFailed() {
	m.mu.Lock()
	for _, item := range m.queue {
		if item.Status == "failed" {
			item.Status = "waiting"
			item.Progress = 0
			item.Speed = ""
			item.Eta = ""
			item.StatusText = ""
			item.CurrentStage = ""
			item.FailedStage = ""
			item.Stages = nil
			item.Error = ""
		}
	}
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.dispatch()
}

// ClearCompleted removes all completed items from the queue.
func (m *Manager) ClearCompleted() {
	m.mu.Lock()
	filtered := m.queue[:0]
	for _, item := range m.queue {
		if item.Status != "completed" {
			filtered = append(filtered, item)
		}
	}
	m.queue = filtered
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	m.emitQueue(snapshot)
}

// RemoveHistoryItem deletes one entry from history.
func (m *Manager) RemoveHistoryItem(id string) {
	m.mu.Lock()
	filtered := m.history[:0]
	for _, h := range m.history {
		if h.ID != id {
			filtered = append(filtered, h)
		}
	}
	m.history = filtered
	m.saveHistoryLocked()
	out := make([]models.HistoryItem, len(m.history))
	copy(out, m.history)
	m.mu.Unlock()

	m.emitHistory(out)
}

// ClearHistory removes all history entries.
func (m *Manager) ClearHistory() {
	m.mu.Lock()
	m.history = nil
	m.saveHistoryLocked()
	m.mu.Unlock()

	m.emitHistory([]models.HistoryItem{})
}

func (m *Manager) dispatch() {
	cfg := m.cfgMgr.Get()
	maxConc := cfg.MaxConcurrentDownloads
	if maxConc < 1 {
		maxConc = 1
	}

	m.mu.Lock()
	active := 0
	for _, item := range m.queue {
		if item.Status == "downloading" || item.Status == "processing" {
			active++
		}
	}

	var toStart []*models.QueueItem
	for i := len(m.queue) - 1; i >= 0 && active < maxConc; i-- {
		item := m.queue[i]
		if item.Status == "waiting" {
			item.Status = "downloading"
			active++
			toStart = append(toStart, item)
		}
	}
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()

	if len(toStart) > 0 {
		m.emitQueue(snapshot)
		for _, item := range toStart {
			itemCopy := *item
			go m.runDownload(&itemCopy)
		}
	}
}

func (m *Manager) runDownload(item *models.QueueItem) {
	cfg := m.cfgMgr.Get()
	ytDlpPath, err := tools.ResolveYtDlpPath(cfg.YtDlpPath)
	if err != nil {
		m.failItem(item.ID, "yt-dlp not found. Check Tools or Settings.")
		return
	}
	ffmpegPath, ffmpegErr := tools.ResolveFfmpegPath(cfg.FfmpegPath)
	ffmpegInfo := models.ToolInfo{
		Name:      "FFmpeg",
		Available: ffmpegErr == nil && ffmpegPath != "",
		Path:      ffmpegPath,
	}

	if err := os.MkdirAll(item.SaveDir, 0o755); err != nil {
		m.failItem(item.ID, fmt.Sprintf("Cannot create download folder: %v", err))
		return
	}

	dlCtx, cancel := context.WithCancel(m.ctx)
	doneCh := make(chan struct{})
	m.mu.Lock()
	m.cancels[item.ID] = cancel
	m.doneChans[item.ID] = doneCh
	m.mu.Unlock()

	defer func() {
		close(doneCh)
		cancel()
		m.mu.Lock()
		delete(m.cancels, item.ID)
		delete(m.doneChans, item.ID)
		m.mu.Unlock()
		m.dispatch()
	}()

	args := buildYtDlpArgs(item, ffmpegInfo)
	cmd := exec.CommandContext(dlCtx, ytDlpPath, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1")
	tools.ConfigureCmd(cmd)
	cmd.Cancel = func() error {
		return tools.KillProcessTree(cmd)
	}
	cmd.WaitDelay = 2 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.failItem(item.ID, err.Error())
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		m.failItem(item.ID, err.Error())
		return
	}

	if err := cmd.Start(); err != nil {
		m.failItem(item.ID, fmt.Sprintf("Failed to start yt-dlp: %v", err))
		return
	}

	tracker := newStageTracker(item.Mode)
	m.applyStageSnapshot(item.ID, tracker, true)

	var finalPath string
	var pathMu sync.Mutex
	var lastErrLines []string

	scanStream := func(r io.Reader) {
		scanner := bufio.NewScanner(r)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		scanner.Split(scanLinesOrCR)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}

			if parseStageLine(
				tracker,
				line,
				func(dest string) {
					pathMu.Lock()
					finalPath = dest
					pathMu.Unlock()
					m.mu.Lock()
					if m.destPaths != nil {
						m.destPaths[item.ID] = dest
					}
					m.mu.Unlock()
				},
				func(merged string) {
					pathMu.Lock()
					finalPath = merged
					pathMu.Unlock()
				},
				func(ext string) {
					pathMu.Lock()
					finalPath = ext
					pathMu.Unlock()
				},
				func() {
					m.applyStageSnapshot(item.ID, tracker, false)
				},
			) {
				continue
			}

			if strings.HasPrefix(line, "ERROR:") {
				pathMu.Lock()
				lastErrLines = append(lastErrLines, strings.TrimSpace(strings.TrimPrefix(line, "ERROR:")))
				pathMu.Unlock()
			}
		}
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		scanStream(stdout)
	}()
	go func() {
		defer wg.Done()
		scanStream(stderr)
	}()

	wg.Wait()
	waitErr := cmd.Wait()

	if dlCtx.Err() != nil {
		// Cancelled by user
		return
	}

	if waitErr != nil {
		errText := waitErr.Error()
		if len(lastErrLines) > 0 {
			errText = lastErrLines[len(lastErrLines)-1]
		}
		failedStage := tracker.failCurrentStage(HumanizeError(errText))
		m.failItemWithStage(item.ID, errText, failedStage, tracker)
		return
	}

	// Finalizing stage: verify the final output file is ready before marking completed
	tracker.beginFinalize()
	m.applyStageSnapshot(item.ID, tracker, true)

	pathMu.Lock()
	resolvedPath := finalPath
	pathMu.Unlock()
	if resolvedPath != "" {
		if st, err := os.Stat(resolvedPath); err != nil || st.Size() == 0 {
			time.Sleep(100 * time.Millisecond)
		}
	}
	resolvedPath = ResolveDownloadedFilePath(item.SaveDir, resolvedPath, item.Title)

	tracker.completeFinalize()
	m.applyStageSnapshot(item.ID, tracker, true)
	m.completeItem(item.ID, resolvedPath)
}

// ResolveDownloadedFilePath verifies candidatePath exists on disk or searches saveDir
// for a matching downloaded file (handling Unicode character substitutions on Windows).
func ResolveDownloadedFilePath(saveDir, candidatePath, title string) string {
	if candidatePath != "" {
		if st, err := os.Stat(candidatePath); err == nil && !st.IsDir() {
			return candidatePath
		}
		if saveDir == "" {
			saveDir = filepath.Dir(candidatePath)
		}
	}
	if saveDir == "" {
		return candidatePath
	}

	normalize := func(s string) string {
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}

	expectedExt := ""
	targetStem := normalize(title)
	if candidatePath != "" {
		base := filepath.Base(candidatePath)
		expectedExt = strings.ToLower(filepath.Ext(base))
		if stem := normalize(strings.TrimSuffix(base, filepath.Ext(base))); stem != "" {
			targetStem = stem
		}
	}
	if targetStem == "" {
		return candidatePath
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		return candidatePath
	}
	var fallback string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".part") || strings.HasSuffix(lower, ".ytdl") || strings.Contains(lower, ".temp.") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if expectedExt != "" && ext != expectedExt {
			continue
		}
		stem := normalize(strings.TrimSuffix(name, filepath.Ext(name)))
		if stem == targetStem {
			return filepath.Join(saveDir, name)
		}
		if fallback == "" && (strings.Contains(stem, targetStem) || strings.Contains(targetStem, stem)) {
			fallback = filepath.Join(saveDir, name)
		}
	}
	if fallback != "" {
		return fallback
	}
	return candidatePath
}

func buildYtDlpArgs(item *models.QueueItem, ffmpeg models.ToolInfo) []string {
	outTemplate := filepath.Join(item.SaveDir, "%(title)s.%(ext)s")
	if item.PlaylistIndex > 0 {
		outTemplate = filepath.Join(item.SaveDir, fmt.Sprintf("%%(title)s-%d.%%(ext)s", item.PlaylistIndex))
	}
	args := []string{
		"--continue",
		"--newline",
		"--progress-delta", "0.2",
		"--no-playlist",
		"--no-warnings",
		"--no-config",
		"-N", "4",
		"-o", outTemplate,
	}
	if item.PlaylistIndex > 0 {
		args = append(args, "--no-overwrites")
	}

	if ffmpeg.Available && ffmpeg.Path != "" {
		args = append(args, "--ffmpeg-location", filepath.Dir(ffmpeg.Path))
	}

	if item.Mode == "audio" {
		args = append(args,
			"-x",
			"--audio-format", strings.ToLower(item.Format),
			"-f", "bestaudio/best",
		)
	} else {
		formatSelector := "bestvideo+bestaudio/best"
		if strings.HasSuffix(item.Quality, "p") {
			height := strings.TrimSuffix(item.Quality, "p")
			if _, err := strconv.Atoi(height); err == nil {
				formatSelector = fmt.Sprintf("bestvideo[height<=%s]+bestaudio/best[height<=%s]/best", height, height)
			}
		}
		args = append(args,
			"-f", formatSelector,
			"--merge-output-format", strings.ToLower(item.Format),
		)
	}

	args = append(args, item.URL)
	return args
}

func (m *Manager) updateProgress(id string, pct float64, speed, eta string) {
	now := time.Now()
	m.mu.Lock()
	foundActive := false
	for _, item := range m.queue {
		if item.ID == id {
			if item.Status != "downloading" && item.Status != "processing" {
				m.mu.Unlock()
				return
			}
			foundActive = true
			item.Progress = pct
			if speed != "" {
				item.Speed = speed
			}
			if eta != "" {
				item.Eta = eta
			}
			break
		}
	}
	shouldEmit := foundActive && (pct >= 99.9 || now.Sub(m.lastEmit[id]) >= 150*time.Millisecond)
	var snapshot []models.QueueItem
	if shouldEmit {
		m.lastEmit[id] = now
		snapshot = m.snapshotQueueLocked()
	}
	m.mu.Unlock()

	if shouldEmit {
		m.emitQueue(snapshot)
	}
}

func (m *Manager) updateProcessing(id, statusText string) {
	m.mu.Lock()
	foundActive := false
	for _, item := range m.queue {
		if item.ID == id {
			if item.Status != "downloading" && item.Status != "processing" {
				m.mu.Unlock()
				return
			}
			foundActive = true
			item.Status = "processing"
			item.Progress = 100
			item.StatusText = statusText
			break
		}
	}
	if !foundActive {
		m.mu.Unlock()
		return
	}
	snapshot := m.snapshotQueueLocked()
	m.mu.Unlock()
	m.emitQueue(snapshot)
}

func (m *Manager) applyStageSnapshot(id string, tracker *stageTracker, forceEmit bool) {
	stages, currentStage, overall, speed, eta, statusText, isProcessing := tracker.snapshot()
	now := time.Now()
	m.mu.Lock()
	foundActive := false
	statusChanged := false
	for _, item := range m.queue {
		if item.ID == id {
			if item.Status != "downloading" && item.Status != "processing" {
				m.mu.Unlock()
				return
			}
			foundActive = true
			newStatus := "downloading"
			if isProcessing {
				newStatus = "processing"
			}
			statusChanged = item.Status != newStatus
			item.Status = newStatus
			item.Progress = overall
			item.Stages = stages
			item.CurrentStage = currentStage
			item.StatusText = statusText
			item.Speed = speed
			item.Eta = eta
			break
		}
	}
	shouldEmit := foundActive && (forceEmit || statusChanged || overall >= 99.9 || now.Sub(m.lastEmit[id]) >= 150*time.Millisecond)
	var snapshot []models.QueueItem
	if shouldEmit {
		m.lastEmit[id] = now
		snapshot = m.snapshotQueueLocked()
	}
	m.mu.Unlock()

	if shouldEmit {
		m.emitQueue(snapshot)
	}
}

func (m *Manager) failItemWithStage(id, errMsg, failedStage string, tracker *stageTracker) {
	stages, currentStage, _, _, _, _, _ := tracker.snapshot()
	friendly := HumanizeError(errMsg)
	m.mu.Lock()
	var failedItem *models.QueueItem
	for _, item := range m.queue {
		if item.ID == id {
			item.Status = "failed"
			item.Speed = ""
			item.Eta = ""
			item.StatusText = ""
			item.Stages = stages
			item.CurrentStage = currentStage
			item.FailedStage = failedStage
			item.Error = friendly
			copyItem := *item
			failedItem = &copyItem
			break
		}
	}
	if failedItem != nil {
		m.appendHistoryLocked(models.HistoryItem{
			ID:        nextID("h"),
			Title:     failedItem.Title,
			URL:       failedItem.URL,
			Mode:      failedItem.Mode,
			Format:    failedItem.Format,
			Quality:   failedItem.Quality,
			SaveDir:   failedItem.SaveDir,
			Status:    "failed",
			Error:     friendly,
			CreatedAt: time.Now().Format("2006-01-02 15:04"),
		})
	}
	snapshot := m.snapshotQueueLocked()
	histOut := make([]models.HistoryItem, len(m.history))
	copy(histOut, m.history)
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.emitHistory(histOut)
}

func (m *Manager) failItem(id, errMsg string) {
	friendly := HumanizeError(errMsg)
	m.mu.Lock()
	var failedItem *models.QueueItem
	for _, item := range m.queue {
		if item.ID == id {
			item.Status = "failed"
			item.Speed = ""
			item.Eta = ""
			item.StatusText = ""
			item.Error = friendly
			copyItem := *item
			failedItem = &copyItem
			break
		}
	}
	if failedItem != nil {
		m.appendHistoryLocked(models.HistoryItem{
			ID:        nextID("h"),
			Title:     failedItem.Title,
			URL:       failedItem.URL,
			Mode:      failedItem.Mode,
			Format:    failedItem.Format,
			Quality:   failedItem.Quality,
			SaveDir:   failedItem.SaveDir,
			Status:    "failed",
			Error:     friendly,
			CreatedAt: time.Now().Format("2006-01-02 15:04"),
		})
	}
	snapshot := m.snapshotQueueLocked()
	histOut := make([]models.HistoryItem, len(m.history))
	copy(histOut, m.history)
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.emitHistory(histOut)
}

func (m *Manager) completeItem(id, finalPath string) {
	fileSize := ""
	if finalPath != "" {
		if st, err := os.Stat(finalPath); err == nil {
			fileSize = formatBytes(st.Size())
		}
	}

	m.mu.Lock()
	var completedItem *models.QueueItem
	for _, item := range m.queue {
		if item.ID == id {
			item.Status = "completed"
			item.Progress = 100
			item.Speed = ""
			item.Eta = ""
			item.StatusText = "Completed"
			copyItem := *item
			completedItem = &copyItem
			break
		}
	}
	if completedItem != nil {
		m.appendHistoryLocked(models.HistoryItem{
			ID:        nextID("h"),
			Title:     completedItem.Title,
			URL:       completedItem.URL,
			Mode:      completedItem.Mode,
			Format:    completedItem.Format,
			Quality:   completedItem.Quality,
			FileSize:  fileSize,
			FilePath:  finalPath,
			SaveDir:   completedItem.SaveDir,
			Status:    "completed",
			CreatedAt: time.Now().Format("2006-01-02 15:04"),
		})
	}
	snapshot := m.snapshotQueueLocked()
	histOut := make([]models.HistoryItem, len(m.history))
	copy(histOut, m.history)
	m.mu.Unlock()

	m.emitQueue(snapshot)
	m.emitHistory(histOut)
}

func (m *Manager) appendHistoryLocked(entry models.HistoryItem) {
	m.history = append([]models.HistoryItem{entry}, m.history...)
	if len(m.history) > 200 {
		m.history = m.history[:200]
	}
	m.saveHistoryLocked()
}

func (m *Manager) loadHistory() {
	data, err := os.ReadFile(m.historyPath)
	if err != nil {
		return
	}
	var items []models.HistoryItem
	if err := json.Unmarshal(data, &items); err == nil {
		m.history = items
	}
	m.cleanupHistory()
}

func (m *Manager) cleanupHistory() {
	cfg := m.cfgMgr.Get()
	retention := cfg.HistoryRetention
	if retention < 0 {
		return // Never delete
	}
	if retention == 0 {
		// Session only - clear all history on startup
		m.history = nil
		m.saveHistoryLocked()
		return
	}
	// 1-7 days: keep only items within retention period
	cutoff := time.Now().AddDate(0, 0, -retention)
	filtered := m.history[:0]
	for _, h := range m.history {
		t, err := parseCreatedAt(h.CreatedAt)
		if err != nil {
			// If we can't parse, keep the item
			filtered = append(filtered, h)
			continue
		}
		if t.After(cutoff) {
			filtered = append(filtered, h)
		}
	}
	if len(filtered) != len(m.history) {
		m.history = filtered
		m.saveHistoryLocked()
	}
}

func nextID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), idSeq.Add(1))
}

func parseCreatedAt(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	for _, layout := range []string{"2006-01-02 15:04:05", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, trimmed, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized timestamp: %s", raw)
}

func writeJSONAtomic(path string, v any) {
	_ = os.MkdirAll(filepath.Dir(path), 0o755)
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		_ = os.Remove(tmpPath)
		return
	}
	_ = os.Rename(tmpPath, path)
}

func (m *Manager) saveHistoryLocked() {
	writeJSONAtomic(m.historyPath, m.history)
}

// PruneExpiredHistory removes history entries older than the configured retention days (when > 0).
func (m *Manager) PruneExpiredHistory() {
	cfg := m.cfgMgr.Get()
	if cfg.HistoryRetention <= 0 {
		return
	}

	m.mu.Lock()
	prevHistLen := len(m.history)
	m.cleanupHistory()
	histChanged := len(m.history) != prevHistLen
	var histSnap []models.HistoryItem
	if histChanged {
		histSnap = make([]models.HistoryItem, len(m.history))
		copy(histSnap, m.history)
	}

	prevPlLen := len(m.playlistHistory)
	m.cleanupPlaylistHistory()
	plChanged := len(m.playlistHistory) != prevPlLen
	var plSnap []models.PlaylistHistoryItem
	if plChanged {
		plSnap = make([]models.PlaylistHistoryItem, len(m.playlistHistory))
		for i, h := range m.playlistHistory {
			plSnap[i] = clonePlaylistHistoryItem(h)
		}
	}
	m.mu.Unlock()

	if histChanged {
		m.emitHistory(histSnap)
	}
	if plChanged {
		m.emitPlaylistHistory(plSnap)
	}
}

func (m *Manager) snapshotQueueLocked() []models.QueueItem {
	out := make([]models.QueueItem, len(m.queue))
	for i, item := range m.queue {
		out[i] = *item
	}
	return out
}

func (m *Manager) emitQueue(items []models.QueueItem) {
	if m.onQueueChange != nil {
		m.onQueueChange(items)
	}
}

func (m *Manager) emitHistory(items []models.HistoryItem) {
	if m.onHistoryChange != nil {
		m.onHistoryChange(items)
	}
}

func scanLinesOrCR(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

func parseYtDlpError(stderr string) string {
	for _, line := range strings.Split(stderr, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ERROR:") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "ERROR:"))
		}
	}
	return strings.TrimSpace(stderr)
}

func formatDuration(totalSeconds int) string {
	if totalSeconds <= 0 {
		return "0:00"
	}
	h := totalSeconds / 3600
	m := (totalSeconds % 3600) / 60
	s := totalSeconds % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

// cleanupTempFiles removes partial download artifacts (.part, .ytdl, .temp.*) for a cancelled or stopped download.
func cleanupTempFiles(saveDir, destPath string) {
	if destPath != "" {
		_ = os.Remove(destPath + ".part")
		_ = os.Remove(destPath + ".ytdl")
		_ = os.Remove(destPath)

		ext := filepath.Ext(destPath)
		stem := strings.TrimSuffix(filepath.Base(destPath), ext)
		if stem != "" {
			if entries, err := os.ReadDir(filepath.Dir(destPath)); err == nil {
				for _, entry := range entries {
					if entry.IsDir() {
						continue
					}
					name := entry.Name()
					if strings.HasPrefix(name, stem) &&
						(strings.HasSuffix(name, ".part") ||
							strings.HasSuffix(name, ".ytdl") ||
							strings.Contains(name, ".part-Frag") ||
							strings.Contains(name, ".temp.")) {
						_ = os.Remove(filepath.Join(filepath.Dir(destPath), name))
					}
				}
			}
		}
		return
	}

	// Fallback if destination filename was not yet emitted: remove generic .part / .ytdl temp files in saveDir.
	if entries, err := os.ReadDir(saveDir); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") || strings.Contains(name, ".part-Frag") {
				_ = os.Remove(filepath.Join(saveDir, name))
			}
		}
	}
}

// HumanizeError translates raw yt-dlp/FFmpeg/OS errors into clear, user-friendly messages.
func HumanizeError(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "Download failed due to an unexpected error. Please try again."
	}
	lower := strings.ToLower(trimmed)

	switch {
	case strings.Contains(lower, "getaddrinfo failed") ||
		strings.Contains(lower, "urlopen error") ||
		strings.Contains(lower, "timed out") ||
		strings.Contains(lower, "connection reset") ||
		strings.Contains(lower, "network is unreachable") ||
		strings.Contains(lower, "connection problem"):
		return "Connection problem. Please check your internet connection and try again."

	case strings.Contains(lower, "unsupported url") ||
		strings.Contains(lower, "not a valid url") ||
		strings.Contains(lower, "url must start with"):
		return "Invalid or unsupported URL. Please check the link and try again."

	case strings.Contains(lower, "private playlist") ||
		strings.Contains(lower, "this playlist is private"):
		return "This playlist is private and cannot be accessed."

	case strings.Contains(lower, "playlist does not exist") ||
		strings.Contains(lower, "the playlist does not exist") ||
		strings.Contains(lower, "playlist is unavailable"):
		return "This playlist does not exist or is unavailable."

	case strings.Contains(lower, "playlist is empty"):
		return "This playlist is empty or has no available videos."

	case strings.Contains(lower, "video unavailable") ||
		strings.Contains(lower, "private video") ||
		strings.Contains(lower, "has been removed") ||
		strings.Contains(lower, "not available"):
		return "This video is unavailable, private, or has been removed."

	case strings.Contains(lower, "sign in to confirm") ||
		strings.Contains(lower, "age-restricted") ||
		strings.Contains(lower, "cookies"):
		return "This video requires sign-in or age verification and cannot be downloaded directly."

	case strings.Contains(lower, "http error 403") ||
		strings.Contains(lower, "http error 429") ||
		strings.Contains(lower, "too many requests"):
		return "Server denied or rate-limited the request (HTTP 403/429). Please try again later."

	case strings.Contains(lower, "no space left") ||
		strings.Contains(lower, "permission denied") ||
		strings.Contains(lower, "access is denied"):
		return "Cannot write to the download folder. Check available disk space and folder permissions."

	case strings.Contains(lower, "ffmpeg") && strings.Contains(lower, "not"):
		return "FFmpeg is required to process or merge this format. Check the Tools page."

	case strings.Contains(lower, "application was closed"):
		return "Download stopped because the application was closed."

	default:
		return trimmed
	}
}
