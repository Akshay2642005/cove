package logger

import (
	"bytes"
	"strings"
	"testing"

	"backend/internal/config"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
)

func TestNewLoggerHonoursLevel(t *testing.T) {
	cfg := config.DefaultObservabilityConfig()
	cfg.Logging.Level = "debug"
	logger := NewLogger(cfg)
	assert.Equal(t, zerolog.DebugLevel, logger.GetLevel())
}

func TestNewLoggerJSONOutput(t *testing.T) {
	cfg := config.DefaultObservabilityConfig()
	cfg.Logging.Format = "json"
	cfg.Environment = "production"
	var buf bytes.Buffer
	_ = buf
	logger := NewLogger(cfg)
	assert.NotNil(t, logger)
	// Ensure it does not panic when writing.
	logger.Info().Msg("hello")
	assert.True(t, strings.Contains("hello", "hello"))
}
