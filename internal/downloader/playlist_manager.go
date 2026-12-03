package downloader

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"
)

// GetPlaylistQueue returns a snapshot of all queued playlists and their items.
func (m *Manager) GetPlaylistQueue() []models.PlaylistQueue {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotPlaylistQueueLocked()
}

// GetPlaylistHistory returns a snapshot of all playlist history records.
func (m *Manager) GetPlaylistHistory() []models.PlaylistHistoryItem {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]models.PlaylistHistoryItem, len(m.playlistHistory))
	for i, h := range m.playlistHistory {
		out[i] = clonePlaylistHistoryItem(h)
	}
	return out
}

// EnqueuePlaylist adds a playlist download job to the playlist queue and starts it if idle.
func (m *Manager) EnqueuePlaylist(req models.PlaylistDownloadRequest) (models.PlaylistQueue, error) {
	urlStr := strings.TrimSpace(req.URL)
	if urlStr == "" {
		return models.PlaylistQueue{}, errors.New("playlist URL is required")
	}
	if len(req.Entries) == 0 {
		return models.PlaylistQueue{}, errors.New("please select at least one video to download")
	}

	cfg := m.cfgMgr.Get()
	baseSaveDir := strings.TrimSpace(req.SaveDir)
	if baseSaveDir == "" {
		baseSaveDir = cfg.DownloadDir
	}

	plTitle := strings.TrimSpace(req.Title)
	if plTitle == "" {
		plTitle = "Untitled Playlist"
	}

	plID := strings.TrimSpace(req.PlaylistID)
	if plID == "" {
		plID = ExtractPlaylistID(urlStr)
	}

	mode := req.Mode
	if mode != "audio" {
		mode = "video"
	}
	quality := req.Quality
	if quality == "" {
		quality = cfg.DefaultQuality
	}
	if mode == "audio" {
		quality = "Audio"
	}
	format := req.Format
	if format == "" {
		if mode == "audio" {
			format = cfg.DefaultAudioFormat
		} else {
			format = cfg.DefaultVideoFormat
		}
	}

	folderName := SanitizeFilename(plTitle)
	saveDir := filepath.Join(baseSaveDir, folderName)

	m.mu.Lock()
	for _, existing := range m.playlistQueue {
		if existing.Status == "waiting" || existing.Status == "downloading" || existing.Status == "paused" {
			sameID := plID != "" && existing.PlaylistID == plID
			sameURL := strings.EqualFold(strings.TrimSpace(existing.URL), urlStr)
			if sameID || sameURL {
				m.mu.Unlock()
				return models.PlaylistQueue{}, errors.New("This playlist is already in the queue.")
			}
		}
	}

	queueID := fmt.Sprintf("pl-%d", time.Now().UnixNano())
	items := make([]models.PlaylistQueueItem, 0, len(req.Entries))
	for i, entry := range req.Entries {
		idx := entry.Index
		if idx <= 0 {
			idx = i + 1
		}
		itemID := fmt.Sprintf("%s-v-%d-%d", queueID, idx, i)
		status := "waiting"
		statusText := ""
		var progress float64
		if !entry.Available || strings.TrimSpace(entry.URL) == "" {
			status = "skipped"
			statusText = "Skipped (unavailable)"
			progress = 100
		}
		items = append(items, models.PlaylistQueueItem{
			ID:         itemID,
			PlaylistID: queueID,
			Index:      idx,
			VideoID:    entry.ID,
			Title:      entry.Title,
			URL:        entry.URL,
			Duration:   entry.Duration,
			Thumbnail:  entry.Thumbnail,
			Mode:       mode,
			Quality:    quality,
			Format:     format,
			SaveDir:    saveDir,
			Status:     status,
			Progress:   progress,
			StatusText: statusText,
		})
	}

	pl := &models.PlaylistQueue{
		ID:          queueID,
		PlaylistID:  plID,
		URL:         urlStr,
		Title:       plTitle,
		Thumbnail:   req.Thumbnail,
		Mode:        mode,
		Quality:     quality,
		Format:      format,
		BaseSaveDir: baseSaveDir,
		SaveDir:     saveDir,
		Status:      "waiting",
		TotalVideos: len(items),
		Items:       items,
		CreatedAt:   time.Now().Format("2006-01-02 15:04"),
	}
	recomputePlaylistStatsLocked(pl)

	m.playlistQueue = append(m.playlistQueue, pl)
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	result := clonePlaylistQueue(*pl)
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()

	return result, nil
}

