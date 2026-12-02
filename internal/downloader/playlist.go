package downloader

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"YoutubeDownloader/internal/models"
	"YoutubeDownloader/internal/tools"
)

type ytDlpThumb struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type ytDlpPlaylistEntry struct {
	ID           string       `json:"id"`
	Title        string       `json:"title"`
	URL          string       `json:"url"`
	WebpageURL   string       `json:"webpage_url"`
	Uploader     string       `json:"uploader"`
	Channel      string       `json:"channel"`
	Duration     float64      `json:"duration"`
	Thumbnail    string       `json:"thumbnail"`
	Thumbnails   []ytDlpThumb `json:"thumbnails"`
	Availability string       `json:"availability"`
}

type ytDlpPlaylistJSON struct {
	Type         string               `json:"_type"`
	ID           string               `json:"id"`
	Title        string               `json:"title"`
	Uploader     string               `json:"uploader"`
	Channel      string               `json:"channel"`
	WebpageURL   string               `json:"webpage_url"`
	Thumbnail    string               `json:"thumbnail"`
	Thumbnails   []ytDlpThumb         `json:"thumbnails"`
	Availability string               `json:"availability"`
	Entries      []ytDlpPlaylistEntry `json:"entries"`
}

// IsPlaylistURL reports whether rawURL points to a playlist (e.g. contains a list= parameter or /playlist path).
func IsPlaylistURL(rawURL string) bool {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return false
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil {
		return false
	}
	q := parsed.Query()
	if listID := strings.TrimSpace(q.Get("list")); listID != "" {
		return true
	}
	lowerPath := strings.ToLower(parsed.Path)
	return strings.Contains(lowerPath, "/playlist")
}

// ExtractPlaylistID extracts the playlist ID (such as YouTube's list= parameter) from a URL.
func ExtractPlaylistID(rawURL string) string {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(parsed.Query().Get("list"))
}

// SanitizeFilename removes or replaces characters that are invalid in folder/file names on Windows, macOS, and Linux.
func SanitizeFilename(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "Playlist"
	}
	var b strings.Builder
	for _, r := range trimmed {
		if unicode.IsControl(r) || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteRune('_')
		} else {
			b.WriteRune(r)
		}
	}
	cleaned := strings.TrimSpace(b.String())
	cleaned = strings.TrimRight(cleaned, ". ")
	if cleaned == "" {
		return "Playlist"
	}
	return cleaned
}

// AnalyzeLink automatically detects whether rawURL is a single video or a playlist and extracts its metadata.
func AnalyzeLink(ctx context.Context, ytDlpPath, rawURL string) (models.AnalyzeResult, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return models.AnalyzeResult{}, errors.New("please enter a video or playlist URL")
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return models.AnalyzeResult{}, errors.New("URL must start with http:// or https://")
	}

	if IsPlaylistURL(trimmed) {
		pl, err := AnalyzePlaylist(ctx, ytDlpPath, trimmed)
		if err != nil {
			// If it was a watch?v=...&list=... URL and yt-dlp says it's not a playlist, fall back to single video
			if !strings.Contains(strings.ToLower(trimmed), "/playlist") && errors.Is(err, errNotAPlaylist) {
				vid, vidErr := AnalyzeURL(ctx, ytDlpPath, trimmed)
				if vidErr != nil {
					return models.AnalyzeResult{}, vidErr
				}
				return models.AnalyzeResult{Type: "video", Video: &vid}, nil
			}
			return models.AnalyzeResult{}, err
		}
		return models.AnalyzeResult{Type: "playlist", Playlist: &pl}, nil
	}

	vid, err := AnalyzeURL(ctx, ytDlpPath, trimmed)
	if err != nil {
		return models.AnalyzeResult{}, err
	}
	return models.AnalyzeResult{Type: "video", Video: &vid}, nil
}

var errNotAPlaylist = errors.New("not a playlist")

// AnalyzePlaylist extracts playlist metadata and flat video entries using yt-dlp.
func AnalyzePlaylist(ctx context.Context, ytDlpPath, rawURL string) (models.PlaylistInfo, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return models.PlaylistInfo{}, errors.New("please enter a playlist URL")
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		return models.PlaylistInfo{}, errors.New("URL must start with http:// or https://")
	}

	resolvedYtDlp, err := tools.ResolveYtDlpPath(ytDlpPath)
	if err != nil {
		return models.PlaylistInfo{}, fmt.Errorf("yt-dlp is not available: %v", err)
	}

	runCtx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	cmd := exec.CommandContext(runCtx, resolvedYtDlp,
		"--flat-playlist",
		"--dump-single-json",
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
		return models.PlaylistInfo{}, fmt.Errorf("%s", HumanizeError(errMsg))
	}

	return parsePlaylistJSON(stdout.Bytes(), trimmed)
}

