package models

// AppConfig holds the persisted user preferences and application configuration.
type AppConfig struct {
	DownloadDir            string `json:"downloadDir"`
	DefaultMode            string `json:"defaultMode"` // "video" | "audio"
	DefaultQuality         string `json:"defaultQuality"`
	DefaultVideoFormat     string `json:"defaultVideoFormat"`
	DefaultAudioFormat     string `json:"defaultAudioFormat"`
	MaxConcurrentDownloads int    `json:"maxConcurrentDownloads"`
	Theme                  string `json:"theme"` // "light" | "dark"
	YtDlpPath              string `json:"ytDlpPath"`
	FfmpegPath             string `json:"ffmpegPath"`
	CheckClipboard         bool   `json:"checkClipboard"`
}

// ToolInfo describes the availability and version details of an external CLI tool.
type ToolInfo struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Version   string `json:"version"`
	Path      string `json:"path"`
	Error     string `json:"error,omitempty"`
}

// ToolsStatus aggregates the status of all required external dependencies.
type ToolsStatus struct {
	YtDlp  ToolInfo `json:"ytDlp"`
	Ffmpeg ToolInfo `json:"ffmpeg"`
}

// ToolUpdateInfo describes whether a newer upstream release of a tool is available.
type ToolUpdateInfo struct {
	Name            string `json:"name"`
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	UpdateAvailable bool   `json:"updateAvailable"`
	ReleaseURL      string `json:"releaseUrl"`
	Error           string `json:"error,omitempty"`
}

// VideoInfo represents metadata retrieved for an analyzed video URL.
type VideoInfo struct {
	ID               string   `json:"id"`
	URL              string   `json:"url"`
	Title            string   `json:"title"`
	Channel          string   `json:"channel"`
	Duration         string   `json:"duration"`
	Thumbnail        string   `json:"thumbnail"`
	Resolutions      []string `json:"resolutions"`
	HasAudioStreams  bool     `json:"hasAudioStreams"`
	SupportedFormats []string `json:"supportedFormats"`
}

// QueueItem represents a single download job in the queue.
type QueueItem struct {
	ID         string  `json:"id"`
	Title      string  `json:"title"`
	URL        string  `json:"url"`
	Mode       string  `json:"mode"` // "video" | "audio"
	Quality    string  `json:"quality"`
	Format     string  `json:"format"`
	SaveDir    string  `json:"saveDir"`
	Status     string  `json:"status"` // "waiting" | "downloading" | "processing" | "paused" | "completed" | "failed" | "cancelled"
	Progress   float64 `json:"progress"`
	Speed      string  `json:"speed"`
	Eta        string  `json:"eta"`
	StatusText string  `json:"statusText"`
	Error      string  `json:"error,omitempty"`
}

// HistoryItem represents a completed or failed download record.
type HistoryItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Mode      string `json:"mode"`
	Format    string `json:"format"`
	Quality   string `json:"quality"`
	FileSize  string `json:"fileSize"`
	FilePath  string `json:"filePath"`
	SaveDir   string `json:"saveDir"`
	Status    string `json:"status"` // "completed" | "failed"
	Error     string `json:"error,omitempty"`
	CreatedAt string `json:"createdAt"`
}

// DownloadRequest describes a new download job requested by the frontend.
type DownloadRequest struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Mode    string `json:"mode"` // "video" | "audio"
	Quality string `json:"quality"`
	Format  string `json:"format"`
	SaveDir string `json:"saveDir"`
}