// MovePlaylistQueueItem moves a playlist up or down in the queue order.
func (m *Manager) MovePlaylistQueueItem(plID, direction string) {
	m.mu.Lock()
	idx := -1
	for i, pl := range m.playlistQueue {
		if pl.ID == plID {
			idx = i
			break
		}
	}
	if idx == -1 {
		m.mu.Unlock()
		return
	}

	target := -1
	if direction == "up" && idx > 0 {
		target = idx - 1
	} else if direction == "down" && idx < len(m.playlistQueue)-1 {
		target = idx + 1
	}
	if target == -1 {
		m.mu.Unlock()
		return
	}

	m.playlistQueue[idx], m.playlistQueue[target] = m.playlistQueue[target], m.playlistQueue[idx]
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
}

// PausePlaylist pauses an active or waiting playlist while preserving partial files.
func (m *Manager) PausePlaylist(plID string) {
	m.mu.Lock()
	var targets []string
	var doneChs []chan struct{}
	for _, pl := range m.playlistQueue {
		if pl.ID == plID && (pl.Status == "downloading" || pl.Status == "waiting") {
			pl.Status = "paused"
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.Status == "downloading" || it.Status == "waiting" {
					if it.Status == "downloading" {
						if cancel, ok := m.cancels[it.ID]; ok {
							cancel()
							delete(m.cancels, it.ID)
						}
						if ch := m.doneChans[it.ID]; ch != nil {
							doneChs = append(doneChs, ch)
						}
						targets = append(targets, it.ID)
					}
					it.Status = "paused"
					it.Speed = ""
					it.Eta = ""
				}
			}
			break
		}
	}
	_ = targets
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	for _, ch := range doneChs {
		select {
		case <-ch:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	m.dispatchPlaylists()
}

// ResumePlaylist resumes a paused playlist and dispatches it.
func (m *Manager) ResumePlaylist(plID string) {
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID && pl.Status == "paused" {
			pl.Status = "waiting"
			pl.Error = ""
			for i := range pl.Items {
				if pl.Items[i].Status == "paused" {
					pl.Items[i].Status = "waiting"
					pl.Items[i].Error = ""
				}
			}
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// CancelPlaylist stops active downloads in a playlist and removes it from the queue.
func (m *Manager) CancelPlaylist(plID string) {
	m.mu.Lock()
	type cleanupTarget struct {
		saveDir  string
		destPath string
		doneCh   chan struct{}
	}
	var cleanups []cleanupTarget

	filtered := m.playlistQueue[:0]
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if cancel, ok := m.cancels[it.ID]; ok {
					cancel()
					delete(m.cancels, it.ID)
				}
				if it.Status == "downloading" || it.Status == "processing" {
					cleanups = append(cleanups, cleanupTarget{
						saveDir:  it.SaveDir,
						destPath: m.destPaths[it.ID],
						doneCh:   m.doneChans[it.ID],
					})
					delete(m.destPaths, it.ID)
				}
			}
		} else {
			filtered = append(filtered, pl)
		}
	}
	m.playlistQueue = filtered
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	for _, c := range cleanups {
		if c.doneCh != nil {
			select {
			case <-c.doneCh:
			case <-time.After(1500 * time.Millisecond):
			}
		}
		if c.saveDir != "" {
			cleanupTempFiles(c.saveDir, c.destPath)
		}
	}

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// PausePlaylistItem pauses a single video inside a playlist.
func (m *Manager) PausePlaylistItem(plID, itemID string) {
	m.mu.Lock()
	var doneCh chan struct{}
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID && (it.Status == "downloading" || it.Status == "waiting") {
					it.Status = "paused"
					it.Speed = ""
					it.Eta = ""
					if cancel, ok := m.cancels[it.ID]; ok {
						cancel()
						delete(m.cancels, it.ID)
					}
					doneCh = m.doneChans[it.ID]
					break
				}
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(1500 * time.Millisecond):
		}
	}
	m.dispatchPlaylists()
}

