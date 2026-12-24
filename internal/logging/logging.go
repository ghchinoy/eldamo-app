package logging

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	wailslogger "github.com/wailsapp/wails/v2/pkg/logger"
)

const (
	defaultMaxLogBytes = 2 * 1024 * 1024 // 2 MiB per log file
	defaultMaxBackups  = 2
	redactedValue      = "[REDACTED]"
)

var (
	googleAPIKeyRe = regexp.MustCompile(`AIza[0-9A-Za-z_-]{20,}`)
	bearerTokenRe  = regexp.MustCompile(`(?i)(bearer\s+)[0-9A-Za-z._~+/-]+=*`)
	apiKeyHeaderRe = regexp.MustCompile(`(?i)(x-goog-api-key["':=\s]+)[^\s"',}]+`)
	sensitiveKeys  = []string{"key", "token", "secret", "password", "auth", "credential"}
)

// RedactString scrubs API keys and bearer tokens from free-form log strings.
func RedactString(s string) string {
	if s == "" {
		return s
	}
	s = googleAPIKeyRe.ReplaceAllString(s, redactedValue)
	s = bearerTokenRe.ReplaceAllString(s, "${1}"+redactedValue)
	s = apiKeyHeaderRe.ReplaceAllString(s, "${1}"+redactedValue)
	return s
}

