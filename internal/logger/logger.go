package logger

import (
	"encoding/json"
	"io"
	"time"
)

// Logger writes structured JSON Lines logs
type Logger struct {
	writer io.Writer
}

// New creates a new Logger that writes to the given writer
func New(w io.Writer) *Logger {
	return &Logger{writer: w}
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp  string                 `json:"timestamp"`
	API        string                 `json:"api"`
	APIGroup   string                 `json:"api_group"`
	Method     string                 `json:"method"`
	URL        string                 `json:"url"`
	StatusCode int                    `json:"status_code,omitempty"`
	DurationMs int64                  `json:"duration_ms"`
	Success    bool                   `json:"success"`
	Response   map[string]interface{} `json:"response,omitempty"`
	Error      string                 `json:"error,omitempty"`
}

// LogSuccess logs a successful API call
func (l *Logger) LogSuccess(api, apiGroup, method, url string, statusCode int, duration time.Duration, response map[string]interface{}) {
	entry := LogEntry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		API:        api,
		APIGroup:   apiGroup,
		Method:     method,
		URL:        url,
		StatusCode: statusCode,
		DurationMs: duration.Milliseconds(),
		Success:    true,
		Response:   response,
	}

	l.write(entry)
}

// LogError logs a failed API call
func (l *Logger) LogError(api, apiGroup, method, url string, statusCode int, duration time.Duration, errMsg string) {
	entry := LogEntry{
		Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
		API:        api,
		APIGroup:   apiGroup,
		Method:     method,
		URL:        url,
		DurationMs: duration.Milliseconds(),
		Success:    false,
		Error:      errMsg,
	}

	// Only include status code if non-zero (network errors have no status)
	if statusCode > 0 {
		entry.StatusCode = statusCode
	}

	l.write(entry)
}

// write encodes and writes a log entry as JSON Lines
func (l *Logger) write(entry LogEntry) {
	data, _ := json.Marshal(entry)
	l.writer.Write(data)
	l.writer.Write([]byte("\n"))
}