// ResumePlaylistItem resumes a single paused video inside a playlist.
func (m *Manager) ResumePlaylistItem(plID, itemID string) {
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				if pl.Items[i].ID == itemID && pl.Items[i].Status == "paused" {
					pl.Items[i].Status = "waiting"
					pl.Items[i].Error = ""
					break
				}
			}
			if pl.Status == "paused" {
				pl.Status = "waiting"
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// CancelPlaylistItem cancels a single video inside a playlist without stopping the rest of the playlist.
func (m *Manager) CancelPlaylistItem(plID, itemID string) {
	m.mu.Lock()
	var saveDir, destPath string
	var doneCh chan struct{}
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					if cancel, ok := m.cancels[it.ID]; ok {
						cancel()
						delete(m.cancels, it.ID)
					}
					doneCh = m.doneChans[it.ID]
					destPath = m.destPaths[it.ID]
					delete(m.destPaths, it.ID)
					saveDir = it.SaveDir
					it.Status = "cancelled"
					it.Speed = ""
					it.Eta = ""
					it.StatusText = "Cancelled"
					break
				}
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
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

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// RetryPlaylistItem retries a single failed or cancelled video inside a playlist.
func (m *Manager) RetryPlaylistItem(plID, itemID string) {
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID && (it.Status == "failed" || it.Status == "cancelled") {
					it.Status = "waiting"
					it.Progress = 0
					it.Speed = ""
					it.Eta = ""
					it.StatusText = ""
					it.CurrentStage = ""
					it.FailedStage = ""
					it.Stages = nil
					it.Error = ""
					break
				}
			}
			if pl.Status == "completed_with_errors" || pl.Status == "failed" || pl.Status == "completed" {
				pl.Status = "waiting"
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// RetryPlaylistFailed retries all failed videos inside a queued playlist.
func (m *Manager) RetryPlaylistFailed(plID string) {
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			changed := false
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.Status == "failed" {
					it.Status = "waiting"
					it.Progress = 0
					it.Speed = ""
					it.Eta = ""
					it.StatusText = ""
					it.CurrentStage = ""
					it.FailedStage = ""
					it.Stages = nil
					it.Error = ""
					changed = true
				}
			}
			if changed {
				pl.Status = "waiting"
				recomputePlaylistStatsLocked(pl)
			}
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
	m.dispatchPlaylists()
}

// ClearCompletedPlaylists removes finished playlists from the playlist queue.
func (m *Manager) ClearCompletedPlaylists() {
	m.mu.Lock()
	filtered := m.playlistQueue[:0]
	for _, pl := range m.playlistQueue {
		if pl.Status != "completed" && pl.Status != "completed_with_errors" && pl.Status != "cancelled" {
			filtered = append(filtered, pl)
		}
	}
	m.playlistQueue = filtered
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
}

// ClearPlaylistQueue cancels any active playlists and clears the entire playlist queue.
func (m *Manager) ClearPlaylistQueue() {
	m.mu.Lock()
	type cleanupTarget struct {
		saveDir  string
		destPath string
		doneCh   chan struct{}
	}
	var cleanups []cleanupTarget
	for _, pl := range m.playlistQueue {
		for i := range pl.Items {
			it := &pl.Items[i]
			if cancel, ok := m.cancels[it.ID]; ok {
				cancel()
				delete(m.cancels, it.ID)
			}
			if it.Status == "downloading" || it.Status == "processing" {
				cleanups = append(cleanups, cleanupTarget{
					saveDir:  it.SaveDir,
					destPath: m.destPaths[it.ID],
					doneCh:   m.doneChans[it.ID],
				})
				delete(m.destPaths, it.ID)
			}
		}
	}
	m.playlistQueue = nil
	m.savePlaylistQueueLocked()
	m.mu.Unlock()

	for _, c := range cleanups {
		if c.doneCh != nil {
			select {
			case <-c.doneCh:
			case <-time.After(1500 * time.Millisecond):
			}
		}
		if c.saveDir != "" {
			cleanupTempFiles(c.saveDir, c.destPath)
		}
	}

	m.emitPlaylistQueue([]models.PlaylistQueue{})
}

// RemovePlaylistHistoryItem deletes a playlist history entry.
func (m *Manager) RemovePlaylistHistoryItem(id string) {
	m.mu.Lock()
	filtered := m.playlistHistory[:0]
	for _, h := range m.playlistHistory {
		if h.ID != id {
			filtered = append(filtered, h)
		}
	}
	m.playlistHistory = filtered
	m.savePlaylistHistoryLocked()
	out := m.snapshotPlaylistHistoryLocked()
	m.mu.Unlock()

	m.emitPlaylistHistory(out)
}

// ClearPlaylistHistory deletes all playlist history entries.
func (m *Manager) ClearPlaylistHistory() {
	m.mu.Lock()
	m.playlistHistory = nil
	m.savePlaylistHistoryLocked()
	m.mu.Unlock()

	m.emitPlaylistHistory([]models.PlaylistHistoryItem{})
}

// RetryPlaylistHistoryFailed re-enqueues failed videos from a playlist history entry.
func (m *Manager) RetryPlaylistHistoryFailed(histID string) (models.PlaylistQueue, error) {
	m.mu.Lock()
	var found *models.PlaylistHistoryItem
	for i := range m.playlistHistory {
		if m.playlistHistory[i].ID == histID {
			copyH := clonePlaylistHistoryItem(m.playlistHistory[i])
			found = &copyH
			break
		}
	}
	m.mu.Unlock()

	if found == nil {
		return models.PlaylistQueue{}, errors.New("playlist history item not found")
	}

	var failedEntries []models.PlaylistEntry
	for _, it := range found.Items {
		if it.Status == "failed" {
			failedEntries = append(failedEntries, models.PlaylistEntry{
				Index:     it.Index,
				ID:        it.VideoID,
				Title:     it.Title,
				URL:       it.URL,
				Duration:  it.Duration,
				Thumbnail: it.Thumbnail,
				Status:    "available",
				Available: true,
			})
		}
	}
	if len(failedEntries) == 0 {
		return models.PlaylistQueue{}, errors.New("no failed videos to retry in this playlist")
	}

	baseDir := filepath.Dir(found.SaveDir)
	return m.EnqueuePlaylist(models.PlaylistDownloadRequest{
		PlaylistID: found.PlaylistID + "-retry-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		URL:        found.URL + "#retry-" + fmt.Sprintf("%d", time.Now().UnixNano()),
		Title:      found.Title,
		Thumbnail:  found.Thumbnail,
		Mode:       found.Mode,
		Quality:    found.Quality,
		Format:     found.Format,
		SaveDir:    baseDir,
		Entries:    failedEntries,
	})
}

func (m *Manager) dispatchPlaylists() {
	cfg := m.cfgMgr.Get()
	maxConc := cfg.MaxConcurrentDownloads
	if maxConc < 1 {
		maxConc = 1
	}

	m.mu.Lock()
	// Find active downloading playlist, or promote the first waiting playlist.
	var activePl *models.PlaylistQueue
	for _, pl := range m.playlistQueue {
		if pl.Status == "downloading" {
			activePl = pl
			break
		}
	}
	if activePl == nil {
		for _, pl := range m.playlistQueue {
			if pl.Status == "waiting" {
				pl.Status = "downloading"
				activePl = pl
				break
			}
		}
	}

	if activePl == nil {
		m.mu.Unlock()
		return
	}

	// Count active downloads in this playlist.
	activeCount := 0
	hasWaitingOrPaused := false
	for i := range activePl.Items {
		st := activePl.Items[i].Status
		if st == "downloading" || st == "processing" {
			activeCount++
		} else if st == "waiting" || st == "paused" {
			hasWaitingOrPaused = true
		}
	}

	type startTarget struct {
		plID string
		item models.PlaylistQueueItem
	}
	var toStart []startTarget
	stateChanged := false

	for i := 0; i < len(activePl.Items) && activeCount < maxConc; i++ {
		it := &activePl.Items[i]
		if it.Status != "waiting" {
			continue
		}
		// Check duplicate file on disk before downloading.
		if existingPath, ok := findExistingPlaylistFile(it.SaveDir, it.Index); ok {
			it.Status = "skipped"
			it.Progress = 100
			it.FilePath = existingPath
			it.StatusText = "Skipped (already exists)"
			stateChanged = true
			continue
		}
		it.Status = "downloading"
		activeCount++
		stateChanged = true
		toStart = append(toStart, startTarget{plID: activePl.ID, item: *it})
	}

	// Re-check if playlist finished (e.g. all remaining items were skipped or completed/failed).
	finished := false
	var histOut []models.PlaylistHistoryItem
	if activeCount == 0 {
		anyWaiting := false
		anyPaused := false
		for i := range activePl.Items {
			st := activePl.Items[i].Status
			if st == "waiting" {
				anyWaiting = true
			} else if st == "paused" {
				anyPaused = true
			}
		}
		if !anyWaiting && !anyPaused && !hasWaitingOrPaused || (!anyWaiting && !anyPaused) {
			recomputePlaylistStatsLocked(activePl)
			if activePl.FailedVideos > 0 && activePl.CompletedVideos == 0 && activePl.SkippedVideos == 0 {
				activePl.Status = "failed"
			} else if activePl.FailedVideos > 0 {
				activePl.Status = "completed_with_errors"
			} else {
				activePl.Status = "completed"
			}
			activePl.Progress = 100
			m.recordPlaylistHistoryLocked(activePl)
			histOut = m.snapshotPlaylistHistoryLocked()
			finished = true
			stateChanged = true
		} else if !anyWaiting && anyPaused {
			activePl.Status = "paused"
			stateChanged = true
		}
	}

	if stateChanged {
		recomputePlaylistStatsLocked(activePl)
		m.savePlaylistQueueLocked()
	}
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	if stateChanged {
		m.emitPlaylistQueue(snapshot)
	}
	if finished {
		m.emitPlaylistHistory(histOut)
		m.dispatchPlaylists()
		return
	}

	for _, t := range toStart {
		go m.runPlaylistItemDownload(t.plID, t.item)
	}
}

func (m *Manager) runPlaylistItemDownload(plID string, item models.PlaylistQueueItem) {
	cfg := m.cfgMgr.Get()
	ytDlpPath, err := tools.ResolveYtDlpPath(cfg.YtDlpPath)
	if err != nil {
		m.failPlaylistItem(plID, item.ID, "yt-dlp not found. Check Tools or Settings.")
		return
	}
	ffmpegPath, ffmpegErr := tools.ResolveFfmpegPath(cfg.FfmpegPath)
	ffmpegInfo := models.ToolInfo{
		Name:      "FFmpeg",
		Available: ffmpegErr == nil && ffmpegPath != "",
		Path:      ffmpegPath,
	}

	if err := os.MkdirAll(item.SaveDir, 0o755); err != nil {
		m.failPlaylistItem(plID, item.ID, fmt.Sprintf("Cannot create playlist folder: %v", err))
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
		m.dispatchPlaylists()
	}()

	qItem := &models.QueueItem{
		ID:            item.ID,
		Title:         item.Title,
		URL:           item.URL,
		Mode:          item.Mode,
		Quality:       item.Quality,
		Format:        item.Format,
		SaveDir:       item.SaveDir,
		PlaylistIndex: item.Index,
	}
	args := buildYtDlpArgs(qItem, ffmpegInfo)
	cmd := exec.CommandContext(dlCtx, ytDlpPath, args...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1")
	tools.ConfigureCmd(cmd)
	cmd.Cancel = func() error {
		return tools.KillProcessTree(cmd)
	}
	cmd.WaitDelay = 2 * time.Second

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		m.failPlaylistItem(plID, item.ID, err.Error())
		return
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		m.failPlaylistItem(plID, item.ID, err.Error())
		return
	}

	if err := cmd.Start(); err != nil {
		m.failPlaylistItem(plID, item.ID, fmt.Sprintf("Failed to start yt-dlp: %v", err))
		return
	}

	tracker := newStageTracker(item.Mode)
	m.applyPlaylistItemStageSnapshot(plID, item.ID, tracker, true)

	var finalPath string
	var pathMu sync.Mutex
	var lastErrLines []string

	scanStream := func(r io.Reader) {
		scanner := bufio.NewScanner(r)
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
					m.applyPlaylistItemStageSnapshot(plID, item.ID, tracker, false)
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
		// Cancelled or paused by user
		return
	}

	if waitErr != nil {
		errText := waitErr.Error()
		if len(lastErrLines) > 0 {
			errText = lastErrLines[len(lastErrLines)-1]
		}
		failedStage := tracker.failCurrentStage(HumanizeError(errText))
		m.failPlaylistItemWithStage(plID, item.ID, errText, failedStage, tracker)
		return
	}

	// Finalizing stage: verify output file readiness before completing
	tracker.beginFinalize()
	m.applyPlaylistItemStageSnapshot(plID, item.ID, tracker, true)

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
	m.applyPlaylistItemStageSnapshot(plID, item.ID, tracker, true)
	m.completePlaylistItem(plID, item.ID, resolvedPath)
}

func (m *Manager) applyPlaylistItemStageSnapshot(plID, itemID string, tracker *stageTracker, forceEmit bool) {
	stages, currentStage, overall, speed, eta, statusText, isProcessing := tracker.snapshot()
	now := time.Now()
	m.mu.Lock()
	foundActive := false
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					if it.Status != "downloading" && it.Status != "processing" {
						m.mu.Unlock()
						return
					}
					foundActive = true
					if isProcessing {
						it.Status = "processing"
					} else {
						it.Status = "downloading"
					}
					it.Progress = overall
					it.Stages = stages
					it.CurrentStage = currentStage
					it.StatusText = statusText
					it.Speed = speed
					it.Eta = eta
					break
				}
			}
			if foundActive {
				recomputePlaylistStatsLocked(pl)
			}
			break
		}
	}
	shouldEmit := foundActive && (forceEmit || isProcessing || overall >= 99.9 || now.Sub(m.plLastEmit[plID]) >= 200*time.Millisecond)
	var snapshot []models.PlaylistQueue
	if shouldEmit {
		m.plLastEmit[plID] = now
		snapshot = m.snapshotPlaylistQueueLocked()
	}
	m.mu.Unlock()

	if shouldEmit {
		m.emitPlaylistQueue(snapshot)
	}
}

