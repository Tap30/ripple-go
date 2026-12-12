package adapters

import "testing"

func TestNoOpLoggerAdapter(t *testing.T) {
	logger := NewNoOpLoggerAdapter()
	logger.Debug("d %s", "x")
	logger.Info("i")
	logger.Warn("w")
	logger.Error("e")
}
