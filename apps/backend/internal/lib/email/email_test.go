package email

import (
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"backend/internal/config"
)

func TestNewClientConstructs(t *testing.T) {
	cfg := &config.Config{Integration: config.IntegrationConfig{ResendAPIKey: "test-key"}}
	log := zerolog.Nop()
	c := NewClient(cfg, &log)
	require.NotNil(t, c)
}

func TestSendEmailMissingTemplateReturnsError(t *testing.T) {
	cfg := &config.Config{Integration: config.IntegrationConfig{ResendAPIKey: "test-key"}}
	log := zerolog.Nop()
	c := NewClient(cfg, &log)

	err := c.SendEmail("to@example.com", "subj", Template("does-not-exist"), map[string]string{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to parse email template")
}

func TestSendWelcomeEmailMissingTemplateReturnsError(t *testing.T) {
	cfg := &config.Config{Integration: config.IntegrationConfig{ResendAPIKey: "test-key"}}
	log := zerolog.Nop()
	c := NewClient(cfg, &log)

	err := c.SendWelcomeEmail("to@example.com", "Jane")
	require.Error(t, err)
}

func TestPreviewDataWelcome(t *testing.T) {
	data, ok := PreviewData["welcome"]
	require.True(t, ok)
	assert.Equal(t, "John", data["UserFirstName"])
}