func (m *Manager) failPlaylistItemWithStage(plID, itemID, errMsg, failedStage string, tracker *stageTracker) {
	stages, currentStage, _, _, _, _, _ := tracker.snapshot()
	friendly := HumanizeError(errMsg)
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					it.Status = "failed"
					it.Speed = ""
					it.Eta = ""
					it.StatusText = ""
					it.Stages = stages
					it.CurrentStage = currentStage
					it.FailedStage = failedStage
					it.Error = friendly
					break
				}
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
}

func (m *Manager) updatePlaylistItemProgress(plID, itemID string, pct float64, speed, eta string) {
	now := time.Now()
	m.mu.Lock()
	foundActive := false
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					if it.Status != "downloading" && it.Status != "processing" {
						m.mu.Unlock()
						return
					}
					foundActive = true
					it.Progress = pct
					if speed != "" {
						it.Speed = speed
					}
					if eta != "" {
						it.Eta = eta
					}
					break
				}
			}
			if foundActive {
				recomputePlaylistStatsLocked(pl)
			}
			break
		}
	}
	shouldEmit := foundActive && (pct >= 99.9 || now.Sub(m.plLastEmit[plID]) >= 200*time.Millisecond)
	var snapshot []models.PlaylistQueue
	if shouldEmit {
		m.plLastEmit[plID] = now
		snapshot = m.snapshotPlaylistQueueLocked()
	}
	m.mu.Unlock()

	if shouldEmit {
		m.emitPlaylistQueue(snapshot)
	}
}

