package ripple

import "github.com/Tap30/ripple-go/adapters"

// NewDefaultHTTPClient creates the built-in HTTP adapter.
func NewDefaultHTTPClient() HTTPAdapter {
	return adapters.NewHTTPClient()
}

// NewDefaultLogger creates the default console logger at WARN level.
func NewDefaultLogger() LoggerAdapter {
	return adapters.NewConsoleLoggerAdapter(LogLevelWarn)
}
