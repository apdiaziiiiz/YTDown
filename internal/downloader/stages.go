package downloader

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"YoutubeDownloader/internal/models"
)

var (
	formatInfoRe        = regexp.MustCompile(`Downloading \d+ format\(s\):\s*(.+)$`)
	alreadyDownloadedRe = regexp.MustCompile(`^\[download\]\s+(.+?)\s+has already been downloaded`)
)

type stageTracker struct {
	mu              sync.Mutex
	mode            string
	separateStreams bool
	formatDetected  bool
	stages          []models.DownloadStage
	overallProgress float64
	currentStage    string
	failedStage     string
	speed           string
	eta             string
	statusText      string
	isProcessing    bool
}

func newStageTracker(mode string) *stageTracker {
	if mode != "audio" {
		mode = "video"
	}
	var stages []models.DownloadStage
	if mode == "audio" {
		stages = []models.DownloadStage{
			{Key: "audio", Name: "Downloading Audio", Status: "pending"},
			{Key: "extract", Name: "Extracting Audio", Status: "pending"},
			{Key: "finalize", Name: "Finalizing", Status: "pending"},
		}
	} else {
		stages = []models.DownloadStage{
			{Key: "video", Name: "Downloading Video", Status: "pending"},
			{Key: "audio", Name: "Downloading Audio", Status: "pending"},
			{Key: "merge", Name: "Merging", Status: "pending"},
			{Key: "finalize", Name: "Finalizing", Status: "pending"},
		}
	}

	return &stageTracker{
		mode:            mode,
		separateStreams: mode == "video",
		stages:          stages,
		currentStage:    stages[0].Name,
	}
}

func (st *stageTracker) snapshot() (stages []models.DownloadStage, currentStage string, overall float64, speed string, eta string, statusText string, isProcessing bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]models.DownloadStage, len(st.stages))
	copy(out, st.stages)
	return out, st.currentStage, st.overallProgress, st.speed, st.eta, st.statusText, st.isProcessing
}

func (st *stageTracker) handleFormatInfo(line string) bool {
	matches := formatInfoRe.FindStringSubmatch(line)
	if len(matches) < 2 {
		return false
	}
	spec := strings.TrimSpace(matches[1])
	st.mu.Lock()
	defer st.mu.Unlock()

	st.formatDetected = true
	if st.mode == "video" {
		if strings.Contains(spec, "+") {
			st.separateStreams = true
		} else {
			st.separateStreams = false
			st.markSkippedLocked("audio")
			st.markSkippedLocked("merge")
		}
	}
	return true
}

func (st *stageTracker) handleDestination(dest string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.mode == "audio" {
		st.activateLocked("audio")
		st.currentStage = "Downloading Audio"
		st.statusText = "Downloading Audio"
		st.recomputeOverallLocked()
		return true
	}

	if !st.separateStreams {
		st.activateLocked("video")
		st.currentStage = "Downloading Video"
		st.statusText = "Downloading Video"
		st.recomputeOverallLocked()
		return true
	}

	// Separate streams in video mode:
	// If video hasn't started yet and this isn't an audio-only extension, start video;
	// if video is already active/completed, complete video and start audio.
	vid := st.findLocked("video")
	if vid != nil && vid.Status == "pending" && !isAudioOnlyExt(dest) {
		st.activateLocked("video")
		st.currentStage = "Downloading Video"
		st.statusText = "Downloading Video"
	} else {
		if vid != nil && vid.Status == "active" {
			vid.Status = "completed"
			vid.Progress = 100
		}
		st.activateLocked("audio")
		st.currentStage = "Downloading Audio"
		st.statusText = "Downloading Audio"
	}
	st.recomputeOverallLocked()
	return true
}

