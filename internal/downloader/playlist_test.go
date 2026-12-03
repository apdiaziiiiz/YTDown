package downloader

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"YoutubeDownloader/internal/config"
	"YoutubeDownloader/internal/models"
)

func TestIsPlaylistURLAndExtractID(t *testing.T) {
	tests := []struct {
		url      string
		isPl     bool
		expectID string
	}{
		{"https://www.youtube.com/playlist?list=PL12345", true, "PL12345"},
		{"https://www.youtube.com/watch?v=abc123&list=PLxyz", true, "PLxyz"},
		{"https://www.youtube.com/watch?v=abc123", false, ""},
		{"https://youtu.be/abc123", false, ""},
		{"", false, ""},
	}

	for _, tc := range tests {
		if got := IsPlaylistURL(tc.url); got != tc.isPl {
			t.Errorf("IsPlaylistURL(%q) = %v, want %v", tc.url, got, tc.isPl)
		}
		if gotID := ExtractPlaylistID(tc.url); gotID != tc.expectID {
			t.Errorf("ExtractPlaylistID(%q) = %q, want %q", tc.url, gotID, tc.expectID)
		}
	}
}

func TestSanitizeFilename(t *testing.T) {
	if got := SanitizeFilename(`My: "Awesome" Playlist?<>|*. `); got != "My_ _Awesome_ Playlist_____" {
		t.Fatalf("unexpected SanitizeFilename: %q", got)
	}
	if got := SanitizeFilename("   ...  "); got != "Playlist" {
		t.Fatalf("expected fallback 'Playlist', got %q", got)
	}
}

func TestParsePlaylistJSON(t *testing.T) {
	raw := `{
		"_type": "playlist",
		"id": "PLtest",
		"title": "Go Tutorials",
		"channel": "Tech Channel",
		"entries": [
			{"id": "v1", "title": "Intro", "duration": 125},
			{"id": "v2", "title": "[Private video]", "availability": "private"},
			{"id": "v3", "title": "[Deleted video]"}
		]
	}`
	info, err := parsePlaylistJSON([]byte(raw), "https://www.youtube.com/playlist?list=PLtest")
	if err != nil {
		t.Fatalf("parsePlaylistJSON failed: %v", err)
	}
	if info.Title != "Go Tutorials" || info.TotalVideos != 3 {
		t.Fatalf("unexpected playlist info: %+v", info)
	}
	if !info.Entries[0].Available || info.Entries[0].Index != 1 || info.Entries[0].Duration != "2:05" {
		t.Fatalf("unexpected entry 0: %+v", info.Entries[0])
	}
	if info.Entries[1].Available || info.Entries[1].Status != "private" {
		t.Fatalf("unexpected entry 1: %+v", info.Entries[1])
	}
	if info.Entries[2].Available || info.Entries[2].Status != "deleted" {
		t.Fatalf("unexpected entry 2: %+v", info.Entries[2])
	}

	// Empty playlist
	emptyRaw := `{"_type": "playlist", "id": "PLempty", "title": "Empty", "entries": []}`
	if _, err := parsePlaylistJSON([]byte(emptyRaw), "https://www.youtube.com/playlist?list=PLempty"); err == nil {
		t.Fatal("expected error for empty playlist, got nil")
	}
}

func TestBuildYtDlpArgsPlaylistIndex(t *testing.T) {
	item := &models.QueueItem{
		ID:            "q1",
		Title:         "First Video",
		URL:           "https://www.youtube.com/watch?v=v1",
		Mode:          "video",
		Quality:       "1080p",
		Format:        "MP4",
		SaveDir:       filepath.Join("C:", "Downloads", "My Playlist"),
		PlaylistIndex: 1,
	}
	args := buildYtDlpArgs(item, models.ToolInfo{})
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "%(title)s-1.%(ext)s") {
		t.Fatalf("expected indexed output template, got: %s", joined)
	}
	if !strings.Contains(joined, "--no-overwrites") {
		t.Fatalf("expected --no-overwrites flag, got: %s", joined)
	}
}

