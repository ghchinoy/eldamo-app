package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRedactString(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "google api key",
			input: "failed request with AIzaSyA1234567890abcdefghijkLMNOPQRST",
			want:  "failed request with [REDACTED]",
		},
		{
			name:  "bearer token",
			input: "Authorization: Bearer ya29.a0AfH6SMBxSecretTokenValue12345",
			want:  "Authorization: Bearer [REDACTED]",
		},
		{
			name:  "goog api key header",
			input: "x-goog-api-key: super-secret-key-999",
			want:  "x-goog-api-key: [REDACTED]",
		},
		{
			name:  "normal lexicon message",
			input: "Loaded Eldamo database with 35994 words",
			want:  "Loaded Eldamo database with 35994 words",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := RedactString(tc.input); got != tc.want {
				t.Fatalf("RedactString(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestSetupRedactsSensitiveAttrsAndWritesJSONL(t *testing.T) {
	logDir := t.TempDir()
	var stderr bytes.Buffer

	bundle := Setup(logDir, slog.LevelDebug, &stderr)
	defer func() { _ = bundle.Close() }()

	bundle.Logger.Info("ai request completed",
		"api_key", "AIzaSySecretKey12345678901234567890",
		"model", "gemini-helium",
		"error_detail", "x-goog-api-key=secret-header-value",
	)

	lines, err := ReadTail(bundle.LogPath, 10)
	if err != nil {
		t.Fatalf("ReadTail failed: %v", err)
	}
	if len(lines) != 1 {
		t.Fatalf("got %d lines, want 1", len(lines))
	}

	if strings.Contains(lines[0], "AIzaSy") || strings.Contains(lines[0], "secret-header-value") {
		t.Fatalf("log line leaked secret: %s", lines[0])
	}
	if strings.Contains(stderr.String(), "AIzaSy") || strings.Contains(stderr.String(), "secret-header-value") {
		t.Fatalf("stderr leaked secret: %s", stderr.String())
	}

	var parsed map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &parsed); err != nil {
		t.Fatalf("expected valid JSONL line, got err: %v", err)
	}
	if parsed["api_key"] != redactedValue {
		t.Fatalf("api_key = %v, want %q", parsed["api_key"], redactedValue)
	}
	if parsed["model"] != "gemini-helium" {
		t.Fatalf("model = %v, want gemini-helium", parsed["model"])
	}
}

func TestRotatingFileWriterRotates(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "eldamo.log")
	w, err := NewRotatingFileWriter(logPath, 64, 2)
	if err != nil {
		t.Fatalf("NewRotatingFileWriter: %v", err)
	}
	defer func() { _ = w.Close() }()

	payload := []byte(strings.Repeat("a", 40) + "\n")
	for i := 0; i < 4; i++ {
		if _, err := w.Write(payload); err != nil {
			t.Fatalf("write %d failed: %v", i, err)
		}
	}

	if _, err := os.Stat(logPath + ".1"); err != nil {
		t.Fatalf("expected rotated backup %s.1 to exist: %v", logPath, err)
	}
}

func TestParseLevel(t *testing.T) {
	if got := ParseLevel("debug"); got != slog.LevelDebug {
		t.Fatalf("ParseLevel(debug) = %v", got)
	}
	if got := ParseLevel("WARN"); got != slog.LevelWarn {
		t.Fatalf("ParseLevel(WARN) = %v", got)
	}
	if got := ParseLevel("error"); got != slog.LevelError {
		t.Fatalf("ParseLevel(error) = %v", got)
	}
	if got := ParseLevel(""); got != slog.LevelInfo {
		t.Fatalf("ParseLevel('') = %v", got)
	}
}
