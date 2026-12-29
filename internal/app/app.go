package app

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"eldamo-app/internal/assistant"
	"eldamo-app/internal/db"
	"eldamo-app/internal/logging"
	"eldamo-app/internal/prosody"

	wailslogger "github.com/wailsapp/wails/v2/pkg/logger"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const AppVersion = "0.3.4"

const (
	maxExtractedDBBytes    = 2 << 30 // 2 GiB safety cap against zip bombs
	maxNotificationHistory = 50
	defaultDBDownloadURL   = "https://github.com/ghchinoy/eldamo-app/releases/latest/download/eldamo-db.zip"
	canonicalEldamoXMLURL  = "https://raw.githubusercontent.com/pfstrack/eldamo/master/src/data/eldamo-data.xml"
)

var validGeminiModelRe = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

type App struct {
	ctx               context.Context
	dbMu              sync.RWMutex
	db                *db.Database
	dbOpInFlight      atomic.Bool
	logBundle         *logging.LoggerBundle
	assistantProvider assistant.Provider
	assistantSession  *assistant.Session
	historyMu         sync.Mutex
	history           []NotificationEvent
	embCacheMu        sync.Mutex
	embCache          *embeddingCache
	embedQueryFunc    func(apiKey, query string) ([]float32, error)
	updateHTTPClient  *http.Client
}

func (a *App) getEmbeddingCache() *embeddingCache {
	a.embCacheMu.Lock()
	defer a.embCacheMu.Unlock()
	if a.embCache == nil {
		a.embCache = newEmbeddingCache(defaultEmbeddingCacheCapacity)
	}
	return a.embCache
}

func (a *App) getDB() *db.Database {
	a.dbMu.RLock()
	defer a.dbMu.RUnlock()
	return a.db
}

func (a *App) setDB(newDB *db.Database) {
	a.dbMu.Lock()
	old := a.db
	a.db = newDB
	a.dbMu.Unlock()
	if old != nil && old != newDB {
		_ = old.Close()
	}
}

func validateGeminiModel(model string) error {
	trimmed := strings.TrimSpace(model)
	if trimmed == "" {
		return nil
	}
	if !validGeminiModelRe.MatchString(trimmed) {
		return fmt.Errorf("invalid gemini model identifier %q", model)
	}
	return nil
}

func validateDownloadURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid download URL %q: %w", raw, err)
	}
	if parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("download URL must use https scheme with a valid host: %q", raw)
	}
	return nil
}

