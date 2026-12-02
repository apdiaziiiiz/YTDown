package main

import "testing"

func TestExtractSupportedVideoURL(t *testing.T) {
	valid := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"  https://youtu.be/dQw4w9WgXcQ  ",
		"https://vimeo.com/123456",
		"https://www.tiktok.com/@user/video/12345",
	}
	for _, u := range valid {
		if got := extractSupportedVideoURL(u); got == "" {
			t.Errorf("expected supported URL for %q, got empty", u)
		}
	}

	invalid := []string{
		"",
		"not a url",
		"https://example.com/page",
		"https://www.youtube.com/watch?v=1 extra text",
		"ftp://youtube.com/watch?v=1",
	}
	for _, u := range invalid {
		if got := extractSupportedVideoURL(u); got != "" {
			t.Errorf("expected empty for %q, got %q", u, got)
		}
	}
}
