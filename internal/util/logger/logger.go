package logger

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// Logger wraps logrus.Logger with additional context support
type Logger struct {
	*logrus.Logger
}

// NewLogger creates a new logger instance
func NewLogger() *Logger {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: time.RFC3339,
	})

	return &Logger{Logger: logger}
}

// WithContext adds context information to log entries
func (l *Logger) WithContext(ctx context.Context) *logrus.Entry {
	// In a real implementation, extract request ID or user ID from context
	return l.WithFields(logrus.Fields{
		"timestamp": time.Now().UTC(),
	})
}

// StartTransactionWithFuncName creates a logger entry with transaction context
func StartTransactionWithFuncName(w http.ResponseWriter, r *http.Request) context.Context {
	logger := NewLogger()
	entry := logger.WithFields(logrus.Fields{
		"method":     r.Method,
		"path":       r.URL.Path,
		"remote_ip":  r.RemoteAddr,
		"user_agent": r.UserAgent(),
		"timestamp":  time.Now().UTC(),
	})

	// Add request ID to context (simplified)
	ctx := context.WithValue(r.Context(), "request_id", "req-123")

	entry.Info("Request started")
	return ctx
}

// Info logs an info message with context
func Info(ctx context.Context, args ...interface{}) {
	if logger := getLoggerFromContext(ctx); logger != nil {
		logger.Info(args...)
	}
}

// Error logs an error message with context
func Error(ctx context.Context, args ...interface{}) {
	if logger := getLoggerFromContext(ctx); logger != nil {
		logger.Error(args...)
	}
}

// Warn logs a warning message with context
func Warn(ctx context.Context, args ...interface{}) {
	if logger := getLoggerFromContext(ctx); logger != nil {
		logger.Warn(args...)
	}
}

// getLoggerFromContext extracts logger from context (simplified)
func getLoggerFromContext(ctx context.Context) *logrus.Entry {
	// In real implementation, store logger in context
	return logrus.NewEntry(logrus.New())
}
