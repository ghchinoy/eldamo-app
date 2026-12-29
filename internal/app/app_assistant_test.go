package app

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"
	"unicode/utf8"

	"eldamo-app/internal/db"
)

func TestDefaultGeminiModel(t *testing.T) {
	const want = "gemini-helium"
	if DefaultGeminiModel != want {
		t.Errorf("DefaultGeminiModel = %q, want %q", DefaultGeminiModel, want)
	}
}

func TestTruncateNotes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxChars int
		want     string
	}{
		{
			name:     "empty_string",
			input:    "",
			maxChars: 10,
			want:     "",
		},
		{
			name:     "short_string_unchanged",
			input:    "Quenya star",
			maxChars: 50,
			want:     "Quenya star",
		},
		{
			name:     "exact_boundary_unchanged",
			input:    "calë / Adûnaic",
			maxChars: utf8.RuneCountInString("calë / Adûnaic"),
			want:     "calë / Adûnaic",
		},
		{
			name:     "multibyte_elvish_truncated_safely",
			input:    "calë / Adûnaic — √KAL light",
			maxChars: 10,
			want:     "calë / Adû...",
		},
		{
			name:     "zero_max_chars",
			input:    "elen",
			maxChars: 0,
			want:     "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := truncateNotes(tc.input, tc.maxChars)
			if !utf8.ValidString(got) {
				t.Errorf("truncateNotes(%q, %d) produced invalid UTF-8: %q", tc.input, tc.maxChars, got)
			}
			if got != tc.want {
				t.Errorf("truncateNotes(%q, %d) = %q, want %q", tc.input, tc.maxChars, got, tc.want)
			}
		})
	}
}

func TestGeminiModelPersistence(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	app := NewApp()

	const wantModel = "gemini-3.6-flash"
	if err := app.SetGeminiModel(wantModel); err != nil {
		t.Fatalf("SetGeminiModel(%q) returned unexpected error: %v", wantModel, err)
	}

	modelPtr, err := app.GetGeminiModel()
	if err != nil || modelPtr == nil {
		t.Fatalf("GetGeminiModel() = (%v, %v), want non-nil model with nil error", modelPtr, err)
	}

	if *modelPtr != wantModel {
		t.Errorf("GetGeminiModel() = %q, want %q", *modelPtr, wantModel)
	}

	if err := app.SetGeminiModel(DefaultGeminiModel); err != nil {
		t.Fatalf("SetGeminiModel(%q) reset failed: %v", DefaultGeminiModel, err)
	}
}

func TestValidateGeminiModel(t *testing.T) {
	tests := []struct {
		name    string
		model   string
		wantErr bool
	}{
		{name: "default_model", model: DefaultGeminiModel, wantErr: false},
		{name: "empty_allowed", model: "", wantErr: false},
		{name: "path_traversal", model: "../other-endpoint", wantErr: true},
		{name: "query_injection", model: "gemini-3.5-flash?key=injected", wantErr: true},
		{name: "whitespace_inside", model: "gemini 3.5", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateGeminiModel(tc.model)
			if (err != nil) != tc.wantErr {
				t.Errorf("validateGeminiModel(%q) err = %v, wantErr %v", tc.model, err, tc.wantErr)
			}
		})
	}
}