type NotificationEvent struct {
	Level     string `json:"level"` // "info", "warning", "error"
	Category  string `json:"category,omitempty"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
}

type DiagnosticsBundle struct {
	AppVersion      string              `json:"app_version"`
	OS              string              `json:"os"`
	Arch            string              `json:"arch"`
	GeneratedAt     string              `json:"generated_at"`
	LogPath         string              `json:"log_path"`
	LogLevel        string              `json:"log_level"`
	DBInfo          db.DBInfo           `json:"db_info"`
	GeminiModel     string              `json:"gemini_model"`
	APIKeyInstalled bool                `json:"api_key_installed"`
	History         []NotificationEvent `json:"history"`
	RecentLogs      []string            `json:"recent_logs"`
	Report          string              `json:"report"`
}

type ProgressEvent struct {
	Stage      string  `json:"stage"`       // "downloading", "parsing", "building_fts", "embedding", "complete", "error"
	StatusText string  `json:"status_text"` // e.g. "Downloading: 45MB / 150MB"
	Percent    float64 `json:"percent"`     // 0.0 - 100.0
	Completed  bool    `json:"completed"`
	Error      string  `json:"error,omitempty"`
}

func (a *App) logger() *slog.Logger {
	if a.logBundle != nil && a.logBundle.Logger != nil {
		return a.logBundle.Logger
	}
	return slog.Default()
}

func (a *App) WailsLogger() wailslogger.Logger {
	return logging.NewWailsLogger(a.logger())
}

func (a *App) appendHistory(evt NotificationEvent) {
	a.historyMu.Lock()
	defer a.historyMu.Unlock()
	if len(a.history) >= maxNotificationHistory {
		copy(a.history, a.history[1:])
		a.history[maxNotificationHistory-1] = evt
		return
	}
	a.history = append(a.history, evt)
}

func (a *App) logEvent(category, level, message string, attrs ...any) {
	args := make([]any, 0, len(attrs)+2)
	if category != "" {
		args = append(args, "category", category)
	}
	args = append(args, attrs...)
	switch level {
	case "error":
		a.logger().Error(message, args...)
	case "warning":
		a.logger().Warn(message, args...)
	default:
		a.logger().Info(message, args...)
	}
}

func (a *App) recordActivity(category, level, message string, attrs ...any) {
	clean := logging.RedactString(message)
	evt := NotificationEvent{
		Level:     level,
		Category:  category,
		Message:   clean,
		Timestamp: time.Now().Format("15:04:05"),
	}
	a.appendHistory(evt)
	a.logEvent(category, level, clean, attrs...)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "app_activity", evt)
	}
}

func (a *App) emitNotification(level, message string) {
	clean := logging.RedactString(message)
	evt := NotificationEvent{
		Level:     level,
		Category:  "system",
		Message:   clean,
		Timestamp: time.Now().Format("15:04:05"),
	}
	a.appendHistory(evt)
	a.logEvent("system", level, clean)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "app_notification", evt)
	}
}

// GetNotificationHistory returns up to the last 50 activity & notification events, newest first.
func (a *App) GetNotificationHistory() []NotificationEvent {
	a.historyMu.Lock()
	defer a.historyMu.Unlock()
	out := make([]NotificationEvent, len(a.history))
	for i := range a.history {
		out[i] = a.history[len(a.history)-1-i]
	}
	return out
}

// ClearNotificationHistory empties the in-memory notification/activity buffer.
func (a *App) ClearNotificationHistory() {
	a.historyMu.Lock()
	a.history = nil
	a.historyMu.Unlock()
	a.logger().Info("cleared notification history", "category", "system")
}

// ExportDiagnostics builds a privacy-safe diagnostic summary (secrets redacted) for user support or local debugging.
func (a *App) ExportDiagnostics() (DiagnosticsBundle, error) {
	info, _ := a.GetDBInfo()
	apiKey, _ := a.GetAPIKey()
	model := DefaultGeminiModel
	if configured, _ := a.GetGeminiModel(); configured != nil && *configured != "" {
		model = *configured
	}

	var logPath string
	logLevel := "info"
	if a.logBundle != nil {
		logPath = a.logBundle.LogPath
		logLevel = strings.ToLower(a.logBundle.Level.String())
	}

	recentLogs, _ := logging.ReadTail(logPath, 100)
	history := a.GetNotificationHistory()

	bundle := DiagnosticsBundle{
		AppVersion:      AppVersion,
		OS:              goruntime.GOOS,
		Arch:            goruntime.GOARCH,
		GeneratedAt:     time.Now().UTC().Format(time.RFC3339),
		LogPath:         logPath,
		LogLevel:        logLevel,
		DBInfo:          info,
		GeminiModel:     model,
		APIKeyInstalled: apiKey != nil && *apiKey != "",
		History:         history,
		RecentLogs:      recentLogs,
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "Mithlond Reader for Eldamo Diagnostics\n")
	fmt.Fprintf(&sb, "==========================\n")
	fmt.Fprintf(&sb, "App Version: %s (%s/%s)\n", bundle.AppVersion, bundle.OS, bundle.Arch)
	fmt.Fprintf(&sb, "Generated:   %s\n", bundle.GeneratedAt)
	fmt.Fprintf(&sb, "Log Level:   %s\n", bundle.LogLevel)
	if bundle.LogPath != "" {
		fmt.Fprintf(&sb, "Log File:    %s\n", bundle.LogPath)
	}
	fmt.Fprintf(&sb, "Database:    exists=%t words=%d languages=%d dataset=%s embeddings=%s\n",
		info.Exists, info.WordCount, info.LanguageCount, info.DatasetVersion, info.EmbeddingModel)
	fmt.Fprintf(&sb, "AI Config:   model=%s api_key_configured=%t\n", bundle.GeminiModel, bundle.APIKeyInstalled)

	if len(history) > 0 {
		fmt.Fprintf(&sb, "\nRecent Activity (%d events):\n", len(history))
		for _, ev := range history {
			cat := ev.Category
			if cat == "" {
				cat = "system"
			}
			fmt.Fprintf(&sb, "  [%s] %-7s (%s) %s\n", ev.Timestamp, strings.ToUpper(ev.Level), cat, ev.Message)
		}
	}
	if len(recentLogs) > 0 {
		fmt.Fprintf(&sb, "\nRecent Structured Log Lines (%d):\n", len(recentLogs))
		for _, line := range recentLogs {
			sb.WriteString("  ")
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	}
	bundle.Report = sb.String()
	return bundle, nil
}

func NewApp() *App {
	logDir := filepath.Join(getConfigDir(), "logs")
	level := logging.ParseLevel(os.Getenv("ELDAMO_LOG_LEVEL"))
	bundle := logging.Setup(logDir, level, os.Stderr)
	a := &App{
		logBundle:        bundle,
		assistantSession: assistant.NewSession(),
	}
	a.assistantProvider = assistant.NewGeminiProvider(assistant.GeminiConfig{
		APIKeyFunc: func() (string, error) {
			key, err := a.GetAPIKey()
			if err != nil || key == nil {
				return "", err
			}
			return *key, nil
		},
		HTTPClient: &http.Client{Timeout: 45 * time.Second},
	})
	return a
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	dbPath := db.ResolveDBPath()
	if dbPath == "" {
		a.recordActivity("database", "warning", "Eldamo database not found on startup. Open Settings to download or build.")
		return
	}
	t0 := time.Now()
	database, err := db.NewDatabase(dbPath)
	if err != nil {
		a.recordActivity("database", "error", fmt.Sprintf("Error initializing database: %v", err), "path", dbPath)
		return
	}
	a.setDB(database)
	info := database.GetInfo()
	a.recordActivity("database", "info",
		fmt.Sprintf("Loaded Eldamo database (%d words, dataset v%s)", info.WordCount, info.DatasetVersion),
		"path", dbPath,
		"words", info.WordCount,
		"embedding_model", info.EmbeddingModel,
		"duration_ms", time.Since(t0).Milliseconds(),
	)
}

func (a *App) Shutdown(ctx context.Context) {
	a.logger().Info("shutting down Mithlond Reader for Eldamo", "category", "system")
	if a.assistantSession != nil {
		a.assistantSession.Cancel()
	}
	a.setDB(nil)
	if a.logBundle != nil {
		_ = a.logBundle.Close()
	}
}

func (a *App) GetAppVersion() string {
	return AppVersion
}

func (a *App) NotifyOpenAbout() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "menu_open_about", nil)
	}
}

func (a *App) NotifyOpenConfig() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "menu_open_config", nil)
	}
}

func (a *App) NotifyOpenNotifications() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "menu_open_notifications", nil)
	}
}

func (a *App) Quit() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

func (a *App) GetDBInfo() (db.DBInfo, error) {
	if database := a.getDB(); database != nil {
		return database.GetInfo(), nil
	}
	dbPath := db.ResolveDBPath()
	if dbPath != "" {
		if fi, err := os.Stat(dbPath); err == nil {
			return db.DBInfo{
				Exists:    true,
				Path:      dbPath,
				SizeBytes: fi.Size(),
			}, nil
		}
	}
	return db.DBInfo{Exists: false}, nil
}

func (a *App) GetLanguages() ([]db.LanguageMeta, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetLanguages()
}

func (a *App) GetCategoryTree() ([]db.CategoryGroup, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetCategoryTree()
}

func (a *App) BrowseByCategory(catID string, page *int, pageSize *int) (db.BrowseResult, error) {
	database := a.getDB()
	if database == nil {
		return db.BrowseResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.BrowseByCategory(catID, p, ps)
}

func (a *App) GetSourcesList() ([]db.SourceMeta, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetSourcesList()
}

func (a *App) GetConcordance(root string, page *int, pageSize *int) (db.BrowseResult, error) {
	database := a.getDB()
	if database == nil {
		return db.BrowseResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.GetConcordance(root, p, ps)
}

func (a *App) GetAttestationsBySource(source string, page *int, pageSize *int) (db.BrowseResult, error) {
	database := a.getDB()
	if database == nil {
		return db.BrowseResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.GetAttestationsBySource(source, p, ps)
}

func (a *App) SearchFTS(query string, lang *string, speech *string, limit *int) ([]db.SearchResult, error) {
	return a.SearchFTSFiltered(query, lang, speech, nil, nil, limit)
}

func (a *App) SearchFTSFiltered(query string, lang *string, speech *string, era *string, reliability *string, limit *int) ([]db.SearchResult, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	l := 25
	if limit != nil && *limit > 0 {
		l = *limit
	}
	return database.SearchFTSFiltered(query, lang, speech, era, reliability, l)
}

func (a *App) SearchVector(queryVector []float32, limit *int) ([]db.SearchResult, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	l := 25
	if limit != nil && *limit > 0 {
		l = *limit
	}
	return database.SearchVector(queryVector, l)
}

func (a *App) SearchVectorQuery(query string, limit *int) ([]db.SearchResult, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	l := 25
	if limit != nil && *limit > 0 {
		l = *limit
	}

	apiKey, _ := a.GetAPIKey()
	if apiKey == nil || *apiKey == "" {
		a.recordActivity("ai", "info", "Semantic vector search skipped (no Gemini API key); using offline FTS search")
		return database.SearchFTS(query, nil, nil, l)
	}

	t0 := time.Now()
	cache := a.getEmbeddingCache()
	vec, cacheHit := cache.Get(query)
	if !cacheHit {
		var err error
		if a.embedQueryFunc != nil {
			vec, err = a.embedQueryFunc(*apiKey, query)
		} else {
			client := &http.Client{Timeout: 15 * time.Second}
			vec, err = generateSingleEmbedding(client, *apiKey, query)
		}
		if err != nil {
			a.emitNotification("warning", fmt.Sprintf("Semantic search API error: %v. Showing FTS keyword results.", err))
			return database.SearchFTS(query, nil, nil, l)
		}
		cache.Put(query, vec)
	}

	results, err := database.SearchVectorHybrid(vec, query, l)
	if err != nil || len(results) == 0 {
		a.emitNotification("warning", "No vector index matches found. Showing FTS keyword results.")
		return database.SearchFTS(query, nil, nil, l)
	}

	a.recordActivity("ai", "info",
		fmt.Sprintf("Semantic vector search completed (%d matches, top %.0f%%, %dms)", len(results), results[0].Score*100, time.Since(t0).Milliseconds()),
		"matches", len(results),
		"top_score", results[0].Score,
		"cache_hit", cacheHit,
		"duration_ms", time.Since(t0).Milliseconds(),
	)
	return results, nil
}

type AssistantResponse struct {
	Answer    string         `json:"answer"`
	Citations []db.WordEntry `json:"citations"`
}

func ptr[T any](v T) *T { return &v }

const (
	DefaultGeminiModel     = "gemini-helium"
	maxAssistantNotesChars = 3500
)

func truncateNotes(s string, maxChars int) string {
	if maxChars <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxChars {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxChars]) + "..."
}

func formatFallbackEntries(entries []db.WordEntry, note string) string {
	if len(entries) == 0 {
		return "I couldn't find relevant entries in the Eldamo lexicon for your query. Try searching for a specific Elvish word or English gloss."
	}
	var sb strings.Builder
	sb.WriteString("Here are the top matching lexicon entries from Eldamo for your query:\n\n")
	for _, e := range entries {
		gloss := strings.TrimSpace(e.Gloss)
		if gloss != "" {
			fmt.Fprintf(&sb, "- **%s** (%s) — *%s*\n", e.V, e.L, gloss)
		} else {
			fmt.Fprintf(&sb, "- **%s** (%s)\n", e.V, e.L)
		}
		if notes := strings.TrimSpace(e.NotesClean); notes != "" {
			fmt.Fprintf(&sb, "  %s\n", truncateNotes(notes, 320))
		}
	}
	if note != "" {
		sb.WriteString("\n" + note)
	}
	return sb.String()
}

func (a *App) AskAssistant(prompt string) (*AssistantResponse, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}

	apiKey, _ := a.GetAPIKey()
	hasKey := apiKey != nil && *apiKey != ""

	var searchResults []db.SearchResult
	var err error
	if hasKey {
		searchResults, err = a.SearchVectorQuery(prompt, ptr(5))
	}
	if !hasKey || err != nil || len(searchResults) == 0 {
		searchResults, _ = database.SearchFTS(prompt, nil, nil, 5)
	}

	var entries []db.WordEntry
	var citations []db.WordEntry
	for _, sr := range searchResults {
		entries = append(entries, sr.Entry)
		citations = append(citations, sr.Entry)
	}

	renderFallbackAnswer := func(note string) string {
		return formatFallbackEntries(entries, note)
	}

	if !hasKey {
		return &AssistantResponse{
			Answer:    renderFallbackAnswer("*(Add a Gemini API Key in Settings for AI-generated responses)*"),
			Citations: citations,
		}, nil
	}

	geminiModel := DefaultGeminiModel
	if configuredModel, _ := a.GetGeminiModel(); configuredModel != nil && *configuredModel != "" {
		if err := validateGeminiModel(*configuredModel); err == nil {
			geminiModel = *configuredModel
		}
	}

	var contextBuilder strings.Builder
	contextBuilder.WriteString("Grounding entries from Eldamo Lexicon:\n")
	for _, e := range entries {
		fmt.Fprintf(&contextBuilder, "- Word: %s | Lang: %s | Gloss: %s | Notes: %s\n", e.V, e.L, e.Gloss, truncateNotes(e.NotesClean, maxAssistantNotesChars))
	}

	const systemInstruction = "You are the Eldamo Elvish Lexicon Assistant, an expert in J.R.R. Tolkien's constructed languages (Quenya, Sindarin, Adûnaic, Primitive Elvish, Westron, Khuzdul, etc.). Answer concisely, accurately, and politely based on Tolkien's linguistic materials. If a word, name, or concept is not attested in the Eldamo entries provided or in Tolkien's published linguistic writings, state clearly that it is unattested rather than fabricating a form or gloss."

	userContent := fmt.Sprintf("%s\nUser Question: %s", contextBuilder.String(), prompt)

	provider := a.assistantProvider
	if provider == nil {
		provider = assistant.NewGeminiProvider(assistant.GeminiConfig{
			APIKeyFunc: func() (string, error) { return *apiKey, nil },
			HTTPClient: &http.Client{Timeout: 45 * time.Second},
		})
	}

	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(baseCtx, 45*time.Second)
	defer cancel()

	aiStart := time.Now()
	turnResp, err := provider.Generate(reqCtx, assistant.TurnRequest{
		Model:             geminiModel,
		SystemInstruction: systemInstruction,
		Messages: []assistant.Message{
			{Role: assistant.RoleUser, Text: userContent},
		},
	})
	if err != nil {
		redactedErr := logging.RedactString(err.Error())
		a.recordActivity("ai", "warning",
			fmt.Sprintf("Lexicon Assistant request failed (%s, %dms): %s", geminiModel, time.Since(aiStart).Milliseconds(), redactedErr),
			"model", geminiModel,
			"duration_ms", time.Since(aiStart).Milliseconds(),
		)
		return &AssistantResponse{
			Answer:    renderFallbackAnswer(fmt.Sprintf("*(AI response unavailable [%s] — showing lexicon search results instead)*", redactedErr)),
			Citations: citations,
		}, nil
	}

	a.recordActivity("ai", "info",
		fmt.Sprintf("Lexicon Assistant answered via %s (%d citations, %dms)", geminiModel, len(citations), time.Since(aiStart).Milliseconds()),
		"model", geminiModel,
		"citations", len(citations),
		"duration_ms", time.Since(aiStart).Milliseconds(),
	)

	return &AssistantResponse{
		Answer:    turnResp.Text,
		Citations: citations,
	}, nil
}

const assistantSystemInstruction = "You are the Eldamo Elvish Lexicon Assistant, an expert in J.R.R. Tolkien's constructed languages (Quenya, Sindarin, Adûnaic, Primitive Elvish, Westron, Khuzdul, etc.). You have read-only local__* tools to inspect the offline Eldamo SQLite lexicon (FTS search, semantic search, full entry details, root concordance, and source attestations). Use at most 2-3 focused tool calls when helpful to verify word forms, roots, cognates, and manuscript citations, then synthesize a clear, direct final answer in Markdown. Answer concisely, accurately, and politely based on Tolkien's linguistic materials. If a word, name, or concept is not attested in the Eldamo lexicon or in Tolkien's published linguistic writings, state clearly that it is unattested rather than fabricating a form or gloss."

func (a *App) emitAssistantStream(ev assistant.StreamEvent) {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "assistant_stream", ev)
	}
}

// CancelAssistantTurn cancels any currently streaming assistant turn.
func (a *App) CancelAssistantTurn() {
	if a.assistantSession != nil {
		a.assistantSession.Cancel()
	}
}

// ResetAssistantSession clears multi-turn conversation history and cancels any active turn.
func (a *App) ResetAssistantSession() {
	if a.assistantSession != nil {
		a.assistantSession.Reset()
	}
	a.logger().Info("reset lexicon assistant session", "category", "ai")
}

// StartAssistantTurn starts an asynchronous streaming multi-turn assistant query
// with read-only local__* SQLite lexicon tools, emitting progress on "assistant_stream".
func (a *App) StartAssistantTurn(prompt string) (string, error) {
	database := a.getDB()
	if database == nil {
		return "", fmt.Errorf("database not loaded")
	}
	trimmedPrompt := strings.TrimSpace(prompt)
	if trimmedPrompt == "" {
		return "", fmt.Errorf("prompt cannot be empty")
	}
	if a.assistantSession == nil {
		a.assistantSession = assistant.NewSession()
	}

	turnID := fmt.Sprintf("turn-%d", time.Now().UnixNano())

	go func() {
		apiKey, _ := a.GetAPIKey()
		hasKey := apiKey != nil && *apiKey != ""

		var searchResults []db.SearchResult
		var err error
		if hasKey {
			searchResults, err = a.SearchVectorQuery(trimmedPrompt, ptr(5))
		}
		if !hasKey || err != nil || len(searchResults) == 0 {
			searchResults, _ = database.SearchFTS(trimmedPrompt, nil, nil, 5)
		}

		var entries []db.WordEntry
		for _, sr := range searchResults {
			entries = append(entries, sr.Entry)
		}

		renderFallback := func(note string) string {
			return formatFallbackEntries(entries, note)
		}

		if !hasKey {
			a.emitAssistantStream(assistant.StreamEvent{
				TurnID:    turnID,
				Type:      assistant.EventDone,
				Text:      renderFallback("*(Add a Gemini API Key in Settings for AI-generated responses)*"),
				Citations: entries,
			})
			return
		}

		geminiModel := DefaultGeminiModel
		if configuredModel, _ := a.GetGeminiModel(); configuredModel != nil && *configuredModel != "" {
			if err := validateGeminiModel(*configuredModel); err == nil {
				geminiModel = *configuredModel
			}
		}

		var contextBuilder strings.Builder
		if len(entries) > 0 {
			contextBuilder.WriteString("Initial grounding entries from Eldamo Lexicon:\n")
			for _, e := range entries {
				fmt.Fprintf(&contextBuilder, "- [page_id=%d] Word: %s | Lang: %s | Gloss: %s | Notes: %s\n",
					e.PageID, e.V, e.L, e.Gloss, truncateNotes(e.NotesClean, maxAssistantNotesChars))
			}
			contextBuilder.WriteString("\n")
		}
		contextBuilder.WriteString("User Question: ")
		contextBuilder.WriteString(trimmedPrompt)

		registry := assistant.NewToolRegistry()
		assistant.RegisterLocalLexiconTools(registry, database, func(query string, limit int) ([]db.SearchResult, error) {
			return a.SearchVectorQuery(query, ptr(limit))
		})

		provider := a.assistantProvider
		if provider == nil {
			provider = assistant.NewGeminiProvider(assistant.GeminiConfig{
				APIKeyFunc: func() (string, error) { return *apiKey, nil },
				HTTPClient: &http.Client{Timeout: 60 * time.Second},
			})
		}

		baseCtx := a.ctx
		if baseCtx == nil {
			baseCtx = context.Background()
		}
		reqCtx, cancel := context.WithTimeout(baseCtx, 60*time.Second)
		defer cancel()

		aiStart := time.Now()
		finalText, cits, toolsUsed, runErr := a.assistantSession.RunTurn(
			reqCtx,
			turnID,
			provider,
			geminiModel,
			assistantSystemInstruction,
			contextBuilder.String(),
			entries,
			registry,
			func(ev assistant.StreamEvent) {
				a.emitAssistantStream(ev)
			},
		)
		if runErr != nil {
			if runErr == context.Canceled || reqCtx.Err() == context.Canceled {
				a.recordActivity("ai", "info",
					fmt.Sprintf("Lexicon Assistant turn cancelled (%s, %dms)", geminiModel, time.Since(aiStart).Milliseconds()),
					"model", geminiModel,
					"duration_ms", time.Since(aiStart).Milliseconds(),
				)
				return
			}
			redactedErr := logging.RedactString(runErr.Error())
			a.recordActivity("ai", "warning",
				fmt.Sprintf("Lexicon Assistant streaming failed (%s, %dms): %s", geminiModel, time.Since(aiStart).Milliseconds(), redactedErr),
				"model", geminiModel,
				"duration_ms", time.Since(aiStart).Milliseconds(),
			)
			a.emitAssistantStream(assistant.StreamEvent{
				TurnID:    turnID,
				Type:      assistant.EventDone,
				Text:      renderFallback(fmt.Sprintf("*(AI response unavailable [%s] — showing lexicon search results instead)*", redactedErr)),
				Citations: cits,
				ToolsUsed: toolsUsed,
			})
			return
		}

		a.recordActivity("ai", "info",
			fmt.Sprintf("Lexicon Assistant streamed via %s (%d chars, %d tools, %d citations, %dms)", geminiModel, len(finalText), len(toolsUsed), len(cits), time.Since(aiStart).Milliseconds()),
			"model", geminiModel,
			"chars", len(finalText),
			"tools", len(toolsUsed),
			"citations", len(cits),
			"duration_ms", time.Since(aiStart).Milliseconds(),
		)
	}()

	return turnID, nil
}

func generateSingleEmbedding(client *http.Client, apiKey string, text string) ([]float32, error) {
	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2:embedContent"
	return fetchEmbeddingWithRetry(client, endpoint, apiKey, text)
}

func (a *App) BrowseWords(letter *string, lang *string, page *int, pageSize *int) (db.BrowseResult, error) {
	return a.BrowseWordsFiltered(letter, lang, nil, nil, page, pageSize)
}

func (a *App) BrowseWordsFiltered(letter *string, lang *string, era *string, reliability *string, page *int, pageSize *int) (db.BrowseResult, error) {
	database := a.getDB()
	if database == nil {
		return db.BrowseResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.BrowseAlphabeticalFiltered(letter, lang, era, reliability, p, ps)
}

func (a *App) GetCognateMatrix(pageID int64) (*db.CognateMatrix, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetCognateMatrix(pageID)
}

func (a *App) GetEntryCitations(pageID int64) (*db.CitationBundle, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetEntryCitations(pageID)
}

func (a *App) GetSourceDefinitions() ([]db.SourceDefinition, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetSourceDefinitions()
}

func (a *App) ListPhoneticRules(lang *string, query *string, limit *int) ([]db.PhoneticRuleSummary, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	l := 120
	if limit != nil && *limit > 0 {
		l = *limit
	}
	return database.ListPhoneticRules(lang, query, l)
}

func (a *App) GetSoundLawExamples(rulePageID int64, page *int, pageSize *int) (db.SoundLawExamplesResult, error) {
	database := a.getDB()
	if database == nil {
		return db.SoundLawExamplesResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.GetSoundLawExamples(rulePageID, p, ps)
}

func (a *App) GetEntry(pageID int64) (*db.FullEntryDetail, error) {
	database := a.getDB()
	if database == nil {
		return nil, fmt.Errorf("database not loaded")
	}
	return database.GetFullEntry(pageID)
}

func (a *App) GetCompoundsByElement(elementV string, lang *string, page *int, pageSize *int) (db.BrowseResult, error) {
	database := a.getDB()
	if database == nil {
		return db.BrowseResult{}, fmt.Errorf("database not loaded")
	}
	p := 1
	if page != nil && *page > 0 {
		p = *page
	}
	ps := 50
	if pageSize != nil && *pageSize > 0 {
		ps = *pageSize
	}
	return database.GetCompoundsByElement(elementV, lang, p, ps)
}

// AnalyzeProsody performs deterministic offline Appendix E syllabification,
// syllable weight classification, and primary stress placement for Quenya,
// Sindarin, and Primitive Elvish words or phrases.
func (a *App) AnalyzeProsody(text string, lang string) []prosody.WordAnalysis {
	return prosody.AnalyzePhrase(text, lang)
}

func (a *App) emitProgress(stage, text string, percent float64, completed bool, err string) {
	evt := ProgressEvent{
		Stage:      stage,
		StatusText: text,
		Percent:    percent,
		Completed:  completed,
		Error:      err,
	}
	if stage == "error" {
		msg := text
		if err != "" {
			msg = fmt.Sprintf("%s: %s", text, err)
		}
		a.recordActivity("database", "error", msg, "stage", stage)
	} else if completed && stage == "complete" {
		a.recordActivity("database", "info", text, "stage", stage)
	}
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "db_progress", evt)
	}
}

type progressWriter struct {
	total      int64
	downloaded int64
	onProgress func(downloaded, total int64)
}

func (pw *progressWriter) Write(p []byte) (int, error) {
	n := len(p)
	pw.downloaded += int64(n)
	pw.onProgress(pw.downloaded, pw.total)
	return n, nil
}

func (a *App) StartDownloadDB(rawURL *string) error {
	targetURL := defaultDBDownloadURL
	if rawURL != nil && strings.TrimSpace(*rawURL) != "" {
		targetURL = strings.TrimSpace(*rawURL)
	}
	if err := validateDownloadURL(targetURL); err != nil {
		a.emitProgress("error", "Invalid download URL", 0.0, false, err.Error())
		return err
	}
	if !a.dbOpInFlight.CompareAndSwap(false, true) {
		return fmt.Errorf("a database download or build is already in progress")
	}

	go func() {
		defer a.dbOpInFlight.Store(false)

		a.emitProgress("downloading", "Initiating database download...", 0.0, false, "")

		client := &http.Client{Timeout: 10 * time.Minute}
		resp, err := client.Get(targetURL)
		if err != nil {
			a.emitProgress("error", "Download failed", 0.0, false, err.Error())
			return
		}
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			a.emitProgress("error", "Download HTTP error", 0.0, false, fmt.Sprintf("HTTP Status %s", resp.Status))
			return
		}

		contentLength := resp.ContentLength
		if contentLength <= 0 {
			contentLength = 100 * 1024 * 1024
		}

		dbPath := db.GetWritableDBPath()
		dbDir := filepath.Dir(dbPath)
		_ = os.MkdirAll(dbDir, 0755)

		isZip := strings.HasSuffix(strings.ToLower(targetURL), ".zip")
		downloadPath := dbPath + ".tmp"
		if isZip {
			downloadPath = dbPath + ".zip.tmp"
		}

		outFile, err := os.Create(downloadPath)
		if err != nil {
			a.emitProgress("error", "Failed to create temporary file", 0.0, false, err.Error())
			return
		}

		pw := &progressWriter{
			total: contentLength,
			onProgress: func(downloaded, total int64) {
				pct := (float64(downloaded) / float64(total)) * 80.0
				if pct > 80.0 {
					pct = 79.9
				}
				mbDL := float64(downloaded) / (1024 * 1024)
				mbTotal := float64(total) / (1024 * 1024)
				msg := fmt.Sprintf("Downloading database package: %.1f MB / %.1f MB (%.0f%%)", mbDL, mbTotal, pct)
				a.emitProgress("downloading", msg, pct, false, "")
			},
		}

		_, err = io.Copy(outFile, io.TeeReader(resp.Body, pw))
		_ = outFile.Close()

		if err != nil {
			_ = os.Remove(downloadPath)
			a.emitProgress("error", "Download interrupted", 0.0, false, err.Error())
			return
		}

		if isZip {
			a.emitProgress("extracting", "Extracting database from zip package...", 85.0, false, "")
			zr, err := zip.OpenReader(downloadPath)
			if err != nil {
				_ = os.Remove(downloadPath)
				a.emitProgress("error", "Failed to open zip package", 0.0, false, err.Error())
				return
			}

			var targetZipFile *zip.File
			for _, f := range zr.File {
				if strings.HasSuffix(f.Name, ".db") && !strings.Contains(f.Name, "..") {
					targetZipFile = f
					break
				}
			}

			if targetZipFile == nil {
				_ = zr.Close()
				_ = os.Remove(downloadPath)
				a.emitProgress("error", "No .db file found inside zip package", 0.0, false, "")
				return
			}

			extractedTmp := dbPath + ".tmp"
			extractedFile, err := os.Create(extractedTmp)
			if err != nil {
				_ = zr.Close()
				_ = os.Remove(downloadPath)
				a.emitProgress("error", "Failed to create extracted file", 0.0, false, err.Error())
				return
			}

			rc, err := targetZipFile.Open()
			if err != nil {
				_ = extractedFile.Close()
				_ = zr.Close()
				_ = os.Remove(downloadPath)
				a.emitProgress("error", "Failed to read file from zip package", 0.0, false, err.Error())
				return
			}

			written, err := io.Copy(extractedFile, io.LimitReader(rc, maxExtractedDBBytes+1))
			_ = rc.Close()
			_ = extractedFile.Close()
			_ = zr.Close()
			_ = os.Remove(downloadPath)

			if err != nil || written > maxExtractedDBBytes {
				_ = os.Remove(extractedTmp)
				errMsg := "extracted database exceeds maximum allowed size"
				if err != nil {
					errMsg = err.Error()
				}
				a.emitProgress("error", "Extraction interrupted", 0.0, false, errMsg)
				return
			}

			downloadPath = extractedTmp
		}

		a.setDB(nil)

		_ = os.Remove(dbPath)
		if err := os.Rename(downloadPath, dbPath); err != nil {
			a.emitProgress("error", "Failed to finalize database file", 0.0, false, err.Error())
			return
		}

		newDB, err := db.NewDatabase(dbPath)
		if err != nil {
			a.emitProgress("error", "Failed to open downloaded database", 0.0, false, err.Error())
			return
		}
		a.setDB(newDB)

		a.emitProgress("complete", "Database successfully installed and loaded!", 100.0, true, "")
	}()

	return nil
}

func (a *App) StartBuildLocalDB(generateVectors bool) error {
	if !a.dbOpInFlight.CompareAndSwap(false, true) {
		return fmt.Errorf("a database download or build is already in progress")
	}

	go func() {
		defer a.dbOpInFlight.Store(false)

		dbPath := db.GetWritableDBPath()
		appDir := filepath.Dir(dbPath)
		_ = os.MkdirAll(appDir, 0755)
		xmlPath := filepath.Join(appDir, "eldamo-data.xml")

		// Step 1: Refresh XML dataset from upstream when online; fall back to cached local XML when offline
		_, hasLocalXML := os.Stat(xmlPath)
		a.emitProgress("download_xml", "Checking upstream eldamo-data.xml...", 5.0, false, "")
		client := &http.Client{Timeout: 5 * time.Minute}
		resp, err := client.Get(canonicalEldamoXMLURL)
		if err != nil {
			if hasLocalXML != nil {
				a.emitProgress("error", "Failed to download eldamo-data.xml", 0.0, false, err.Error())
				return
			}
			a.emitNotification("info", "Offline: rebuilding database from cached eldamo-data.xml.")
		} else {
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusOK {
				if hasLocalXML != nil {
					a.emitProgress("error", "Failed to download eldamo-data.xml", 0.0, false, fmt.Sprintf("HTTP Status %s", resp.Status))
					return
				}
				a.emitNotification("warning", fmt.Sprintf("Upstream XML unavailable (%s): rebuilding from cached eldamo-data.xml.", resp.Status))
			} else {
				tmpXML := xmlPath + ".tmp"
				outFile, err := os.Create(tmpXML)
				if err != nil {
					a.emitProgress("error", "Failed to save eldamo-data.xml", 0.0, false, err.Error())
					return
				}
				_, copyErr := io.Copy(outFile, resp.Body)
				_ = outFile.Close()
				if copyErr != nil {
					_ = os.Remove(tmpXML)
					if hasLocalXML != nil {
						a.emitProgress("error", "Failed to save eldamo-data.xml", 0.0, false, copyErr.Error())
						return
					}
				} else if err := os.Rename(tmpXML, xmlPath); err != nil {
					_ = os.Remove(tmpXML)
					a.emitProgress("error", "Failed to finalize eldamo-data.xml", 0.0, false, err.Error())
					return
				}
			}
		}

		// Step 2: Parsing XML
		a.emitProgress("parsing", "Parsing Eldamo XML dataset...", 15.0, false, "")
		xmlData, err := os.ReadFile(xmlPath)
		if err != nil {
			a.emitProgress("error", "Failed to read XML dataset", 0.0, false, err.Error())
			return
		}

		words, langs, cats, refs, derivs, cogs, err := parseXMLEntries(xmlData)
		if err != nil {
			a.emitProgress("error", "Failed to parse XML entries", 0.0, false, err.Error())
			return
		}
		elements, inflections, relations, parsedCognates, morphErr := db.ParseLinguisticRelationsXML(xmlData)
		if morphErr != nil {
			a.emitProgress("error", "Failed to parse linguistic relations XML entries", 0.0, false, morphErr.Error())
			return
		}
		sources, srcErr := db.ParseSourcesXML(xmlData)
		if srcErr != nil {
			a.emitProgress("error", "Failed to parse bibliographic source definitions", 0.0, false, srcErr.Error())
			return
		}
		phonRules, soundChanges, phonErr := db.ParsePhonologyXML(xmlData)
		if phonErr != nil {
			a.emitProgress("error", "Failed to parse diachronic phonology rules", 0.0, false, phonErr.Error())
			return
		}
		if len(parsedCognates) > 0 {
			cogs = make([]cogItem, 0, len(parsedCognates))
			for _, c := range parsedCognates {
				cogs = append(cogs, cogItem{PageID: c.PageID, CognateV: c.CognateV, CognateLang: c.CognateLang, RefSource: c.RefSource})
			}
		}

		// Step 3: Building SQLite DB & FTS5
		a.emitProgress("building_fts", fmt.Sprintf("Building SQLite FTS5 index for %d entries...", len(words)), 35.0, false, "")

		a.setDB(nil)
		_ = os.Remove(dbPath)

		sqliteDB, err := sql.Open("sqlite", dbPath)
		if err != nil {
			a.emitProgress("error", "Failed to create SQLite DB", 0.0, false, err.Error())
			return
		}

		schemaSQL := `
		CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);
		CREATE TABLE IF NOT EXISTS languages (id TEXT PRIMARY KEY, name TEXT NOT NULL, era TEXT, display_order INTEGER DEFAULT 0);
		CREATE TABLE IF NOT EXISTS categories (id TEXT PRIMARY KEY, group_id TEXT NOT NULL, group_label TEXT NOT NULL, num TEXT, label TEXT NOT NULL);
		CREATE TABLE IF NOT EXISTS words (
			page_id INTEGER PRIMARY KEY, v TEXT NOT NULL, l TEXT NOT NULL, speech TEXT, gloss TEXT,
			cat TEXT, mark TEXT, stem TEXT, from_v TEXT, tengwar TEXT, orthography TEXT,
			parent_page_id INTEGER, notes_raw TEXT, notes_clean TEXT, search_document TEXT
		);
		CREATE TABLE IF NOT EXISTS word_refs (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source TEXT NOT NULL, v TEXT, gloss TEXT);
		CREATE TABLE IF NOT EXISTS word_derivations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, source_v TEXT NOT NULL, source_lang TEXT, ref_source TEXT);
		CREATE TABLE IF NOT EXISTS word_cognates (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, cognate_v TEXT NOT NULL, cognate_lang TEXT, ref_source TEXT);
		CREATE TABLE IF NOT EXISTS word_elements (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, element_v TEXT NOT NULL, element_lang TEXT NOT NULL, form TEXT, mark TEXT, position INTEGER DEFAULT 0);
		CREATE INDEX IF NOT EXISTS idx_word_elements_page ON word_elements(page_id);
		CREATE INDEX IF NOT EXISTS idx_word_elements_lookup ON word_elements(element_v, element_lang);
		CREATE TABLE IF NOT EXISTS word_inflections (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, form TEXT NOT NULL, surface_v TEXT NOT NULL, ref_source TEXT, gloss TEXT, variant TEXT);
		CREATE INDEX IF NOT EXISTS idx_word_inflections_page ON word_inflections(page_id);
		CREATE TABLE IF NOT EXISTS word_relations (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, rel_type TEXT NOT NULL, target_v TEXT NOT NULL, target_lang TEXT NOT NULL, mark TEXT);
		CREATE INDEX IF NOT EXISTS idx_word_relations_page ON word_relations(page_id);
		CREATE TABLE IF NOT EXISTS sources (prefix TEXT PRIMARY KEY, name TEXT NOT NULL, source_type TEXT, cite TEXT, notes_clean TEXT);
		CREATE TABLE IF NOT EXISTS phonetic_rules (id INTEGER PRIMARY KEY AUTOINCREMENT, rule_page_id INTEGER NOT NULL, lang TEXT NOT NULL, rule_from TEXT NOT NULL, rule_to TEXT NOT NULL, title TEXT NOT NULL);
		CREATE INDEX IF NOT EXISTS idx_phonetic_rules_lookup ON phonetic_rules(lang, rule_to, rule_from);
		CREATE INDEX IF NOT EXISTS idx_phonetic_rules_page ON phonetic_rules(rule_page_id);
		CREATE TABLE IF NOT EXISTS word_sound_changes (id INTEGER PRIMARY KEY AUTOINCREMENT, page_id INTEGER NOT NULL, deriv_source_v TEXT, start_stage TEXT, rule_lang TEXT NOT NULL, rule_from TEXT, rule_to TEXT NOT NULL, result_stage TEXT NOT NULL, step_order INTEGER DEFAULT 0, ref_source TEXT);
		CREATE INDEX IF NOT EXISTS idx_word_sound_changes_page ON word_sound_changes(page_id);
		CREATE INDEX IF NOT EXISTS idx_word_sound_changes_rule ON word_sound_changes(rule_lang, rule_to, rule_from);
		CREATE VIRTUAL TABLE IF NOT EXISTS word_fts USING fts5(v, gloss, notes_clean, content='words', content_rowid=page_id);
		CREATE VIRTUAL TABLE IF NOT EXISTS word_vectors USING vec0(page_id INTEGER PRIMARY KEY, embedding float[768]);
		`
		if _, err := sqliteDB.Exec(schemaSQL); err != nil {
			_ = sqliteDB.Close()
			a.emitProgress("error", "Failed to execute DB schema", 0.0, false, err.Error())
			return
		}

		tx, err := sqliteDB.Begin()
		if err != nil {
			_ = sqliteDB.Close()
			a.emitProgress("error", "Failed to start DB transaction", 0.0, false, err.Error())
			return
		}

		insertErr := func() error {
			metaStmt, err := tx.Prepare("INSERT INTO meta(key, value) VALUES (?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = metaStmt.Close() }()
			metaEntries := [][2]string{
				{"built_at", time.Now().UTC().Format(time.RFC3339)},
				{"word_count", strconv.Itoa(len(words))},
				{"language_count", strconv.Itoa(len(langs))},
			}
			if generateVectors {
				metaEntries = append(metaEntries, [2]string{"embedding_model", "gemini-embedding-2"}, [2]string{"embedding_dimensions", "768"})
			} else {
				metaEntries = append(metaEntries, [2]string{"embedding_model", "none"}, [2]string{"embedding_dimensions", "0"})
			}
			for _, kv := range metaEntries {
				if _, err := metaStmt.Exec(kv[0], kv[1]); err != nil {
					return err
				}
			}

			langStmt, err := tx.Prepare("INSERT INTO languages(id, name, era, display_order) VALUES (?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = langStmt.Close() }()
			for _, l := range langs {
				if _, err := langStmt.Exec(l.ID, l.Name, l.Era, l.DisplayOrder); err != nil {
					return err
				}
			}

			catStmt, err := tx.Prepare("INSERT INTO categories(id, group_id, group_label, num, label) VALUES (?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = catStmt.Close() }()
			for _, c := range cats {
				if _, err := catStmt.Exec(c.ID, c.GroupID, c.GroupLabel, c.Num, c.Label); err != nil {
					return err
				}
			}

			wordStmt, err := tx.Prepare(`INSERT INTO words(page_id, v, l, speech, gloss, cat, mark, stem, from_v, tengwar, orthography, parent_page_id, notes_raw, notes_clean, search_document) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
			if err != nil {
				return err
			}
			defer func() { _ = wordStmt.Close() }()

			ftsStmt, err := tx.Prepare("INSERT INTO word_fts(rowid, v, gloss, notes_clean) VALUES (?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = ftsStmt.Close() }()

			for _, w := range words {
				searchDoc := fmt.Sprintf("title: %s (%s) | text: %s — %s. %s", w.V, w.L, w.Speech, w.Gloss, w.NotesClean)
				if _, err := wordStmt.Exec(w.PageID, w.V, w.L, w.Speech, w.Gloss, w.Cat, w.Mark, w.Stem, w.FromV, w.Tengwar, w.Orthography, w.ParentPageID, w.NotesRaw, w.NotesClean, searchDoc); err != nil {
					return err
				}
				if _, err := ftsStmt.Exec(w.PageID, w.V, w.Gloss, w.NotesClean); err != nil {
					return err
				}
			}

			refStmt, err := tx.Prepare("INSERT INTO word_refs(page_id, source, v, gloss) VALUES (?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = refStmt.Close() }()
			for _, r := range refs {
				if _, err := refStmt.Exec(r.PageID, r.Source, r.V, r.Gloss); err != nil {
					return err
				}
			}

			derivStmt, err := tx.Prepare("INSERT INTO word_derivations(page_id, source_v, source_lang, ref_source) VALUES (?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = derivStmt.Close() }()
			for _, d := range derivs {
				if _, err := derivStmt.Exec(d.PageID, d.SourceV, d.SourceLang, d.RefSource); err != nil {
					return err
				}
			}

			cogStmt, err := tx.Prepare("INSERT INTO word_cognates(page_id, cognate_v, cognate_lang, ref_source) VALUES (?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = cogStmt.Close() }()
			for _, c := range cogs {
				if _, err := cogStmt.Exec(c.PageID, c.CognateV, c.CognateLang, c.RefSource); err != nil {
					return err
				}
			}

			elStmt, err := tx.Prepare("INSERT INTO word_elements(page_id, element_v, element_lang, form, mark, position) VALUES (?, ?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = elStmt.Close() }()
			for _, el := range elements {
				if _, err := elStmt.Exec(el.PageID, el.ElementV, el.ElementLang, el.Form, el.Mark, el.Position); err != nil {
					return err
				}
			}

			infStmt, err := tx.Prepare("INSERT INTO word_inflections(page_id, form, surface_v, ref_source, gloss, variant) VALUES (?, ?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = infStmt.Close() }()
			for _, inf := range inflections {
				if _, err := infStmt.Exec(inf.PageID, inf.Form, inf.SurfaceV, inf.RefSource, inf.Gloss, inf.Variant); err != nil {
					return err
				}
			}

			relStmt, err := tx.Prepare("INSERT INTO word_relations(page_id, rel_type, target_v, target_lang, mark) VALUES (?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = relStmt.Close() }()
			for _, rel := range relations {
				if _, err := relStmt.Exec(rel.PageID, rel.RelType, rel.TargetV, rel.TargetLang, rel.Mark); err != nil {
					return err
				}
			}

			srcStmt, err := tx.Prepare("INSERT OR REPLACE INTO sources(prefix, name, source_type, cite, notes_clean) VALUES (?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = srcStmt.Close() }()
			for _, src := range sources {
				if _, err := srcStmt.Exec(src.Prefix, src.Name, src.SourceType, src.Cite, src.NotesClean); err != nil {
					return err
				}
			}

			prStmt, err := tx.Prepare("INSERT INTO phonetic_rules(rule_page_id, lang, rule_from, rule_to, title) VALUES (?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = prStmt.Close() }()
			for _, pr := range phonRules {
				if _, err := prStmt.Exec(pr.RulePageID, pr.Lang, pr.RuleFrom, pr.RuleTo, pr.Title); err != nil {
					return err
				}
			}

			scStmt, err := tx.Prepare("INSERT INTO word_sound_changes(page_id, deriv_source_v, start_stage, rule_lang, rule_from, rule_to, result_stage, step_order, ref_source) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)")
			if err != nil {
				return err
			}
			defer func() { _ = scStmt.Close() }()
			for _, sc := range soundChanges {
				if _, err := scStmt.Exec(sc.PageID, sc.DerivSourceV, sc.StartStage, sc.RuleLang, sc.RuleFrom, sc.RuleTo, sc.ResultStage, sc.StepOrder, sc.RefSource); err != nil {
					return err
				}
			}

			return tx.Commit()
		}()

		if insertErr != nil {
			_ = tx.Rollback()
			_ = sqliteDB.Close()
			a.emitProgress("error", "Failed to populate SQLite DB", 0.0, false, insertErr.Error())
			return
		}

		// Step 4: Vectors if requested
		apiKey, _ := a.GetAPIKey()
		if generateVectors && apiKey != nil && *apiKey != "" {
			a.emitProgress("embedding", "Generating 768-dim Gemini vector embeddings...", 50.0, false, "")
			embeddings, err := generateGeminiEmbeddingsAsync(a, *apiKey, words)
			if err != nil {
				a.emitProgress("error", "Vector generation failed", 0.0, false, err.Error())
			} else if vecTx, err := sqliteDB.Begin(); err == nil {
				if vecStmt, err := vecTx.Prepare("INSERT INTO word_vectors(page_id, embedding) VALUES (?, ?)"); err == nil {
					for pid, emb := range embeddings {
						rawBytes := serializeFloat32(emb)
						_, _ = vecStmt.Exec(pid, rawBytes)
					}
					_ = vecStmt.Close()
				}
				_ = vecTx.Commit()
			}
		}

		_, _ = sqliteDB.Exec("ANALYZE")
		_, _ = sqliteDB.Exec("VACUUM")
		_ = sqliteDB.Close()

		newDB, err := db.NewDatabase(dbPath)
		if err != nil {
			a.emitProgress("error", "Failed to reload built database", 0.0, false, err.Error())
			return
		}
		a.setDB(newDB)

		a.emitProgress("complete", "Database build complete!", 100.0, true, "")
	}()

	return nil
}

type refItem struct {
	PageID int64
	Source string
	V      string
	Gloss  string
}

type derivItem struct {
	PageID     int64
	SourceV    string
	SourceLang string
	RefSource  string
}

type cogItem struct {
	PageID      int64
	CognateV    string
	CognateLang string
	RefSource   string
}

func parseXMLEntries(content []byte) ([]db.WordEntry, []db.LanguageMeta, []db.Category, []refItem, []derivItem, []cogItem, error) {
	text := string(content)
	lines := strings.Split(text, "\n")

	var langs []db.LanguageMeta
	var cats []db.Category
	var words []db.WordEntry
	var refs []refItem
	var derivs []derivItem
	var cogs []cogItem

	var currentEra string
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "<language-cat") {
			if idx := strings.Index(l, "id=\""); idx != -1 {
				sub := l[idx+4:]
				if end := strings.Index(sub, "\""); end != -1 {
					currentEra = sub[:end]
				}
			}
		} else if strings.HasPrefix(l, "<language ") {
			id := getAttr(l, "id")
			name := getAttr(l, "name")
			ordStr := getAttr(l, "order")
			ord, _ := strconv.Atoi(ordStr)
			if id != "" {
				langs = append(langs, db.LanguageMeta{
					ID:           id,
					Name:         name,
					Era:          currentEra,
					DisplayOrder: ord,
				})
			}
		}
	}

	// Extract <cats> taxonomy
	if catsStart := strings.Index(text, "<cats>"); catsStart != -1 {
		if catsEnd := strings.Index(text[catsStart:], "</cats>"); catsEnd != -1 {
			catsBlock := text[catsStart : catsStart+catsEnd]
			groupBlocks := strings.Split(catsBlock, "<cat-group ")
			for _, gBlock := range groupBlocks[1:] {
				gid := getAttr("<cat-group "+gBlock, "id")
				gLabel := getAttr("<cat-group "+gBlock, "label")
				catLines := strings.Split(gBlock, "<cat ")
				for _, cLine := range catLines[1:] {
					fullCat := "<cat " + cLine
					cid := getAttr(fullCat, "id")
					num := getAttr(fullCat, "num")
					label := getAttr(fullCat, "label")
					if cid != "" && label != "" {
						cats = append(cats, db.Category{
							ID:         cid,
							GroupID:    gid,
							GroupLabel: gLabel,
							Num:        num,
							Label:      label,
						})
					}
				}
			}
		}
	}

	wordBlocks := strings.Split(text, "<word ")
	htmlRegex := regexp.MustCompile(`<[^>]+>`)
	subRefRegex := regexp.MustCompile(`<ref\s+[^>]*source="([^"]+)"[^>]*>`)
	subDerivRegex := regexp.MustCompile(`<deriv\s+[^>]*v="([^"]+)"[^>]*>`)
	subCogRegex := regexp.MustCompile(`<cognate\s+[^>]*v="([^"]+)"[^>]*>`)

	for i, block := range wordBlocks {
		if i == 0 {
			continue
		}
		fullBlock := "<word " + block
		pidStr := getAttr(fullBlock, "page-id")
		v := getAttr(fullBlock, "v")
		l := getAttr(fullBlock, "l")
		if pidStr == "" || v == "" || l == "" {
			continue
		}

		pid, _ := strconv.ParseInt(pidStr, 10, 64)
		speech := getAttr(fullBlock, "speech")
		gloss := getAttr(fullBlock, "gloss")
		cat := getAttr(fullBlock, "cat")
		mark := getAttr(fullBlock, "mark")
		stem := getAttr(fullBlock, "stem")
		fromV := getAttr(fullBlock, "from")
		tengwar := getAttr(fullBlock, "tengwar")
		orthography := getAttr(fullBlock, "orthography")

		notesRaw := ""
		if nStart := strings.Index(fullBlock, "<notes>"); nStart != -1 {
			if nEnd := strings.Index(fullBlock[nStart:], "</notes>"); nEnd != -1 {
				notesRaw = fullBlock[nStart+7 : nStart+nEnd]
			}
		}
		notesClean := strings.Join(strings.Fields(htmlRegex.ReplaceAllString(notesRaw, " ")), " ")

		words = append(words, db.WordEntry{
			PageID:      pid,
			V:           v,
			L:           l,
			Speech:      speech,
			Gloss:       gloss,
			Cat:         cat,
			Mark:        mark,
			Stem:        stem,
			FromV:       fromV,
			Tengwar:     tengwar,
			Orthography: orthography,
			NotesRaw:    notesRaw,
			NotesClean:  notesClean,
		})

		for _, match := range subRefRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				refs = append(refs, refItem{PageID: pid, Source: match[1], V: v, Gloss: gloss})
			}
		}
		for _, match := range subDerivRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				derivs = append(derivs, derivItem{PageID: pid, SourceV: match[1]})
			}
		}
		for _, match := range subCogRegex.FindAllStringSubmatch(fullBlock, -1) {
			if len(match) > 1 {
				cogs = append(cogs, cogItem{PageID: pid, CognateV: match[1]})
			}
		}
	}

	return words, langs, cats, refs, derivs, cogs, nil
}

