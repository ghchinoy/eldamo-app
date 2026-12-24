package app

import (
	"fmt"
	"strings"
	"testing"
)

func TestNotificationHistoryRingBuffer(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	a := NewApp()
	defer func() {
		if a.logBundle != nil {
			_ = a.logBundle.Close()
		}
	}()

	total := maxNotificationHistory + 15
	for i := 1; i <= total; i++ {
		a.recordActivity("system", "info", fmt.Sprintf("event-%d", i))
	}

	hist := a.GetNotificationHistory()
	if len(hist) != maxNotificationHistory {
		t.Fatalf("len(history) = %d, want %d", len(hist), maxNotificationHistory)
	}
	if hist[0].Message != fmt.Sprintf("event-%d", total) {
		t.Fatalf("newest event = %q, want event-%d", hist[0].Message, total)
	}
	if hist[len(hist)-1].Message != fmt.Sprintf("event-%d", total-maxNotificationHistory+1) {
		t.Fatalf("oldest retained event = %q, want event-%d", hist[len(hist)-1].Message, total-maxNotificationHistory+1)
	}

	a.ClearNotificationHistory()
	if got := a.GetNotificationHistory(); len(got) != 0 {
		t.Fatalf("expected empty history after clear, got %d", len(got))
	}
}

func TestExportDiagnosticsRedactsSecrets(t *testing.T) {
	t.Setenv("ELDAMO_CONFIG_DIR", t.TempDir())
	a := NewApp()
	defer func() {
		if a.logBundle != nil {
			_ = a.logBundle.Close()
		}
	}()

	secretKey := "AIzaSySuperSecretKey1234567890abcdef"
	if err := a.SetAPIKey(secretKey); err != nil {
		t.Fatalf("SetAPIKey failed: %v", err)
	}
	a.emitNotification("warning", "API failed using "+secretKey)

	diag, err := a.ExportDiagnostics()
	if err != nil {
		t.Fatalf("ExportDiagnostics failed: %v", err)
	}
	if !diag.APIKeyInstalled {
		t.Fatalf("expected APIKeyInstalled=true")
	}
	if diag.AppVersion != AppVersion {
		t.Fatalf("AppVersion = %q, want %q", diag.AppVersion, AppVersion)
	}
	if strings.Contains(diag.Report, secretKey) {
		t.Fatalf("diagnostics report leaked secret API key")
	}
	if !strings.Contains(diag.Report, "[REDACTED]") {
		t.Fatalf("expected redacted marker in diagnostics report")
	}
	if len(diag.RecentLogs) == 0 {
		t.Fatalf("expected recent structured log lines in diagnostics bundle")
	}
}
