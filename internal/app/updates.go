package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	latestAppReleaseAPIURL = "https://api.github.com/repos/ghchinoy/eldamo-app/releases/latest"
	datasetManifestURL     = "https://github.com/ghchinoy/eldamo-app/releases/download/dataset-latest/dataset-manifest.json"
	defaultReleasesPageURL = "https://github.com/ghchinoy/eldamo-app/releases/latest"
)

// UpdateCheckResult reports the outcome of a user-triggered check against
// GitHub Releases for both app binary updates and dataset-latest DB updates.
type UpdateCheckResult struct {
	CheckedAt              string `json:"checked_at"`
	CurrentAppVersion      string `json:"current_app_version"`
	LatestAppVersion       string `json:"latest_app_version,omitempty"`
	AppUpdateAvailable     bool   `json:"app_update_available"`
	AppReleaseURL          string `json:"app_release_url,omitempty"`
	CurrentDatasetVersion  string `json:"current_dataset_version,omitempty"`
	CurrentDatasetSHA256   string `json:"current_dataset_sha256,omitempty"`
	LatestDatasetVersion   string `json:"latest_dataset_version,omitempty"`
	LatestDatasetSHA256    string `json:"latest_dataset_sha256,omitempty"`
	DatasetUpdateAvailable bool   `json:"dataset_update_available"`
	AppCheckError          string `json:"app_check_error,omitempty"`
	DatasetCheckError      string `json:"dataset_check_error,omitempty"`
}

type remoteDatasetManifest struct {
	DatasetVersion string `json:"dataset_version"`
	DatasetSHA256  string `json:"dataset_sha256"`
	BuiltAt        string `json:"built_at"`
	WordCount      int    `json:"word_count"`
}

func parseSemverParts(v string) ([3]int, bool) {
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V"))
	if idx := strings.IndexAny(cleaned, "-+"); idx != -1 {
		cleaned = cleaned[:idx]
	}
	parts := strings.Split(cleaned, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i := 0; i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// compareSemver returns 1 if a > b, -1 if a < b, and 0 if equal or unparseable.
func compareSemver(a, b string) int {
	pa, okA := parseSemverParts(a)
	pb, okB := parseSemverParts(b)
	if !okA || !okB {
		return 0
	}
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

// CheckForUpdates performs a strictly user-triggered check against GitHub Releases
// for newer desktop app binaries and newer published Eldamo datasets.
// It is never invoked automatically in the background.
func (a *App) CheckForUpdates() UpdateCheckResult {
	dbInfo, _ := a.GetDBInfo()
	res := UpdateCheckResult{
		CheckedAt:             time.Now().UTC().Format(time.RFC3339),
		CurrentAppVersion:     AppVersion,
		AppReleaseURL:         defaultReleasesPageURL,
		CurrentDatasetVersion: dbInfo.DatasetVersion,
		CurrentDatasetSHA256:  dbInfo.DatasetSHA256,
	}

	client := a.updateHTTPClient
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}

	var wg sync.WaitGroup
	wg.Add(2)

	// 1. Latest App Binary Release
	go func() {
		defer wg.Done()
		req, err := http.NewRequest(http.MethodGet, latestAppReleaseAPIURL, nil)
		if err != nil {
			res.AppCheckError = "Unable to create update request."
			return
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("User-Agent", "Mithlond-Reader-for-Eldamo/"+AppVersion)

		resp, err := client.Do(req)
		if err != nil {
			res.AppCheckError = "Could not reach GitHub (offline or network unavailable)."
			return
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if resp.StatusCode != http.StatusOK {
			res.AppCheckError = fmt.Sprintf("GitHub Releases returned HTTP %d.", resp.StatusCode)
			return
		}

		var rel struct {
			TagName string `json:"tag_name"`
			HTMLURL string `json:"html_url"`
		}
		if err := json.Unmarshal(body, &rel); err != nil || strings.TrimSpace(rel.TagName) == "" {
			res.AppCheckError = "Could not parse latest release metadata."
			return
		}
		res.LatestAppVersion = strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v")
		if strings.HasPrefix(rel.HTMLURL, "https://") {
			res.AppReleaseURL = rel.HTMLURL
		}
		if compareSemver(res.LatestAppVersion, AppVersion) > 0 {
			res.AppUpdateAvailable = true
		}
	}()

	// 2. Latest Published Dataset Manifest
	go func() {
		defer wg.Done()
		req, err := http.NewRequest(http.MethodGet, datasetManifestURL, nil)
		if err != nil {
			res.DatasetCheckError = "Unable to create dataset check request."
			return
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "Mithlond-Reader-for-Eldamo/"+AppVersion)

		resp, err := client.Do(req)
		if err != nil {
			res.DatasetCheckError = "Could not reach GitHub for dataset metadata."
			return
		}
		defer func() { _ = resp.Body.Close() }()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		if resp.StatusCode != http.StatusOK {
			res.DatasetCheckError = fmt.Sprintf("Dataset manifest unavailable (HTTP %d).", resp.StatusCode)
			return
		}

		var manifest remoteDatasetManifest
		if err := json.Unmarshal(body, &manifest); err != nil || strings.TrimSpace(manifest.DatasetVersion) == "" {
			res.DatasetCheckError = "Could not parse dataset manifest."
			return
		}
		res.LatestDatasetVersion = strings.TrimSpace(manifest.DatasetVersion)
		res.LatestDatasetSHA256 = strings.TrimSpace(manifest.DatasetSHA256)

		if res.LatestDatasetSHA256 != "" && res.CurrentDatasetSHA256 != "" {
			res.DatasetUpdateAvailable = res.LatestDatasetSHA256 != res.CurrentDatasetSHA256
		} else if res.CurrentDatasetVersion != "" && compareSemver(res.LatestDatasetVersion, res.CurrentDatasetVersion) > 0 {
			res.DatasetUpdateAvailable = true
		}
	}()

	wg.Wait()

	a.recordActivity("updates", "info",
		fmt.Sprintf("Checked for updates (app: %s -> %s, dataset: %s -> %s)",
			res.CurrentAppVersion, res.LatestAppVersion, res.CurrentDatasetVersion, res.LatestDatasetVersion),
		"app_update", res.AppUpdateAvailable,
		"dataset_update", res.DatasetUpdateAvailable,
	)
	return res
}