func (m *Manager) updatePlaylistItemProcessing(plID, itemID, statusText string) {
	m.mu.Lock()
	found := false
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID && (it.Status == "downloading" || it.Status == "processing") {
					it.Status = "processing"
					it.Progress = 100
					it.StatusText = statusText
					found = true
					break
				}
			}
			if found {
				recomputePlaylistStatsLocked(pl)
			}
			break
		}
	}
	if !found {
		m.mu.Unlock()
		return
	}
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()
	m.emitPlaylistQueue(snapshot)
}

func (m *Manager) failPlaylistItem(plID, itemID, errMsg string) {
	friendly := HumanizeError(errMsg)
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					it.Status = "failed"
					it.Speed = ""
					it.Eta = ""
					it.StatusText = ""
					it.Error = friendly
					break
				}
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
}

func (m *Manager) completePlaylistItem(plID, itemID, finalPath string) {
	m.mu.Lock()
	for _, pl := range m.playlistQueue {
		if pl.ID == plID {
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.ID == itemID {
					it.Status = "completed"
					it.Progress = 100
					it.Speed = ""
					it.Eta = ""
					it.StatusText = "Completed"
					it.FilePath = finalPath
					break
				}
			}
			recomputePlaylistStatsLocked(pl)
			break
		}
	}
	m.savePlaylistQueueLocked()
	snapshot := m.snapshotPlaylistQueueLocked()
	m.mu.Unlock()

	m.emitPlaylistQueue(snapshot)
}

