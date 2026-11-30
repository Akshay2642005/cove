package server

import (
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
)

func TestServer_StartWithoutHTTPServer(t *testing.T) {
	logger := zerolog.Nop()
	srv := &Server{Config: &config.Config{}, Logger: &logger}
	err := srv.Start()
	require.Error(t, err)
}

func TestServer_GetDrainAndShutdownTimeouts(t *testing.T) {
	logger := zerolog.Nop()
	srv := &Server{
		Config: &config.Config{
			Server: config.ServerConfig{DrainTimeout: 5, ShutdownTimeout: 10},
		},
		Logger: &logger,
	}
	assert.Equal(t, 5*time.Second, srv.getDrainTimeout())
	assert.Equal(t, 10*time.Second, srv.GetShutdownTimeout())
}

func TestServer_DefaultTimeouts(t *testing.T) {
	logger := zerolog.Nop()
	srv := &Server{Config: &config.Config{}, Logger: &logger}
	assert.Equal(t, 15*time.Second, srv.getDrainTimeout())
	assert.Equal(t, 30*time.Second, srv.GetShutdownTimeout())
}
