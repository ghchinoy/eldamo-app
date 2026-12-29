package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type updateRoundTripFunc func(*http.Request) (*http.Response, error)

func (f updateRoundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCompareSemver(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.3.2", "0.3.2", 0},
		{"v0.3.3", "0.3.2", 1},
		{"0.10.0", "0.9.9", 1},
		{"0.3.1", "v0.3.2", -1},
		{"0.8.15", "0.8.14", 1},
		{"invalid", "0.3.2", 0},
	}
	for _, tc := range cases {
		if got := compareSemver(tc.a, tc.b); got != tc.want {
			t.Errorf("compareSemver(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckForUpdates_AppAndDatasetAvailable(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	a := &App{
		updateHTTPClient: &http.Client{
			Transport: updateRoundTripFunc(func(r *http.Request) (*http.Response, error) {
				if strings.Contains(r.URL.Host, "api.github.com") {
					body, _ := json.Marshal(map[string]any{
						"tag_name": "v9.9.9",
						"html_url": "https://github.com/ghchinoy/eldamo-app/releases/tag/v9.9.9",
					})
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"application/json"}},
						Body:       io.NopCloser(bytes.NewReader(body)),
					}, nil
				}
				body, _ := json.Marshal(remoteDatasetManifest{
					DatasetVersion: "0.8.15",
					DatasetSHA256:  "newsha256",
					WordCount:      36100,
				})
				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Content-Type": []string{"application/json"}},
					Body:       io.NopCloser(bytes.NewReader(body)),
				}, nil
			}),
		},
	}

	res := a.CheckForUpdates()
	if !res.AppUpdateAvailable || res.LatestAppVersion != "9.9.9" {
		t.Fatalf("expected app update 9.9.9, got %+v", res)
	}
	if res.AppReleaseURL != "https://github.com/ghchinoy/eldamo-app/releases/tag/v9.9.9" {
		t.Errorf("AppReleaseURL = %q", res.AppReleaseURL)
	}
	if res.LatestDatasetVersion != "0.8.15" || res.LatestDatasetSHA256 != "newsha256" {
		t.Errorf("unexpected dataset metadata: %+v", res)
	}
}

func TestCheckForUpdates_OfflineGracefulErrors(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	a := &App{
		updateHTTPClient: &http.Client{
			Transport: updateRoundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return nil, errors.New("dial tcp: offline")
			}),
		},
	}

	res := a.CheckForUpdates()
	if res.AppUpdateAvailable || res.DatasetUpdateAvailable {
		t.Fatalf("expected no updates when offline, got %+v", res)
	}
	if res.AppCheckError == "" || res.DatasetCheckError == "" {
		t.Fatalf("expected descriptive offline errors, got %+v", res)
	}
}