func (m *Manager) hasActivePlaylistDownloadsLocked() bool {
	for _, pl := range m.playlistQueue {
		if pl.Status == "downloading" {
			return true
		}
		for i := range pl.Items {
			if pl.Items[i].Status == "downloading" || pl.Items[i].Status == "processing" {
				return true
			}
		}
	}
	return false
}

func (m *Manager) stopActivePlaylistsAndSaveLocked(reason string) []struct {
	saveDir  string
	destPath string
	doneCh   chan struct{}
} {
	var targets []struct {
		saveDir  string
		destPath string
		doneCh   chan struct{}
	}
	for _, pl := range m.playlistQueue {
		if pl.Status == "downloading" {
			pl.Status = "paused"
			for i := range pl.Items {
				it := &pl.Items[i]
				if it.Status == "downloading" || it.Status == "processing" {
					if cancel, ok := m.cancels[it.ID]; ok {
						cancel()
						delete(m.cancels, it.ID)
					}
					targets = append(targets, struct {
						saveDir  string
						destPath string
						doneCh   chan struct{}
					}{
						saveDir:  it.SaveDir,
						destPath: m.destPaths[it.ID],
						doneCh:   m.doneChans[it.ID],
					})
					it.Status = "paused"
					it.Speed = ""
					it.Eta = ""
					it.StatusText = reason
				}
			}
			recomputePlaylistStatsLocked(pl)
		}
	}
	m.savePlaylistQueueLocked()
	return targets
}

