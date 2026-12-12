package ripple

import "github.com/Tap30/ripple-go/adapters"

// NewDefaultHTTPAdapter creates the built-in HTTP adapter.
func NewDefaultHTTPAdapter() HTTPAdapter {
	return adapters.NewNetHTTPAdapter()
}

// NewDefaultLogger creates the default print logger at WARN level.
func NewDefaultLogger() LoggerAdapter {
	return adapters.NewPrintLoggerAdapter(LogLevelWarn)
}
