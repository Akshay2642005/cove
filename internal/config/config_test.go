package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("HOOKRELAY_PRIMARY__ENV", "development")
	t.Setenv("HOOKRELAY_SERVER__PORT", "8080")
	t.Setenv("HOOKRELAY_SERVER__READ_TIMEOUT", "30")
	t.Setenv("HOOKRELAY_SERVER__WRITE_TIMEOUT", "30")
	t.Setenv("HOOKRELAY_SERVER__IDLE_TIMEOUT", "30")
	t.Setenv("HOOKRELAY_SERVER__CORS_ALLOWED_ORIGINS", "http://localhost")
	t.Setenv("HOOKRELAY_DATABASE__HOST", "localhost")
	t.Setenv("HOOKRELAY_DATABASE__PORT", "5432")
	t.Setenv("HOOKRELAY_DATABASE__USER", "user")
	t.Setenv("HOOKRELAY_DATABASE__NAME", "db")
	t.Setenv("HOOKRELAY_DATABASE__SSL_MODE", "disable")
	t.Setenv("HOOKRELAY_DATABASE__MAX_OPEN_CONNS", "5")
	t.Setenv("HOOKRELAY_DATABASE__MAX_IDLE_CONNS", "2")
	t.Setenv("HOOKRELAY_DATABASE__CONN_MAX_LIFETIME", "300")
	t.Setenv("HOOKRELAY_DATABASE__CONN_MAX_IDLE_TIME", "60")
	t.Setenv("HOOKRELAY_AUTH__SECRET_KEY", "secret")
	t.Setenv("HOOKRELAY_AUTH__ENCRYPTION_KEY", "encryption")
	t.Setenv("HOOKRELAY_REDIS__ADDRESS", "localhost:6379")
	t.Setenv("HOOKRELAY_INTEGRATION__RESEND_API_KEY", "resend-key")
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
	_ = os.Unsetenv("HOOKRELAY_AUTH__SECRET_KEY")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigRequiresResendKey(t *testing.T) {
	setRequiredEnv(t)
	_ = os.Unsetenv("HOOKRELAY_INTEGRATION__RESEND_API_KEY")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigRejectsInvalidRedisMode(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("HOOKRELAY_REDIS__MODE", "bogus")
	_, err := LoadConfig()
	assert.Error(t, err)
}

func TestLoadConfigAppliesObservabilityDefaults(t *testing.T) {
	setRequiredEnv(t)
	cfg, err := LoadConfig()
	require.NoError(t, err)
	assert.Equal(t, "hookrelay", cfg.Observability.ServiceName)
}