func findExistingPlaylistFile(saveDir string, index int) (string, bool) {
	if saveDir == "" || index <= 0 {
		return "", false
	}
	entries, err := os.ReadDir(saveDir)
	if err != nil {
		return "", false
	}
	suffix := fmt.Sprintf("-%d", index)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		lower := strings.ToLower(name)
		if strings.HasSuffix(lower, ".part") || strings.HasSuffix(lower, ".ytdl") || strings.Contains(lower, ".part-frag") || strings.Contains(lower, ".temp.") {
			continue
		}
		ext := filepath.Ext(name)
		if ext == "" {
			continue
		}
		stem := strings.TrimSuffix(name, ext)
		if strings.HasSuffix(stem, suffix) {
			if info, err := entry.Info(); err == nil && info.Size() > 0 {
				return filepath.Join(saveDir, name), true
			}
		}
	}
	return "", false
}

func recomputePlaylistStatsLocked(pl *models.PlaylistQueue) {
	pl.TotalVideos = len(pl.Items)
	completed := 0
	failed := 0
	skipped := 0
	var progressSum float64

	for _, it := range pl.Items {
		switch it.Status {
		case "completed":
			completed++
			progressSum += 100
		case "failed":
			failed++
			progressSum += 100
		case "skipped":
			skipped++
			progressSum += 100
		case "cancelled":
			progressSum += 100
		case "processing":
			progressSum += 100
		case "downloading", "paused":
			progressSum += it.Progress
		}
	}
	pl.CompletedVideos = completed
	pl.FailedVideos = failed
	pl.SkippedVideos = skipped
	if pl.TotalVideos > 0 {
		pl.Progress = progressSum / float64(pl.TotalVideos)
	} else {
		pl.Progress = 0
	}
}

func (m *Manager) recordPlaylistHistoryLocked(pl *models.PlaylistQueue) {
	itemsCopy := make([]models.PlaylistQueueItem, len(pl.Items))
	copy(itemsCopy, pl.Items)

	entry := models.PlaylistHistoryItem{
		ID:               fmt.Sprintf("ph-%d", time.Now().UnixNano()),
		PlaylistID:       pl.PlaylistID,
		Title:            pl.Title,
		URL:              pl.URL,
		Thumbnail:        pl.Thumbnail,
		Mode:             pl.Mode,
		Format:           pl.Format,
		Quality:          pl.Quality,
		SaveDir:          pl.SaveDir,
		Status:           pl.Status,
		TotalVideos:      pl.TotalVideos,
		DownloadedVideos: pl.CompletedVideos,
		FailedVideos:     pl.FailedVideos,
		SkippedVideos:    pl.SkippedVideos,
		Items:            itemsCopy,
		CreatedAt:        time.Now().Format("2006-01-02 15:04"),
		Error:            pl.Error,
	}
	m.playlistHistory = append([]models.PlaylistHistoryItem{entry}, m.playlistHistory...)
	if len(m.playlistHistory) > 100 {
		m.playlistHistory = m.playlistHistory[:100]
	}
	m.savePlaylistHistoryLocked()
}

