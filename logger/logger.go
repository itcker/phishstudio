package logger

import (
	"io"
	"os"
	"sync"

	"github.com/sirupsen/logrus"
)

// Logger is the main logger that is abstracted in this package.
// It is exported here for use with gorm.
var Logger *logrus.Logger

// LogEntry represents a single log entry for the web UI.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Message   string `json:"message"`
}

// logBuffer is a ring buffer that stores recent log entries.
const maxLogEntries = 500

var logBuffer struct {
	sync.RWMutex
	entries []LogEntry
}

// bufferHook is a logrus hook that captures log entries into memory.
type bufferHook struct{}

func (h *bufferHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *bufferHook) Fire(entry *logrus.Entry) error {
	e := LogEntry{
		Timestamp: entry.Time.Format("2006-01-02 15:04:05"),
		Level:     entry.Level.String(),
		Message:   entry.Message,
	}
	logBuffer.Lock()
	logBuffer.entries = append(logBuffer.entries, e)
	if len(logBuffer.entries) > maxLogEntries {
		logBuffer.entries = logBuffer.entries[len(logBuffer.entries)-maxLogEntries:]
	}
	logBuffer.Unlock()
	return nil
}

// GetLogEntries returns the last N log entries.
func GetLogEntries(limit int) []LogEntry {
	logBuffer.RLock()
	defer logBuffer.RUnlock()
	total := len(logBuffer.entries)
	if limit <= 0 || limit > total {
		limit = total
	}
	start := total - limit
	result := make([]LogEntry, limit)
	copy(result, logBuffer.entries[start:])
	return result
}

// GetLogEntriesSince returns log entries after the given timestamp.
func GetLogEntriesSince(since string) []LogEntry {
	logBuffer.RLock()
	defer logBuffer.RUnlock()
	var result []LogEntry
	for _, e := range logBuffer.entries {
		if e.Timestamp > since {
			result = append(result, e)
		}
	}
	return result
}

// Config represents configuration details for logging.
type Config struct {
	Filename string `json:"filename"`
	Level    string `json:"level"`
}

func init() {
	Logger = logrus.New()
	Logger.Formatter = &logrus.TextFormatter{DisableColors: true}
	Logger.AddHook(&bufferHook{})
}

// Setup configures the logger based on options in the config.json.
func Setup(config *Config) error {
	var err error
	// Set up logging level
	level := logrus.InfoLevel
	if config.Level != "" {
		level, err = logrus.ParseLevel(config.Level)
		if err != nil {
			return err
		}
	}
	Logger.SetLevel(level)
	// Set up logging to a file if specified in the config
	logFile := config.Filename
	if logFile != "" {
		f, err := os.OpenFile(logFile, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0644)
		if err != nil {
			return err
		}
		mw := io.MultiWriter(os.Stderr, f)
		Logger.Out = mw
	}
	return nil
}

// Debug logs a debug message
func Debug(args ...interface{}) {
	Logger.Debug(args...)
}

// Debugf logs a formatted debug messsage
func Debugf(format string, args ...interface{}) {
	Logger.Debugf(format, args...)
}

// Info logs an informational message
func Info(args ...interface{}) {
	Logger.Info(args...)
}

// Infof logs a formatted informational message
func Infof(format string, args ...interface{}) {
	Logger.Infof(format, args...)
}

// Error logs an error message
func Error(args ...interface{}) {
	Logger.Error(args...)
}

// Errorf logs a formatted error message
func Errorf(format string, args ...interface{}) {
	Logger.Errorf(format, args...)
}

// Warn logs a warning message
func Warn(args ...interface{}) {
	Logger.Warn(args...)
}

// Warnf logs a formatted warning message
func Warnf(format string, args ...interface{}) {
	Logger.Warnf(format, args...)
}

// Fatal logs a fatal error message
func Fatal(args ...interface{}) {
	Logger.Fatal(args...)
}

// Fatalf logs a formatted fatal error message
func Fatalf(format string, args ...interface{}) {
	Logger.Fatalf(format, args...)
}

// WithFields returns a new log enty with the provided fields
func WithFields(fields logrus.Fields) *logrus.Entry {
	return Logger.WithFields(fields)
}

// Writer returns the current logging writer
func Writer() *io.PipeWriter {
	return Logger.Writer()
}
