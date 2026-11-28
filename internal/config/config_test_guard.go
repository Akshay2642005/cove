package config

import "testing"

func TestConfig_ProductionRejectsAllowedPrivateCIDRs(t *testing.T) {
	cfg := &Config{
		Primary:  Primary{Env: "production"},
		Delivery: DeliveryConfig{AllowedPrivateCIDRs: []string{"127.0.0.1/32"}},
	}
	// Minimal fields to pass validation except guard.
	cfg.Server = ServerConfig{Port: "8080", ReadTimeout: 1, WriteTimeout: 1, IdleTimeout: 1, CORSAllowedOrigins: []string{"*"}}
	cfg.Database = DatabaseConfig{Host: "localhost", Port: 5432, User: "u", Name: "d", SSLMode: "disable", MaxOpenConns: 1, MaxIdleConns: 1, ConnMaxLifetime: 1, ConnMaxIdleTime: 1}
	cfg.Auth = AuthConfig{SecretKey: "s", EncryptionKey: "e"}
	cfg.Redis = RedisConfig{Address: "localhost:6379", Mode: "single"}
	cfg.Integration = IntegrationConfig{ResendAPIKey: "k"}
	cfg.Observability = DefaultObservabilityConfig()
	cfg.Delivery = NormalizeDeliveryConfig(cfg.Delivery)

	err := validateConfig(cfg)
	if err == nil {
		t.Fatal("expected production guard error")
	}
}