func (m *Manager) loadPlaylistState() {
	if data, err := os.ReadFile(m.playlistQueuePath); err == nil {
		var items []*models.PlaylistQueue
		if err := json.Unmarshal(data, &items); err == nil {
			for _, pl := range items {
				if pl.Status == "downloading" {
					pl.Status = "paused"
				}
				for i := range pl.Items {
					if pl.Items[i].Status == "downloading" || pl.Items[i].Status == "processing" {
						pl.Items[i].Status = "paused"
						pl.Items[i].Speed = ""
						pl.Items[i].Eta = ""
						pl.Items[i].StatusText = "Paused (restored)"
					}
				}
				recomputePlaylistStatsLocked(pl)
			}
			m.playlistQueue = items
		}
	}
	if data, err := os.ReadFile(m.playlistHistoryPath); err == nil {
		var hist []models.PlaylistHistoryItem
		if err := json.Unmarshal(data, &hist); err == nil {
			m.playlistHistory = hist
		}
	}
	m.cleanupPlaylistHistory()
}

func (m *Manager) cleanupPlaylistHistory() {
	cfg := m.cfgMgr.Get()
	retention := cfg.HistoryRetention
	if retention < 0 {
		return // Never delete
	}
	if retention == 0 {
		// Session only - clear all playlist history on startup
		m.playlistHistory = nil
		m.savePlaylistHistoryLocked()
		return
	}
	// 1-7 days: keep only items within retention period
	cutoff := time.Now().AddDate(0, 0, -retention)
	filtered := m.playlistHistory[:0]
	for _, h := range m.playlistHistory {
		t, err := time.Parse("2006-01-02 15:04:05", h.CreatedAt)
		if err != nil {
			filtered = append(filtered, h)
			continue
		}
		if t.After(cutoff) {
			filtered = append(filtered, h)
		}
	}
	if len(filtered) != len(m.playlistHistory) {
		m.playlistHistory = filtered
		m.savePlaylistHistoryLocked()
	}
}

func (m *Manager) savePlaylistQueueLocked() {
	_ = os.MkdirAll(filepath.Dir(m.playlistQueuePath), 0o755)
	if data, err := json.MarshalIndent(m.playlistQueue, "", "  "); err == nil {
		_ = os.WriteFile(m.playlistQueuePath, data, 0o644)
	}
}

func (m *Manager) savePlaylistHistoryLocked() {
	_ = os.MkdirAll(filepath.Dir(m.playlistHistoryPath), 0o755)
	if data, err := json.MarshalIndent(m.playlistHistory, "", "  "); err == nil {
		_ = os.WriteFile(m.playlistHistoryPath, data, 0o644)
	}
}

func (m *Manager) snapshotPlaylistQueueLocked() []models.PlaylistQueue {
	out := make([]models.PlaylistQueue, len(m.playlistQueue))
	for i, pl := range m.playlistQueue {
		out[i] = clonePlaylistQueue(*pl)
	}
	return out
}

func (m *Manager) snapshotPlaylistHistoryLocked() []models.PlaylistHistoryItem {
	out := make([]models.PlaylistHistoryItem, len(m.playlistHistory))
	for i, h := range m.playlistHistory {
		out[i] = clonePlaylistHistoryItem(h)
	}
	return out
}

func (m *Manager) emitPlaylistQueue(items []models.PlaylistQueue) {
	if m.onPlaylistQueueChange != nil {
		m.onPlaylistQueueChange(items)
	}
}

func (m *Manager) emitPlaylistHistory(items []models.PlaylistHistoryItem) {
	if m.onPlaylistHistoryChange != nil {
		m.onPlaylistHistoryChange(items)
	}
}

func clonePlaylistQueue(pl models.PlaylistQueue) models.PlaylistQueue {
	itemsCopy := make([]models.PlaylistQueueItem, len(pl.Items))
	copy(itemsCopy, pl.Items)
	pl.Items = itemsCopy
	return pl
}

func clonePlaylistHistoryItem(h models.PlaylistHistoryItem) models.PlaylistHistoryItem {
	itemsCopy := make([]models.PlaylistQueueItem, len(h.Items))
	copy(itemsCopy, h.Items)
	h.Items = itemsCopy
	return h
}