func (st *stageTracker) handleAlreadyDownloaded(line string) (string, bool) {
	matches := alreadyDownloadedRe.FindStringSubmatch(line)
	if len(matches) < 2 {
		return "", false
	}
	path := strings.TrimSpace(matches[1])

	st.mu.Lock()
	defer st.mu.Unlock()

	if st.mode == "audio" {
		if aud := st.findLocked("audio"); aud != nil {
			aud.Status = "completed"
			aud.Progress = 100
		}
	} else {
		vid := st.findLocked("video")
		if vid != nil && (vid.Status == "active" || vid.Status == "pending") && !isAudioOnlyExt(path) {
			vid.Status = "completed"
			vid.Progress = 100
		} else if aud := st.findLocked("audio"); aud != nil && aud.Status != "skipped" {
			aud.Status = "completed"
			aud.Progress = 100
		}
	}
	st.recomputeOverallLocked()
	return path, true
}

func (st *stageTracker) handleProgress(pct float64, speed, eta string) {
	st.mu.Lock()
	defer st.mu.Unlock()

	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}

	active := st.activeStageLocked()
	if active == nil {
		// Activate the first pending download stage if Destination wasn't matched yet.
		for i := range st.stages {
			if st.stages[i].Status == "pending" && (st.stages[i].Key == "video" || st.stages[i].Key == "audio") {
				st.stages[i].Status = "active"
				active = &st.stages[i]
				break
			}
		}
	}
	if active != nil {
		active.Progress = pct
		st.currentStage = active.Name
		st.statusText = active.Name
		if pct >= 100 {
			active.Status = "completed"
		}
	}
	if speed != "" {
		st.speed = speed
	}
	if eta != "" {
		st.eta = eta
	}
	st.recomputeOverallLocked()
}

func (st *stageTracker) handleProcessing(kind, statusText string) {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.isProcessing = true
	st.speed = ""
	st.eta = ""
	st.statusText = statusText

	for i := range st.stages {
		if st.stages[i].Key == "video" || st.stages[i].Key == "audio" {
			if st.stages[i].Status == "active" || st.stages[i].Status == "pending" {
				st.stages[i].Status = "completed"
				st.stages[i].Progress = 100
			}
		}
	}

	if kind == "extract" {
		st.activateLocked("extract")
		if ext := st.findLocked("extract"); ext != nil {
			ext.Progress = 50
			st.currentStage = ext.Name
		}
	} else {
		st.activateLocked("merge")
		if mrg := st.findLocked("merge"); mrg != nil {
			mrg.Progress = 50
			st.currentStage = mrg.Name
		}
	}
	st.recomputeOverallLocked()
}

func (st *stageTracker) beginFinalize() {
	st.mu.Lock()
	defer st.mu.Unlock()

	st.isProcessing = true
	st.speed = ""
	st.eta = ""
	for i := range st.stages {
		if st.stages[i].Key != "finalize" {
			if st.stages[i].Status == "active" {
				st.stages[i].Status = "completed"
				st.stages[i].Progress = 100
			} else if st.stages[i].Status == "pending" {
				st.stages[i].Status = "skipped"
			}
		}
	}
	st.activateLocked("finalize")
	if fin := st.findLocked("finalize"); fin != nil {
		fin.Progress = 50
		st.currentStage = fin.Name
		st.statusText = "Finalizing file..."
	}
	st.recomputeOverallLocked()
}

func (st *stageTracker) completeFinalize() {
	st.mu.Lock()
	defer st.mu.Unlock()

	for i := range st.stages {
		if st.stages[i].Status != "skipped" {
			st.stages[i].Status = "completed"
			st.stages[i].Progress = 100
		}
	}
	st.isProcessing = false
	st.speed = ""
	st.eta = ""
	st.currentStage = "Completed"
	st.statusText = "Completed"
	st.overallProgress = 100
}

func (st *stageTracker) failCurrentStage(errMsg string) string {
	st.mu.Lock()
	defer st.mu.Unlock()

	target := st.activeStageLocked()
	if target == nil {
		for i := range st.stages {
			if st.stages[i].Status == "pending" {
				target = &st.stages[i]
				break
			}
		}
	}
	if target != nil {
		target.Status = "failed"
		target.Error = errMsg
		st.failedStage = target.Name
		st.currentStage = target.Name
		return target.Name
	}
	return ""
}