func parsePlaylistJSON(data []byte, rawURL string) (models.PlaylistInfo, error) {
	var parsed ytDlpPlaylistJSON
	if err := json.Unmarshal(data, &parsed); err != nil {
		return models.PlaylistInfo{}, fmt.Errorf("failed to parse playlist metadata: %w", err)
	}

	if parsed.Type != "playlist" && len(parsed.Entries) == 0 {
		return models.PlaylistInfo{}, errNotAPlaylist
	}

	if len(parsed.Entries) == 0 {
		return models.PlaylistInfo{}, errors.New("This playlist is empty or has no videos.")
	}

	plID := parsed.ID
	if plID == "" {
		plID = ExtractPlaylistID(rawURL)
	}

	plTitle := strings.TrimSpace(parsed.Title)
	if plTitle == "" {
		plTitle = "Untitled Playlist"
	}

	plChannel := strings.TrimSpace(parsed.Channel)
	if plChannel == "" {
		plChannel = strings.TrimSpace(parsed.Uploader)
	}
	if plChannel == "" {
		plChannel = "YouTube Playlist"
	}

	plThumb := pickThumbnail(parsed.Thumbnail, parsed.Thumbnails, "")

	entries := make([]models.PlaylistEntry, 0, len(parsed.Entries))
	for i, e := range parsed.Entries {
		idx := i + 1
		title := strings.TrimSpace(e.Title)
		status, available := classifyEntryStatus(title, e.ID, e.URL, e.Availability)

		if title == "" {
			if available {
				title = fmt.Sprintf("Video %d", idx)
			} else {
				title = "Unavailable video"
			}
		}

		videoURL := strings.TrimSpace(e.WebpageURL)
		if videoURL == "" {
			videoURL = strings.TrimSpace(e.URL)
		}
		if videoURL == "" && e.ID != "" {
			videoURL = "https://www.youtube.com/watch?v=" + e.ID
		} else if videoURL != "" && !strings.HasPrefix(videoURL, "http") && e.ID != "" {
			videoURL = "https://www.youtube.com/watch?v=" + e.ID
		}

		thumb := pickThumbnail(e.Thumbnail, e.Thumbnails, e.ID)
		if plThumb == "" && thumb != "" && available {
			plThumb = thumb
		}

		ch := strings.TrimSpace(e.Channel)
		if ch == "" {
			ch = strings.TrimSpace(e.Uploader)
		}

		dur := "--:--"
		if e.Duration > 0 {
			dur = formatDuration(int(e.Duration))
		}

		entries = append(entries, models.PlaylistEntry{
			Index:     idx,
			ID:        e.ID,
			Title:     title,
			URL:       videoURL,
			Channel:   ch,
			Duration:  dur,
			Thumbnail: thumb,
			Status:    status,
			Available: available,
		})
	}

	return models.PlaylistInfo{
		ID:          plID,
		URL:         rawURL,
		Title:       plTitle,
		Channel:     plChannel,
		Thumbnail:   plThumb,
		TotalVideos: len(entries),
		Entries:     entries,
	}, nil
}

func classifyEntryStatus(title, id, rawURL, availability string) (string, bool) {
	lowerTitle := strings.ToLower(strings.TrimSpace(title))
	lowerAvail := strings.ToLower(strings.TrimSpace(availability))

	switch {
	case lowerTitle == "[private video]" || lowerAvail == "private":
		return "private", false
	case lowerTitle == "[deleted video]" || lowerAvail == "deleted":
		return "deleted", false
	case lowerTitle == "[unavailable video]" || lowerAvail == "unavailable" || lowerAvail == "needs_auth":
		return "unavailable", false
	case id == "" && rawURL == "":
		return "unavailable", false
	default:
		return "available", true
	}
}

func pickThumbnail(direct string, list []ytDlpThumb, videoID string) string {
	if strings.TrimSpace(direct) != "" {
		return strings.TrimSpace(direct)
	}
	bestURL := ""
	bestWidth := -1
	for _, t := range list {
		if strings.TrimSpace(t.URL) == "" {
			continue
		}
		if t.Width >= bestWidth {
			bestWidth = t.Width
			bestURL = strings.TrimSpace(t.URL)
		}
	}
	if bestURL != "" {
		return bestURL
	}
	if videoID != "" {
		return fmt.Sprintf("https://i.ytimg.com/vi/%s/mqdefault.jpg", videoID)
	}
	return ""
}
