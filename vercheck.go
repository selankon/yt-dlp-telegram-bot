package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/google/go-github/v53/github"
	"github.com/wader/goutubedl"
)

const ytdlpVersionCheckTimeout = time.Second * 10

func ytdlpGetLatestRelease(ctx context.Context) (release *github.RepositoryRelease, err error) {
	client := github.NewClient(nil)

	release, _, err = client.Repositories.GetLatestRelease(ctx, "yt-dlp", "yt-dlp")
	if err != nil {
		return nil, fmt.Errorf("getting latest yt-dlp version: %w", err)
	}
	return release, nil
}

type ytdlpGithubReleaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func ytdlpGetLatestReleaseURL(ctx context.Context) (url string, err error) {
	release, err := ytdlpGetLatestRelease(ctx)
	if err != nil {
		return "", err
	}

	assetsURL := release.GetAssetsURL()
	if assetsURL == "" {
		return "", fmt.Errorf("downloading latest yt-dlp: no assets url")
	}

	resp, err := http.Get(assetsURL)
	if err != nil {
		return "", fmt.Errorf("downloading latest yt-dlp: %w", err)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("downloading latest yt-dlp: %w", err)
	}
	defer resp.Body.Close()

	var assets []ytdlpGithubReleaseAsset
	err = json.Unmarshal(body, &assets)
	if err != nil {
		return "", fmt.Errorf("downloading latest yt-dlp: %w", err)
	}

	if len(assets) == 0 {
		return "", fmt.Errorf("downloading latest yt-dlp: no release assets")
	}

	isMusl := false
	if matches, _ := filepath.Glob("/lib/ld-musl-*.so*"); len(matches) > 0 {
		isMusl = true
	}
	url = ytdlpPickAssetURL(assets, ytdlpAssetName(runtime.GOOS, runtime.GOARCH, isMusl))
	if url == "" {
		return "", fmt.Errorf("downloading latest yt-dlp: no release asset url")
	}
	return url, nil
}

// ytdlpAssetName returns the name of the standalone yt-dlp release binary for
// the platform. Standalone binaries bundle their own Python, so they work
// even when the system Python is older than what yt-dlp supports. The plain
// "yt-dlp" zipapp, which needs the system Python, is used when there is none.
func ytdlpAssetName(goos, goarch string, isMusl bool) string {
	switch goos {
	case "linux":
		prefix := "yt-dlp_linux"
		if isMusl {
			prefix = "yt-dlp_musllinux"
		}
		switch goarch {
		case "amd64":
			return prefix
		case "arm64":
			return prefix + "_aarch64"
		}
	case "darwin":
		return "yt-dlp_macos"
	}
	return "yt-dlp"
}

// ytdlpPickAssetURL returns the URL of the asset called name, or of the
// "yt-dlp" zipapp if there is no such asset.
func ytdlpPickAssetURL(assets []ytdlpGithubReleaseAsset, name string) string {
	fallback := ""
	for _, asset := range assets {
		switch asset.Name {
		case name:
			return asset.URL
		case "yt-dlp":
			fallback = asset.URL
		}
	}
	return fallback
}

func ytdlpDownloadLatest(ctx context.Context) (path string, err error) {
	url, err := ytdlpGetLatestReleaseURL(ctx)
	if err != nil {
		return "", err
	}

	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("downloading latest yt-dlp: %w", err)
	}
	defer resp.Body.Close()

	file, err := os.Create(filepath.Join(os.TempDir(), "yt-dlp"))
	if err != nil {
		return "", fmt.Errorf("downloading latest yt-dlp: %w", err)
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return "", err
	}

	err = os.Chmod(file.Name(), 0755)
	if err != nil {
		panic(err)
	}

	return file.Name(), nil
}

func ytdlpVersionCheck(ctx context.Context) (latestVersion, currentVersion string, err error) {
	release, err := ytdlpGetLatestRelease(ctx)
	if err != nil {
		return "", "", err
	}
	latestVersion = release.GetTagName()

	currentVersion, err = goutubedl.Version(ctx)
	if err != nil {
		return "", "", fmt.Errorf("getting current yt-dlp version: %w", err)
	}
	return
}

func ytdlpVersionCheckGetStr(ctx context.Context) (res string, updateNeeded, gotError bool) {
	verCheckCtx, verCheckCtxCancel := context.WithTimeout(ctx, ytdlpVersionCheckTimeout)
	defer verCheckCtxCancel()

	var latestVersion, currentVersion string
	var err error
	if latestVersion, currentVersion, err = ytdlpVersionCheck(verCheckCtx); err != nil {
		return T("error", map[string]any{"Err": err}), false, true
	}

	updateNeeded = currentVersion != latestVersion
	if updateNeeded {
		res = T("ytdlp_update_needed", map[string]any{"Current": currentVersion, "Latest": latestVersion})
	} else {
		res = T("ytdlp_up_to_date", map[string]any{"Current": currentVersion})
	}
	return
}