func (st *stageTracker) findLocked(key string) *models.DownloadStage {
	for i := range st.stages {
		if st.stages[i].Key == key {
			return &st.stages[i]
		}
	}
	return nil
}

func (st *stageTracker) activeStageLocked() *models.DownloadStage {
	for i := range st.stages {
		if st.stages[i].Status == "active" {
			return &st.stages[i]
		}
	}
	return nil
}

func (st *stageTracker) activateLocked(key string) {
	for i := range st.stages {
		if st.stages[i].Key == key {
			if st.stages[i].Status != "completed" {
				st.stages[i].Status = "active"
			}
			return
		}
	}
}

func (st *stageTracker) markSkippedLocked(key string) {
	if s := st.findLocked(key); s != nil && s.Status == "pending" {
		s.Status = "skipped"
		s.Progress = 0
	}
}

func (st *stageTracker) recomputeOverallLocked() {
	if st.mode == "audio" {
		aud := stagePct(st.findLocked("audio"))
		ext := stagePct(st.findLocked("extract"))
		fin := stagePct(st.findLocked("finalize"))
		st.overallProgress = aud*0.88 + ext*0.08 + fin*0.04
		return
	}

	if !st.separateStreams {
		vid := stagePct(st.findLocked("video"))
		fin := stagePct(st.findLocked("finalize"))
		st.overallProgress = vid*0.95 + fin*0.05
		return
	}

	vid := stagePct(st.findLocked("video"))
	aud := stagePct(st.findLocked("audio"))
	mrg := stagePct(st.findLocked("merge"))
	fin := stagePct(st.findLocked("finalize"))
	st.overallProgress = vid*0.60 + aud*0.30 + mrg*0.06 + fin*0.04
}

func stagePct(s *models.DownloadStage) float64 {
	if s == nil || s.Status == "skipped" {
		return 0
	}
	if s.Status == "completed" {
		return 100
	}
	return s.Progress
}

func isAudioOnlyExt(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".m4a", ".mp3", ".opus", ".ogg", ".aac", ".wav", ".flac":
		return true
	default:
		return false
	}
}

func parseStageLine(tracker *stageTracker, line string, onDest func(string), onMerge func(string), onExtract func(string), onUpdate func()) bool {
	if tracker.handleFormatInfo(line) {
		onUpdate()
		return true
	}

	if matches := progressRe.FindStringSubmatch(line); len(matches) >= 2 {
		pct, _ := strconv.ParseFloat(matches[1], 64)
		speed := ""
		eta := ""
		if len(matches) >= 3 {
			speed = matches[2]
		}
		if len(matches) >= 4 {
			eta = matches[3]
		}
		tracker.handleProgress(pct, speed, eta)
		onUpdate()
		return true
	}

	if matches := destRe.FindStringSubmatch(line); len(matches) >= 2 {
		dest := strings.TrimSpace(matches[1])
		onDest(dest)
		tracker.handleDestination(dest)
		onUpdate()
		return true
	}

	if path, ok := tracker.handleAlreadyDownloaded(line); ok {
		onDest(path)
		onUpdate()
		return true
	}

	if matches := mergerRe.FindStringSubmatch(line); len(matches) >= 2 {
		mergedPath := strings.TrimSpace(matches[1])
		onMerge(mergedPath)
		tracker.handleProcessing("merge", "Merging video and audio...")
		onUpdate()
		return true
	}

	if matches := extractRe.FindStringSubmatch(line); len(matches) >= 2 {
		extPath := strings.TrimSpace(matches[1])
		onExtract(extPath)
		tracker.handleProcessing("extract", "Extracting audio with FFmpeg...")
		onUpdate()
		return true
	}

	if strings.HasPrefix(line, "[ExtractAudio]") || strings.HasPrefix(line, "[VideoConvertor]") {
		tracker.handleProcessing("extract", "Processing audio with FFmpeg...")
		onUpdate()
		return true
	}

	if strings.HasPrefix(line, "[Merger]") {
		tracker.handleProcessing("merge", "Merging video and audio...")
		onUpdate()
		return true
	}

	return false
}
