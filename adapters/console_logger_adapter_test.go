package adapters

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	buffer := &bytes.Buffer{}
	flags := log.Flags()
	prefix := log.Prefix()
	output := log.Writer()
	log.SetOutput(buffer)
	t.Cleanup(func() {
		log.SetOutput(output)
		log.SetFlags(flags)
		log.SetPrefix(prefix)
	})
	return buffer
}

func TestConsoleLoggerAdapter(t *testing.T) {
	t.Run("should log at or above the configured level", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelWarn)
		logger.Debug("debug")
		logger.Info("info")
		logger.Warn("warn")
		logger.Error("error")

		output := buffer.String()
		if strings.Contains(output, "debug") || strings.Contains(output, "info") {
			t.Fatalf("unexpected lower-level logs: %q", output)
		}
		if !strings.Contains(output, "warn") || !strings.Contains(output, "error") {
			t.Fatalf("expected warn and error logs: %q", output)
		}
	})

	t.Run("should log everything at debug level", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelDebug)
		logger.Debug("debug")
		logger.Info("info")
		if !strings.Contains(buffer.String(), "debug") || !strings.Contains(buffer.String(), "info") {
			t.Fatalf("unexpected output %q", buffer.String())
		}
	})

	t.Run("should not log when level is none", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelNone)
		logger.Debug("d")
		logger.Info("i")
		logger.Warn("w")
		logger.Error("e")
		if buffer.String() != "" {
			t.Fatalf("expected no output, got %q", buffer.String())
		}
	})

	t.Run("should default unknown levels to warn", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevel("weird"))
		logger.Info("info")
		logger.Warn("warn")
		if strings.Contains(buffer.String(), "info") || !strings.Contains(buffer.String(), "warn") {
			t.Fatalf("unexpected output %q", buffer.String())
		}
	})

	t.Run("should format without arguments", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelInfo)
		logger.Info("plain")
		if !strings.Contains(buffer.String(), "plain") {
			t.Fatalf("unexpected output %q", buffer.String())
		}
	})

	t.Run("should format a single string argument", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelInfo)
		logger.Info("message", "detail")
		if !strings.Contains(buffer.String(), "message detail") {
			t.Fatalf("unexpected output %q", buffer.String())
		}
	})

	t.Run("should format verbs and multiple arguments", func(t *testing.T) {
		buffer := captureLog(t)
		logger := NewConsoleLoggerAdapter(LogLevelInfo)
		logger.Info("value %d", 1)
		logger.Info("values", 1, 2)
		output := buffer.String()
		if !strings.Contains(output, "value 1") || !strings.Contains(output, "values 1 2") {
			t.Fatalf("unexpected output %q", output)
		}
	})
}