func getAttr(tag, name string) string {
	pattern := name + "=\""
	idx := strings.Index(tag, pattern)
	if idx == -1 {
		return ""
	}
	start := idx + len(pattern)
	end := strings.Index(tag[start:], "\"")
	if end == -1 {
		return ""
	}
	return tag[start : start+end]
}

func fetchEmbeddingWithRetry(client *http.Client, endpoint, apiKey, text string) ([]float32, error) {
	reqBody := map[string]any{
		"model": "models/gemini-embedding-2",
		"content": map[string]any{
			"parts": []map[string]string{{"text": text}},
		},
		"outputDimensionality": 768,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal embedding request: %w", err)
	}

	backoff := 1 * time.Second
	maxRetries := 5

	for attempt := 1; attempt <= maxRetries; attempt++ {
		req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("create embedding request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		if apiKey != "" {
			req.Header.Set("x-goog-api-key", apiKey)
		}

		resp, err := client.Do(req)
		if err == nil {
			respBytes, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()

			if resp.StatusCode == http.StatusOK {
				var geminiResp struct {
					Embedding struct {
						Values []float32 `json:"values"`
					} `json:"embedding"`
				}
				if err := json.Unmarshal(respBytes, &geminiResp); err == nil && len(geminiResp.Embedding.Values) == 768 {
					return db.NormalizeL2(geminiResp.Embedding.Values), nil
				}
			}

			if resp.StatusCode == 429 || resp.StatusCode == 503 || resp.StatusCode >= 500 {
				time.Sleep(backoff)
				backoff *= 2
				continue
			}

			return nil, fmt.Errorf("HTTP status %d: %s", resp.StatusCode, string(respBytes))
		}

		time.Sleep(backoff)
		backoff *= 2
	}

	return nil, fmt.Errorf("failed after %d attempts", maxRetries)
}

