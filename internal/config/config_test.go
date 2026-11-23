package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("COVE_PRIMARY__ENV", "development")
	t.Setenv("COVE_SERVER__PORT", "8080")
	t.Setenv("COVE_SERVER__READ_TIMEOUT", "30")
	t.Setenv("COVE_SERVER__WRITE_TIMEOUT", "30")
	t.Setenv("COVE_SERVER__IDLE_TIMEOUT", "30")
	t.Setenv("COVE_SERVER__CORS_ALLOWED_ORIGINS", "http://localhost")
	t.Setenv("COVE_DATABASE__HOST", "localhost")
	t.Setenv("COVE_DATABASE__PORT", "5432")
	t.Setenv("COVE_DATABASE__USER", "user")
	t.Setenv("COVE_DATABASE__NAME", "db")
	t.Setenv("COVE_DATABASE__SSL_MODE", "disable")
	t.Setenv("COVE_DATABASE__MAX_OPEN_CONNS", "5")
	t.Setenv("COVE_DATABASE__MAX_IDLE_CONNS", "2")
	t.Setenv("COVE_DATABASE__CONN_MAX_LIFETIME", "300")
	t.Setenv("COVE_DATABASE__CONN_MAX_IDLE_TIME", "60")
	t.Setenv("COVE_AUTH__SECRET_KEY", "secret")
	t.Setenv("COVE_AUTH__ENCRYPTION_KEY", "encryption")
	t.Setenv("COVE_REDIS__ADDRESS", "localhost:6379")
	t.Setenv("COVE_INTEGRATION__RESEND_API_KEY", "resend-key")
}

func TestLoadConfigFullEnvironment(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, "development", cfg.Primary.Env)
	assert.Equal(t, "8080", cfg.Server.Port)
	assert.NotNil(t, cfg.Observability)
}

func TestLoadConfigRequiresAuthSecrets(t *testing.T) {
	setRequiredEnv(t)
	_ = os.Unsetenv("COVE_AUTH__SECRET_KEY")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigRequiresResendKey(t *testing.T) {
	setRequiredEnv(t)
	_ = os.Unsetenv("COVE_INTEGRATION__RESEND_API_KEY")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigRejectsInvalidRedisMode(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("COVE_REDIS__MODE", "bogus")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigAppliesObservabilityDefaults(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, "cove", cfg.Observability.ServiceName)
}
