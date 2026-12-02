package tools

import (
	"context"
	"testing"
)

func TestParseFfmpegVersion(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"ffmpeg version 7.1-essentials_build-www.gyan.dev Copyright (c) 2000-2024", "7.1"},
		{"ffmpeg version N-125875-g5d4d3bdc61 Copyright (c) 2000-2026 the FFmpeg developers", "N-125875-g5d4d3bdc61"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := parseFfmpegVersion(tc.input); got != tc.want {
			t.Errorf("parseFfmpegVersion(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestDetectMissingCustomPath(t *testing.T) {
	ctx := context.Background()
	info := DetectYtDlp(ctx, `C:\nonexistent\path\yt-dlp.exe`)
	if info.Available {
		t.Fatalf("expected Available=false for nonexistent path, got %+v", info)
	}
	if info.Error == "" {
		t.Fatalf("expected non-empty error for nonexistent path")
	}
}