func generateGeminiEmbeddingsAsync(a *App, apiKey string, words []db.WordEntry) (map[int64][]float32, error) {
	result := make(map[int64][]float32)
	var resultMu sync.Mutex

	endpoint := "https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2:embedContent"

	numWorkers := 8
	total := len(words)
	t0 := time.Now()

	type job struct {
		word db.WordEntry
	}
	type res struct {
		pageID int64
		emb    []float32
		err    error
	}

	jobs := make(chan job, total)
	results := make(chan res, total)

	client := &http.Client{Timeout: 30 * time.Second}

	for workerID := 0; workerID < numWorkers; workerID++ {
		go func() {
			for j := range jobs {
				searchDoc := fmt.Sprintf("title: %s (%s) | text: %s — %s. %s", j.word.V, j.word.L, j.word.Speech, j.word.Gloss, j.word.NotesClean)
				emb, err := fetchEmbeddingWithRetry(client, endpoint, apiKey, searchDoc)
				if err != nil {
					results <- res{pageID: j.word.PageID, err: err}
					continue
				}
				results <- res{pageID: j.word.PageID, emb: emb}
			}
		}()
	}

	for _, w := range words {
		jobs <- job{word: w}
	}
	close(jobs)

	completed := 0
	var firstError error

	for i := 0; i < total; i++ {
		r := <-results
		if r.err != nil {
			if firstError == nil {
				firstError = r.err
			}
		} else {
			resultMu.Lock()
			result[r.pageID] = r.emb
			resultMu.Unlock()
		}

		completed++
		if completed%100 == 0 || completed == total {
			pct := 50.0 + (float64(completed)/float64(total))*48.0
			elapsed := time.Since(t0).Seconds()
			rate := float64(completed) / elapsed
			msg := fmt.Sprintf("Embedding entries: %d / %d (%.1f entry/s)", completed, total, rate)
			a.emitProgress("embedding", msg, pct, false, "")
		}
	}

	if len(result) == 0 && firstError != nil {
		return nil, firstError
	}

	return result, nil
}

