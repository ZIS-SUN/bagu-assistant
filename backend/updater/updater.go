package updater

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"
	"time"
)

type ReleaseInfo struct {
	TagName     string  `json:"tag_name"`
	Name        string  `json:"name"`
	Body        string  `json:"body"`
	HTMLURL     string  `json:"html_url"`
	PublishedAt string  `json:"published_at"`
	Assets      []Asset `json:"assets"`
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type UpdateResult struct {
	Available      bool   `json:"available"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	ReleaseNotes   string `json:"release_notes"`
	DownloadURL    string `json:"download_url"`
	ReleaseURL     string `json:"release_url"`
}

func CheckUpdate(repo, currentVersion string) (*UpdateResult, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("network error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return &UpdateResult{
			Available:      false,
			CurrentVersion: currentVersion,
		}, nil
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var release ReleaseInfo
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")
	current := strings.TrimPrefix(currentVersion, "v")

	downloadURL := findMatchingAsset(release.Assets)

	return &UpdateResult{
		Available:      compareVersions(current, latestVersion) < 0,
		CurrentVersion: current,
		LatestVersion:  latestVersion,
		ReleaseNotes:   release.Body,
		DownloadURL:    downloadURL,
		ReleaseURL:     release.HTMLURL,
	}, nil
}

func findMatchingAsset(assets []Asset) string {
	os := runtime.GOOS
	arch := runtime.GOARCH

	var patterns []string
	switch {
	case os == "darwin" && arch == "arm64":
		patterns = []string{"darwin-arm64", "mac-arm64", "macos-arm64"}
	case os == "darwin" && arch == "amd64":
		patterns = []string{"darwin-amd64", "mac-amd64", "macos-amd64"}
	case os == "windows" && arch == "amd64":
		patterns = []string{"windows-amd64", "win-amd64"}
	case os == "linux" && arch == "amd64":
		patterns = []string{"linux-amd64"}
	case os == "linux" && arch == "arm64":
		patterns = []string{"linux-arm64"}
	}

	for _, asset := range assets {
		name := strings.ToLower(asset.Name)
		for _, pattern := range patterns {
			if strings.Contains(name, pattern) {
				return asset.BrowserDownloadURL
			}
		}
	}
	return ""
}

func compareVersions(a, b string) int {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")

	maxLen := len(aParts)
	if len(bParts) > maxLen {
		maxLen = len(bParts)
	}

	for i := 0; i < maxLen; i++ {
		var aNum, bNum int
		if i < len(aParts) {
			fmt.Sscanf(aParts[i], "%d", &aNum)
		}
		if i < len(bParts) {
			fmt.Sscanf(bParts[i], "%d", &bNum)
		}
		if aNum < bNum {
			return -1
		}
		if aNum > bNum {
			return 1
		}
	}
	return 0
}
