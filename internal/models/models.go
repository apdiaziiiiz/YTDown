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
	HistoryRetention       int    `json:"historyRetention"` // 0=session, 1-7 days, -1=never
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

// DownloadStage represents a single internal stage of a download task.
type DownloadStage struct {
	Key      string  `json:"key"`      // "video" | "audio" | "merge" | "extract" | "finalize"
	Name     string  `json:"name"`     // Human-readable stage label
	Status   string  `json:"status"`   // "pending" | "active" | "completed" | "skipped" | "failed"
	Progress float64 `json:"progress"` // 0..100 for this stage
	Error    string  `json:"error,omitempty"`
}

// QueueItem represents a single download job in the queue.
type QueueItem struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	URL           string          `json:"url"`
	Mode          string          `json:"mode"` // "video" | "audio"
	Quality       string          `json:"quality"`
	Format        string          `json:"format"`
	SaveDir       string          `json:"saveDir"`
	FilePath      string          `json:"filePath,omitempty"`
	PlaylistID    string          `json:"playlistId,omitempty"`
	PlaylistIndex int             `json:"playlistIndex,omitempty"`
	Status        string          `json:"status"` // "waiting" | "downloading" | "processing" | "paused" | "completed" | "failed" | "cancelled"
	Progress      float64         `json:"progress"`
	Speed         string          `json:"speed"`
	Eta           string          `json:"eta"`
	StatusText    string          `json:"statusText"`
	CurrentStage  string          `json:"currentStage,omitempty"`
	FailedStage   string          `json:"failedStage,omitempty"`
	Stages        []DownloadStage `json:"stages,omitempty"`
	Error         string          `json:"error,omitempty"`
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
	Title         string `json:"title"`
	URL           string `json:"url"`
	Mode          string `json:"mode"` // "video" | "audio"
	Quality       string `json:"quality"`
	Format        string `json:"format"`
	SaveDir       string `json:"saveDir"`
	PlaylistTitle string `json:"playlistTitle,omitempty"`
	PlaylistIndex int    `json:"playlistIndex,omitempty"`
}

// PlaylistEntry describes a single video item inside an analyzed playlist.
type PlaylistEntry struct {
	Index     int    `json:"index"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	Channel   string `json:"channel"`
	Duration  string `json:"duration"`
	Thumbnail string `json:"thumbnail"`
	Status    string `json:"status"` // "available" | "unavailable" | "private" | "deleted"
	Available bool   `json:"available"`
}

// PlaylistInfo represents metadata and entries retrieved for an analyzed playlist URL.
type PlaylistInfo struct {
	ID          string          `json:"id"`
	URL         string          `json:"url"`
	Title       string          `json:"title"`
	Channel     string          `json:"channel"`
	Thumbnail   string          `json:"thumbnail"`
	TotalVideos int             `json:"totalVideos"`
	Entries     []PlaylistEntry `json:"entries"`
}

// AnalyzeResult wraps either a single video or a playlist detected from a URL.
type AnalyzeResult struct {
	Type     string        `json:"type"` // "video" | "playlist"
	Video    *VideoInfo    `json:"video,omitempty"`
	Playlist *PlaylistInfo `json:"playlist,omitempty"`
}

// PlaylistDownloadRequest describes a request to enqueue selected or all playlist videos.
type PlaylistDownloadRequest struct {
	PlaylistID string          `json:"playlistId"`
	URL        string          `json:"url"`
	Title      string          `json:"title"`
	Thumbnail  string          `json:"thumbnail"`
	Mode       string          `json:"mode"` // "video" | "audio"
	Quality    string          `json:"quality"`
	Format     string          `json:"format"`
	SaveDir    string          `json:"saveDir"`
	Entries    []PlaylistEntry `json:"entries"`
}

// PlaylistQueueItem represents a single video download inside a queued playlist.
type PlaylistQueueItem struct {
	ID           string          `json:"id"`
	PlaylistID   string          `json:"playlistId"`
	Index        int             `json:"index"`
	VideoID      string          `json:"videoId"`
	Title        string          `json:"title"`
	URL          string          `json:"url"`
	Duration     string          `json:"duration"`
	Thumbnail    string          `json:"thumbnail"`
	Mode         string          `json:"mode"`
	Quality      string          `json:"quality"`
	Format       string          `json:"format"`
	SaveDir      string          `json:"saveDir"`
	FilePath     string          `json:"filePath,omitempty"`
	Status       string          `json:"status"` // "waiting" | "downloading" | "processing" | "paused" | "completed" | "failed" | "skipped" | "cancelled"
	Progress     float64         `json:"progress"`
	Speed        string          `json:"speed"`
	Eta          string          `json:"eta"`
	StatusText   string          `json:"statusText"`
	CurrentStage string          `json:"currentStage,omitempty"`
	FailedStage  string          `json:"failedStage,omitempty"`
	Stages       []DownloadStage `json:"stages,omitempty"`
	Error        string          `json:"error,omitempty"`
}

// PlaylistQueue represents a playlist job in the playlist queue.
type PlaylistQueue struct {
	ID              string              `json:"id"`
	PlaylistID      string              `json:"playlistId"`
	URL             string              `json:"url"`
	Title           string              `json:"title"`
	Thumbnail       string              `json:"thumbnail"`
	Mode            string              `json:"mode"`
	Quality         string              `json:"quality"`
	Format          string              `json:"format"`
	BaseSaveDir     string              `json:"baseSaveDir"`
	SaveDir         string              `json:"saveDir"`
	Status          string              `json:"status"` // "waiting" | "downloading" | "paused" | "completed" | "completed_with_errors" | "failed" | "cancelled"
	Progress        float64             `json:"progress"`
	TotalVideos     int                 `json:"totalVideos"`
	CompletedVideos int                 `json:"completedVideos"`
	FailedVideos    int                 `json:"failedVideos"`
	SkippedVideos   int                 `json:"skippedVideos"`
	Items           []PlaylistQueueItem `json:"items"`
	CreatedAt       string              `json:"createdAt"`
	Error           string              `json:"error,omitempty"`
}

// PlaylistHistoryItem represents a finished playlist download record in history.
type PlaylistHistoryItem struct {
	ID               string              `json:"id"`
	PlaylistID       string              `json:"playlistId"`
	Title            string              `json:"title"`
	URL              string              `json:"url"`
	Thumbnail        string              `json:"thumbnail"`
	Mode             string              `json:"mode"`
	Format           string              `json:"format"`
	Quality          string              `json:"quality"`
	SaveDir          string              `json:"saveDir"`
	Status           string              `json:"status"` // "completed" | "completed_with_errors" | "failed" | "cancelled"
	TotalVideos      int                 `json:"totalVideos"`
	DownloadedVideos int                 `json:"downloadedVideos"`
	FailedVideos     int                 `json:"failedVideos"`
	SkippedVideos    int                 `json:"skippedVideos"`
	Items            []PlaylistQueueItem `json:"items"`
	CreatedAt        string              `json:"createdAt"`
	Error            string              `json:"error,omitempty"`
}