func TestFindExistingPlaylistFile(t *testing.T) {
	dir := t.TempDir()
	// .part file should be ignored
	partFile := filepath.Join(dir, "First Video-1.mp4.part")
	if err := os.WriteFile(partFile, []byte("partial"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := findExistingPlaylistFile(dir, 1); ok {
		t.Fatal("expected .part file to be ignored")
	}

	// Completed file should be detected
	doneFile := filepath.Join(dir, "First Video-1.mp4")
	if err := os.WriteFile(doneFile, []byte("video-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	gotPath, ok := findExistingPlaylistFile(dir, 1)
	if !ok || gotPath != doneFile {
		t.Fatalf("expected %q, got (%q, %v)", doneFile, gotPath, ok)
	}
}

func TestPlaylistQueueDuplicateReorderAndRestore(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("APPDATA", tmpDir)
	t.Setenv("XDG_CONFIG_HOME", tmpDir)

	cfgMgr, err := config.NewManager()
	if err != nil {
		t.Fatal(err)
	}
	mgr := &Manager{
		ctx:                 context.Background(),
		cfgMgr:              cfgMgr,
		cancels:             make(map[string]context.CancelFunc),
		doneChans:           make(map[string]chan struct{}),
		destPaths:           make(map[string]string),
		lastEmit:            make(map[string]time.Time),
		plLastEmit:          make(map[string]time.Time),
		historyPath:         filepath.Join(tmpDir, "history.json"),
		playlistQueuePath:   filepath.Join(tmpDir, "playlist_queue.json"),
		playlistHistoryPath: filepath.Join(tmpDir, "playlist_history.json"),
	}

	// Pre-populate a paused playlist and a waiting playlist to test duplicate prevention, reordering, and persistence
	pl1, err := mgr.EnqueuePlaylist(models.PlaylistDownloadRequest{
		PlaylistID: "PL1",
		URL:        "https://www.youtube.com/playlist?list=PL1",
		Title:      "Playlist: One",
		Mode:       "video",
		Quality:    "720p",
		Format:     "MP4",
		SaveDir:    tmpDir,
		Entries: []models.PlaylistEntry{
			{Index: 1, ID: "v1", Title: "Unavailable", Available: false, Status: "private"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected enqueue error: %v", err)
	}
	if pl1.SaveDir != filepath.Join(tmpDir, "Playlist_ One") {
		t.Fatalf("unexpected sanitized playlist SaveDir: %q", pl1.SaveDir)
	}

	// Enqueue two paused playlists directly to test duplicate rejection and MovePlaylistQueueItem
	mgr.mu.Lock()
	mgr.playlistQueue = []*models.PlaylistQueue{
		{
			ID:         "pl-a",
			PlaylistID: "PLA",
			URL:        "https://www.youtube.com/playlist?list=PLA",
			Title:      "A",
			Status:     "paused",
			Items: []models.PlaylistQueueItem{
				{ID: "i-a1", PlaylistID: "pl-a", Index: 1, Title: "V1", Status: "downloading"},
			},
		},
		{
			ID:         "pl-b",
			PlaylistID: "PLB",
			URL:        "https://www.youtube.com/playlist?list=PLB",
			Title:      "B",
			Status:     "waiting",
		},
	}
	mgr.savePlaylistQueueLocked()
	mgr.mu.Unlock()

	// Duplicate playlist should be rejected
	_, dupErr := mgr.EnqueuePlaylist(models.PlaylistDownloadRequest{
		PlaylistID: "PLA",
		URL:        "https://www.youtube.com/playlist?list=PLA",
		Title:      "A",
		Entries:    []models.PlaylistEntry{{Index: 1, ID: "v1", Title: "V1", URL: "https://youtube.com/watch?v=v1", Available: true}},
	})
	if dupErr == nil {
		t.Fatal("expected duplicate playlist error, got nil")
	}

	// Move down
	mgr.MovePlaylistQueueItem("pl-a", "down")
	q := mgr.GetPlaylistQueue()
	if len(q) != 2 || q[0].ID != "pl-b" || q[1].ID != "pl-a" {
		t.Fatalf("unexpected order after move down: %+v", q)
	}

	// Restore on restart should mark downloading item as paused
	mgr2 := &Manager{
		ctx:                 context.Background(),
		cfgMgr:              cfgMgr,
		playlistQueuePath:   filepath.Join(tmpDir, "playlist_queue.json"),
		playlistHistoryPath: filepath.Join(tmpDir, "playlist_history.json"),
	}
	mgr2.loadPlaylistState()
	restored := mgr2.GetPlaylistQueue()
	if len(restored) != 2 {
		t.Fatalf("expected 2 restored playlists, got %d", len(restored))
	}
	if restored[1].Items[0].Status != "paused" {
		t.Fatalf("expected restored downloading item to be paused, got %q", restored[1].Items[0].Status)
	}
}
