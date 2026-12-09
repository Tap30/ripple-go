package adapters

import (
	"fmt"
	"log"
	"strings"
)

// ConsoleLoggerAdapter implements LoggerAdapter using the standard log package.
type ConsoleLoggerAdapter struct {
	level LogLevel
}

// NewConsoleLoggerAdapter creates a console logger. Defaults to WARN when an
// empty or unknown level is given.
func NewConsoleLoggerAdapter(level LogLevel) *ConsoleLoggerAdapter {
	switch level {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError, LogLevelNone:
	default:
		level = LogLevelWarn
	}
	return &ConsoleLoggerAdapter{level: level}
}

var levelOrder = map[LogLevel]int{
	LogLevelDebug: 0,
	LogLevelInfo:  1,
	LogLevelWarn:  2,
	LogLevelError: 3,
}

func (c *ConsoleLoggerAdapter) shouldLog(level LogLevel) bool {
	if c.level == LogLevelNone {
		return false
	}
	return levelOrder[level] >= levelOrder[c.level]
}

// Debug logs a debug message.
func (c *ConsoleLoggerAdapter) Debug(message string, args ...any) {
	if c.shouldLog(LogLevelDebug) {
		log.Print("[Ripple] DEBUG " + formatMessage(message, args))
	}
}

// Info logs an info message.
func (c *ConsoleLoggerAdapter) Info(message string, args ...any) {
	if c.shouldLog(LogLevelInfo) {
		log.Print("[Ripple] INFO " + formatMessage(message, args))
	}
}

// Warn logs a warning message.
func (c *ConsoleLoggerAdapter) Warn(message string, args ...any) {
	if c.shouldLog(LogLevelWarn) {
		log.Print("[Ripple] WARN " + formatMessage(message, args))
	}
}

// Error logs an error message.
func (c *ConsoleLoggerAdapter) Error(message string, args ...any) {
	if c.shouldLog(LogLevelError) {
		log.Print("[Ripple] ERROR " + formatMessage(message, args))
	}
}

func formatMessage(message string, args []any) string {
	if len(args) == 0 {
		return message
	}
	if hasVerb(message) {
		return fmt.Sprintf(message, args...)
	}

	parts := make([]string, 0, len(args)+1)
	parts = append(parts, message)
	for _, arg := range args {
		parts = append(parts, fmt.Sprint(arg))
	}
	return strings.Join(parts, " ")
}

func hasVerb(message string) bool {
	for i := 0; i < len(message)-1; i++ {
		if message[i] == '%' {
			return true
		}
	}
	return false
}