func serializeFloat32(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		u := math.Float32bits(v)
		binary.LittleEndian.PutUint32(buf[i*4:], u)
	}
	return buf
}

func getConfigDir() string {
	if override := strings.TrimSpace(os.Getenv("ELDAMO_CONFIG_DIR")); override != "" {
		return override
	}
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "."
	}
	return filepath.Join(configDir, "eldamo-app")
}

func (a *App) SetAPIKey(key string) error {
	dir := getConfigDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	keyPath := filepath.Join(dir, "gemini.key")
	return os.WriteFile(keyPath, []byte(strings.TrimSpace(key)), 0600)
}

func (a *App) GetAPIKey() (*string, error) {
	keyPath := filepath.Join(getConfigDir(), "gemini.key")
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, nil
	}
	val := strings.TrimSpace(string(data))
	if val == "" {
		return nil, nil
	}
	return &val, nil
}

func (a *App) SetGeminiModel(model string) error {
	if err := validateGeminiModel(model); err != nil {
		return err
	}
	dir := getConfigDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}
	modelPath := filepath.Join(dir, "gemini-model.txt")
	return os.WriteFile(modelPath, []byte(strings.TrimSpace(model)), 0600)
}

func (a *App) GetGeminiModel() (*string, error) {
	modelPath := filepath.Join(getConfigDir(), "gemini-model.txt")
	data, err := os.ReadFile(modelPath)
	if err != nil {
		return nil, nil
	}
	val := strings.TrimSpace(string(data))
	if val == "" {
		return nil, nil
	}
	return &val, nil
}