func TestValidateDownloadURL(t *testing.T) {
	tests := []struct {
		name    string
		rawURL  string
		wantErr bool
	}{
		{name: "valid_https", rawURL: defaultDBDownloadURL, wantErr: false},
		{name: "cleartext_http_rejected", rawURL: "http://example.com/eldamo-db.zip", wantErr: true},
		{name: "file_scheme_rejected", rawURL: "file:///etc/passwd", wantErr: true},
		{name: "missing_host_rejected", rawURL: "https:///eldamo-db.zip", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDownloadURL(tc.rawURL)
			if (err != nil) != tc.wantErr {
				t.Errorf("validateDownloadURL(%q) err = %v, wantErr %v", tc.rawURL, err, tc.wantErr)
			}
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchEmbeddingUsesHeaderNotQueryKey(t *testing.T) {
	const testKey = "secret-test-key-123"
	const endpoint = "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2:embedContent"
	var gotHeaderKey, gotRawQuery string

	client := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			gotHeaderKey = r.Header.Get("x-goog-api-key")
			gotRawQuery = r.URL.RawQuery
			return &http.Response{
				StatusCode: http.StatusBadRequest,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(`{"error":"bad request"}`)),
			}, nil
		}),
	}

	_, err := fetchEmbeddingWithRetry(client, endpoint, testKey, "elen")
	if err == nil {
		t.Fatalf("fetchEmbeddingWithRetry(%q, ..., %q) succeeded, want HTTP 400 error", endpoint, "elen")
	}
	if gotHeaderKey != testKey {
		t.Errorf("x-goog-api-key header = %q, want %q", gotHeaderKey, testKey)
	}
	if gotRawQuery != "" {
		t.Errorf("request RawQuery = %q, want empty query string", gotRawQuery)
	}
	if strings.Contains(err.Error(), testKey) {
		t.Errorf("fetchEmbeddingWithRetry error leaked API key: %q", err.Error())
	}
}

func TestFetchEmbeddingNormalizesToUnitLength(t *testing.T) {
	const endpoint = "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2:embedContent"
	// Build a 768-dim vector with non-unit L2 norm (all 2.0 => norm = sqrt(768*4) ≈ 55.43)
	vals := make([]string, 768)
	for i := range vals {
		vals[i] = "2.0"
	}
	body := fmt.Sprintf(`{"embedding":{"values":[%s]}}`, strings.Join(vals, ","))

	client := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       io.NopCloser(strings.NewReader(body)),
			}, nil
		}),
	}

	vec, err := fetchEmbeddingWithRetry(client, endpoint, "test-key", "starfish")
	if err != nil {
		t.Fatalf("fetchEmbeddingWithRetry failed: %v", err)
	}
	if len(vec) != 768 {
		t.Fatalf("len(vec) = %d, want 768", len(vec))
	}
	var sumSq float64
	for _, v := range vec {
		sumSq += float64(v) * float64(v)
	}
	norm := math.Sqrt(sumSq)
	if math.Abs(norm-1.0) > 1e-4 {
		t.Fatalf("L2 norm = %.6f, want 1.0", norm)
	}
}

func TestAskAssistantFallbacks(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	app := NewApp()

	// Explicitly try loading project root db if ResolveDBPath didn't catch it
	dbPath := db.ResolveDBPath()
	if dbPath == "" {
		dbPath = "../../dist/eldamo.db"
	}

	database, err := db.NewDatabase(dbPath)
	if err != nil {
		t.Skipf("Eldamo database not found at %q (%v), skipping AskAssistant fallback test", dbPath, err)
	}
	app.setDB(database)
	defer func() { app.setDB(nil) }()

	// Test AskAssistant with NO API key configured (fully offline, isolated config)
	const prompt = "star"
	resNoKey, err := app.AskAssistant(prompt)
	if err != nil {
		t.Fatalf("AskAssistant(%q) without API key failed: %v", prompt, err)
	}
	if !strings.Contains(resNoKey.Answer, "Here are the top matching lexicon entries") {
		t.Errorf("AskAssistant(%q) answer = %q, want search fallback header", prompt, resNoKey.Answer)
	}
	if !strings.Contains(resNoKey.Answer, "Add a Gemini API Key in Settings") {
		t.Errorf("AskAssistant(%q) answer = %q, want API key settings hint", prompt, resNoKey.Answer)
	}
	for _, ev := range app.GetNotificationHistory() {
		if ev.Level == "warning" || ev.Level == "error" {
			t.Errorf("unexpected warning/error notification when AskAssistant runs without API key: %+v", ev)
		}
	}
}
