package main

import "testing"

func TestYtdlpAssetName(t *testing.T) {
	tests := []struct {
		goos, goarch string
		isMusl       bool
		want         string
	}{
		{"linux", "amd64", false, "yt-dlp_linux"},
		{"linux", "arm64", false, "yt-dlp_linux_aarch64"},
		{"linux", "amd64", true, "yt-dlp_musllinux"},
		{"linux", "arm64", true, "yt-dlp_musllinux_aarch64"},
		{"linux", "arm", false, "yt-dlp"},
		{"darwin", "arm64", false, "yt-dlp_macos"},
		{"freebsd", "amd64", false, "yt-dlp"},
	}
	for _, tt := range tests {
		if got := ytdlpAssetName(tt.goos, tt.goarch, tt.isMusl); got != tt.want {
			t.Errorf("ytdlpAssetName(%q, %q, %v) = %q, want %q", tt.goos, tt.goarch, tt.isMusl, got, tt.want)
		}
	}
}

func TestYtdlpPickAssetURL(t *testing.T) {
	assets := []ytdlpGithubReleaseAsset{
		{Name: "yt-dlp", URL: "zipapp"},
		{Name: "yt-dlp_linux", URL: "linux"},
		{Name: "yt-dlp_linux_aarch64", URL: "aarch64"},
		{Name: "yt-dlp_linux_aarch64.zip", URL: "aarch64-zip"},
	}
	if got := ytdlpPickAssetURL(assets, "yt-dlp_linux_aarch64"); got != "aarch64" {
		t.Errorf("got %q, want aarch64", got)
	}
	if got := ytdlpPickAssetURL(assets, "yt-dlp_musllinux"); got != "zipapp" {
		t.Errorf("got %q, want zipapp fallback", got)
	}
	if got := ytdlpPickAssetURL(assets[1:], "yt-dlp_macos"); got != "" {
		t.Errorf("got %q, want empty", got)
	}
}
