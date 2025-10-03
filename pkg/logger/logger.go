package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gge-service/internal/config"
)

// Logger wraps the standard log package with configurable levels
type Logger struct {
	*log.Logger
	level LogLevel
	file  *os.File
}

// LogLevel represents the severity level of log messages
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// ParseLogLevel converts string to LogLevel
func ParseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return DEBUG
	case "info":
		return INFO
	case "warn", "warning":
		return WARN
	case "error":
		return ERROR
	default:
		return INFO
	}
}

// New creates a new logger instance
func New(cfg *config.Config) (*Logger, error) {
	// Create log directory if it doesn't exist
	// If log file path is relative, use config directory
	logPath := cfg.Log.File
	if !filepath.IsAbs(logPath) {
		configDir, _ := os.UserConfigDir()
		logPath = filepath.Join(configDir, "GGE", logPath)
	}

	logDir := filepath.Dir(logPath)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create log directory: %w", err)
	}

	// Update config with absolute path for consistency
	cfg.Log.File = logPath

	// Open log file
	file, err := os.OpenFile(cfg.Log.File, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// Create multi-writer to write to both file and stdout
	multiWriter := io.MultiWriter(file, os.Stdout)

	// Create logger
	logger := log.New(multiWriter, "", log.LstdFlags|log.Lshortfile)

	return &Logger{
		Logger: logger,
		level:  ParseLogLevel(cfg.Log.Level),
		file:   file,
	}, nil
}

// Close closes the logger and underlying file
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Debug logs a message at debug level
func (l *Logger) Debug(v ...interface{}) {
	if l.level <= DEBUG {
		l.Logger.Output(2, fmt.Sprintf("[DEBUG] %s", fmt.Sprint(v...)))
	}
}

// Debugf logs a formatted message at debug level
func (l *Logger) Debugf(format string, v ...interface{}) {
	if l.level <= DEBUG {
		l.Logger.Output(2, fmt.Sprintf("[DEBUG] %s", fmt.Sprintf(format, v...)))
	}
}

// Info logs a message at info level
func (l *Logger) Info(v ...interface{}) {
	if l.level <= INFO {
		l.Logger.Output(2, fmt.Sprintf("[INFO] %s", fmt.Sprint(v...)))
	}
}

// Infof logs a formatted message at info level
func (l *Logger) Infof(format string, v ...interface{}) {
	if l.level <= INFO {
		l.Logger.Output(2, fmt.Sprintf("[INFO] %s", fmt.Sprintf(format, v...)))
	}
}

// Warn logs a message at warn level
func (l *Logger) Warn(v ...interface{}) {
	if l.level <= WARN {
		l.Logger.Output(2, fmt.Sprintf("[WARN] %s", fmt.Sprint(v...)))
	}
}

// Warnf logs a formatted message at warn level
func (l *Logger) Warnf(format string, v ...interface{}) {
	if l.level <= WARN {
		l.Logger.Output(2, fmt.Sprintf("[WARN] %s", fmt.Sprintf(format, v...)))
	}
}

// Error logs a message at error level
func (l *Logger) Error(v ...interface{}) {
	if l.level <= ERROR {
		l.Logger.Output(2, fmt.Sprintf("[ERROR] %s", fmt.Sprint(v...)))
	}
}

// Errorf logs a formatted message at error level
func (l *Logger) Errorf(format string, v ...interface{}) {
	if l.level <= ERROR {
		l.Logger.Output(2, fmt.Sprintf("[ERROR] %s", fmt.Sprintf(format, v...)))
	}
}

// Fatal logs a message at error level and calls os.Exit(1)
func (l *Logger) Fatal(v ...interface{}) {
	l.Logger.Output(2, fmt.Sprintf("[FATAL] %s", fmt.Sprint(v...)))
	os.Exit(1)
}

// Fatalf logs a formatted message at error level and calls os.Exit(1)
func (l *Logger) Fatalf(format string, v ...interface{}) {
	l.Logger.Output(2, fmt.Sprintf("[FATAL] %s", fmt.Sprintf(format, v...)))
	os.Exit(1)
}

// SetLevel sets the minimum log level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// GetLevel returns the current log level
func (l *Logger) GetLevel() LogLevel {
	return l.level
}
