package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"YoutubeDownloader/internal/models"
)

const (
	appDirName     = "VideoDownloader"
	configFileName = "config.json"
)

// Manager handles thread-safe loading, updating, and persistence of AppConfig.
type Manager struct {
	mu         sync.RWMutex
	configPath string
	cfg        models.AppConfig
}

// DefaultConfig returns sensible default application settings for the current OS.
func DefaultConfig() models.AppConfig {
	homeDir, err := os.UserHomeDir()
	downloadDir := filepath.Join(".", "Downloads")
	if err == nil && homeDir != "" {
		downloadDir = filepath.Join(homeDir, "Downloads")
	}

	return models.AppConfig{
		DownloadDir:            downloadDir,
		DefaultMode:            "video",
		DefaultQuality:         "Best available",
		DefaultVideoFormat:     "MP4",
		DefaultAudioFormat:     "MP3",
		MaxConcurrentDownloads: 2,
		Theme:                  "light",
		YtDlpPath:              "",
		FfmpegPath:             "",
		CheckClipboard:         true,
		HistoryRetention:       7,
	}
}

// NewManager initializes a config Manager and loads or creates the config file.
func NewManager() (*Manager, error) {
	configBase, err := os.UserConfigDir()
	if err != nil || configBase == "" {
		configBase = "."
	}

	cfgPath := filepath.Join(configBase, appDirName, configFileName)
	m := &Manager{
		configPath: cfgPath,
		cfg:        DefaultConfig(),
	}

	if err := m.Load(); err != nil {
		return m, err
	}
	return m, nil
}

// ConfigPath returns the filesystem path where the config JSON is stored.
func (m *Manager) ConfigPath() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.configPath
}

// Get returns a copy of the current configuration.
func (m *Manager) Get() models.AppConfig {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.cfg
}

// Load reads configuration from disk, applying defaults for any missing fields.
func (m *Manager) Load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	defaults := DefaultConfig()
	data, err := os.ReadFile(m.configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			m.cfg = defaults
			return m.saveLocked(m.cfg)
		}
		return err
	}

	loaded := defaults
	if err := json.Unmarshal(data, &loaded); err != nil {
		return err
	}

	m.cfg = normalize(loaded, defaults)
	return nil
}

// Save validates, normalizes, and persists the provided configuration to disk.
func (m *Manager) Save(cfg models.AppConfig) (models.AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	normalized := normalize(cfg, DefaultConfig())
	if err := m.saveLocked(normalized); err != nil {
		return m.cfg, err
	}
	m.cfg = normalized
	return m.cfg, nil
}

// Reset restores default configuration and persists it to disk.
func (m *Manager) Reset() (models.AppConfig, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	defaults := DefaultConfig()
	if err := m.saveLocked(defaults); err != nil {
		return m.cfg, err
	}
	m.cfg = defaults
	return m.cfg, nil
}

func (m *Manager) saveLocked(cfg models.AppConfig) error {
	dir := filepath.Dir(m.configPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.configPath, data, 0o644)
}

func normalize(cfg, defaults models.AppConfig) models.AppConfig {
	if cfg.DownloadDir == "" {
		cfg.DownloadDir = defaults.DownloadDir
	}
	if cfg.DefaultMode != "video" && cfg.DefaultMode != "audio" {
		cfg.DefaultMode = defaults.DefaultMode
	}
	if cfg.DefaultQuality == "" {
		cfg.DefaultQuality = defaults.DefaultQuality
	}
	if cfg.DefaultVideoFormat == "" {
		cfg.DefaultVideoFormat = defaults.DefaultVideoFormat
	}
	if cfg.DefaultAudioFormat == "" {
		cfg.DefaultAudioFormat = defaults.DefaultAudioFormat
	}
	if cfg.MaxConcurrentDownloads < 1 {
		cfg.MaxConcurrentDownloads = 1
	} else if cfg.MaxConcurrentDownloads > 5 {
		cfg.MaxConcurrentDownloads = 5
	}
	if cfg.Theme != "light" && cfg.Theme != "dark" {
		cfg.Theme = defaults.Theme
	}
	// HistoryRetention: 0=session, 1-7 days, -1=never
	if cfg.HistoryRetention < -1 || cfg.HistoryRetention > 7 {
		cfg.HistoryRetention = defaults.HistoryRetention
	}
	return cfg
}