func isSensitiveKey(key string) bool {
	lower := strings.ToLower(key)
	for _, token := range sensitiveKeys {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

// ReplaceAttr is a slog.HandlerOptions ReplaceAttr callback that guarantees
// secrets and API keys are never persisted to disk or stderr.
func ReplaceAttr(_ []string, a slog.Attr) slog.Attr {
	if isSensitiveKey(a.Key) {
		return slog.String(a.Key, redactedValue)
	}
	if a.Value.Kind() == slog.KindString {
		return slog.String(a.Key, RedactString(a.Value.String()))
	}
	if a.Key == slog.MessageKey {
		return slog.String(a.Key, RedactString(a.Value.String()))
	}
	return a
}

// ParseLevel converts ELDAMO_LOG_LEVEL into a slog.Level (default: Info).
func ParseLevel(raw string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "debug", "trace":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// RotatingFileWriter is a concurrency-safe size-bounded log file writer.
type RotatingFileWriter struct {
	mu         sync.Mutex
	path       string
	maxBytes   int64
	maxBackups int
	file       *os.File
	size       int64
}

// NewRotatingFileWriter opens or creates path (0600) and rotates when exceeding maxBytes.
func NewRotatingFileWriter(path string, maxBytes int64, maxBackups int) (*RotatingFileWriter, error) {
	if maxBytes <= 0 {
		maxBytes = defaultMaxLogBytes
	}
	if maxBackups < 0 {
		maxBackups = defaultMaxBackups
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create log directory: %w", err)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("open log file: %w", err)
	}
	var currentSize int64
	if info, statErr := f.Stat(); statErr == nil {
		currentSize = info.Size()
	}
	return &RotatingFileWriter{
		path:       path,
		maxBytes:   maxBytes,
		maxBackups: maxBackups,
		file:       f,
		size:       currentSize,
	}, nil
}

// Path returns the active log file path.
func (w *RotatingFileWriter) Path() string {
	return w.path
}

// Write appends p to the active log file, rotating when maxBytes would be exceeded.
func (w *RotatingFileWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return 0, io.ErrClosedPipe
	}
	if w.size+int64(len(p)) > w.maxBytes && w.size > 0 {
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *RotatingFileWriter) rotateLocked() error {
	if w.file != nil {
		_ = w.file.Close()
		w.file = nil
	}
	for i := w.maxBackups; i >= 1; i-- {
		dst := fmt.Sprintf("%s.%d", w.path, i)
		if i == w.maxBackups {
			_ = os.Remove(dst)
		}
		var src string
		if i == 1 {
			src = w.path
		} else {
			src = fmt.Sprintf("%s.%d", w.path, i-1)
		}
		if _, err := os.Stat(src); err == nil {
			_ = os.Rename(src, dst)
		}
	}
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	w.file = f
	w.size = 0
	return nil
}

// Close flushes and closes the underlying file.
func (w *RotatingFileWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}

// ReadTail returns up to maxLines most recent lines from path (redacted).
func ReadTail(path string, maxLines int) ([]string, error) {
	if path == "" || maxLines <= 0 {
		return nil, nil
	}
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer func() { _ = f.Close() }()

	ring := make([]string, 0, maxLines)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := RedactString(scanner.Text())
		if len(ring) < maxLines {
			ring = append(ring, line)
		} else {
			copy(ring, ring[1:])
			ring[maxLines-1] = line
		}
	}
	if err := scanner.Err(); err != nil {
		return ring, err
	}
	return ring, nil
}

// multiHandler fans out slog records to multiple underlying handlers.
type multiHandler struct {
	handlers []slog.Handler
}

func (m *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	var firstErr error
	for _, h := range m.handlers {
		if h.Enabled(ctx, r.Level) {
			if err := h.Handle(ctx, r.Clone()); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	return firstErr
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: next}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	next := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		next[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: next}
}

// LoggerBundle holds the structured slog.Logger and optional rotating file sink.
type LoggerBundle struct {
	Logger  *slog.Logger
	LogPath string
	Level   slog.Level
	file    *RotatingFileWriter
}

// Setup creates a structured logger writing JSONL to <logDir>/eldamo.log (when
// logDir != "") and human-readable text to stderrOut (when non-nil).
func Setup(logDir string, level slog.Level, stderrOut io.Writer) *LoggerBundle {
	opts := &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: ReplaceAttr,
	}

	var handlers []slog.Handler
	var rot *RotatingFileWriter
	var logPath string

	if logDir != "" {
		candidate := filepath.Join(logDir, "eldamo.log")
		if w, err := NewRotatingFileWriter(candidate, defaultMaxLogBytes, defaultMaxBackups); err == nil {
			rot = w
			logPath = candidate
			handlers = append(handlers, slog.NewJSONHandler(w, opts))
		}
	}
	if stderrOut != nil {
		handlers = append(handlers, slog.NewTextHandler(stderrOut, opts))
	}
	if len(handlers) == 0 {
		handlers = append(handlers, slog.NewTextHandler(io.Discard, opts))
	}

	var handler slog.Handler
	if len(handlers) == 1 {
		handler = handlers[0]
	} else {
		handler = &multiHandler{handlers: handlers}
	}

	return &LoggerBundle{
		Logger:  slog.New(handler),
		LogPath: logPath,
		Level:   level,
		file:    rot,
	}
}

// Close closes the underlying rotating file if open.
func (b *LoggerBundle) Close() error {
	if b == nil || b.file == nil {
		return nil
	}
	return b.file.Close()
}

// WailsLogger adapts a *slog.Logger to Wails v2's logger.Logger interface.
type WailsLogger struct {
	logger *slog.Logger
}

// NewWailsLogger returns a Wails-compatible logger forwarding into l.
func NewWailsLogger(l *slog.Logger) wailslogger.Logger {
	if l == nil {
		l = slog.Default()
	}
	return &WailsLogger{logger: l.With("component", "wails")}
}

func (w *WailsLogger) Print(message string)   { w.logger.Info(RedactString(message)) }
func (w *WailsLogger) Trace(message string)   { w.logger.Debug(RedactString(message), "wails_level", "trace") }
func (w *WailsLogger) Debug(message string)   { w.logger.Debug(RedactString(message)) }
func (w *WailsLogger) Info(message string)    { w.logger.Info(RedactString(message)) }
func (w *WailsLogger) Warning(message string) { w.logger.Warn(RedactString(message)) }
func (w *WailsLogger) Error(message string)   { w.logger.Error(RedactString(message)) }
func (w *WailsLogger) Fatal(message string)   { w.logger.Error(RedactString(message), "fatal", true) }
