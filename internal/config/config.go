package config

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
	"github.com/rs/zerolog"
)

type Config struct {
	Primary       Primary              `koanf:"primary" validate:"required"`
	Server        ServerConfig         `koanf:"server" validate:"required"`
	Database      DatabaseConfig       `koanf:"database" validate:"required"`
	Auth          AuthConfig           `koanf:"auth" validate:"required"`
	Redis         RedisConfig          `koanf:"redis" validate:"required"`
	Integration   IntegrationConfig    `koanf:"integration" validate:"required"`
	Delivery      DeliveryConfig       `koanf:"delivery"`
	Observability *ObservabilityConfig `koanf:"observability"`
}

type Primary struct {
	Env string `koanf:"env" validate:"required"`
}

type ServerConfig struct {
	Port               string            `koanf:"port" validate:"required"`
	ReadTimeout        int               `koanf:"read_timeout" validate:"required"`
	WriteTimeout       int               `koanf:"write_timeout" validate:"required"`
	IdleTimeout        int               `koanf:"idle_timeout" validate:"required"`
	CORSAllowedOrigins []string          `koanf:"cors_allowed_origins" validate:"required"`
	RateLimit          RateLimitConfig   `koanf:"rate_limit"`
	Idempotency        IdempotencyConfig `koanf:"idempotency"`
	ShutdownTimeout    int               `koanf:"shutdown_timeout"`
	DrainTimeout       int               `koanf:"drain_timeout"`
	Compression        bool              `koanf:"compression"`
	RequestTimeout     int               `koanf:"request_timeout"`
	SecurityHSTS       int               `koanf:"security_hsts"`
	RequestBodyLog     bool              `koanf:"request_body_log"`
}

type RateLimitConfig struct {
	Enabled   bool          `koanf:"enabled"`
	Window    time.Duration `koanf:"window"`
	Max       int           `koanf:"max"`
	KeyPrefix string        `koanf:"key_prefix"`
	ByUser    bool          `koanf:"by_user"`
}

type IdempotencyConfig struct {
	Enabled   bool          `koanf:"enabled"`
	TTL       time.Duration `koanf:"ttl"`
	KeyPrefix string        `koanf:"key_prefix"`
	SkipPaths []string      `koanf:"skip_paths"`
}

type DatabaseConfig struct {
	Host              string `koanf:"host" validate:"required"`
	Port              int    `koanf:"port" validate:"required"`
	User              string `koanf:"user" validate:"required"`
	Password          string `koanf:"password"`
	Name              string `koanf:"name" validate:"required"`
	SSLMode           string `koanf:"ssl_mode" validate:"required"`
	MaxOpenConns      int    `koanf:"max_open_conns" validate:"required"`
	MaxIdleConns      int    `koanf:"max_idle_conns" validate:"required"`
	ConnMaxLifetime   int    `koanf:"conn_max_lifetime" validate:"required"`
	ConnMaxIdleTime   int    `koanf:"conn_max_idle_time" validate:"required"`
	AutoMigrate       bool   `koanf:"auto_migrate"`
	ConnectRetries    int    `koanf:"connect_retries"`
	ConnectRetryDelay int    `koanf:"connect_retry_delay"`
}

type RedisConfig struct {
	Address         string        `koanf:"address" validate:"required"`
	Mode            string        `koanf:"mode"` // single | cluster | sentinel
	Username        string        `koanf:"username"`
	Password        string        `koanf:"password"`
	DB              int           `koanf:"db"`
	TLSEnabled      bool          `koanf:"tls_enabled"`
	TLSSkipVerify   bool          `koanf:"tls_skip_verify"`
	PoolSize        int           `koanf:"pool_size"`
	MinIdleConns    int           `koanf:"min_idle_conns"`
	DialTimeout     time.Duration `koanf:"dial_timeout"`
	ReadTimeout     time.Duration `koanf:"read_timeout"`
	WriteTimeout    time.Duration `koanf:"write_timeout"`
	MaxRetries      int           `koanf:"max_retries"`
	MinRetryBackoff time.Duration `koanf:"min_retry_backoff"`
	MaxRetryBackoff time.Duration `koanf:"max_retry_backoff"`
	KeyPrefix       string        `koanf:"key_prefix"`
	DefaultTTL      time.Duration `koanf:"default_ttl"`
}

// TLSConfig builds a TLS configuration for Redis with the SNI server name set
// from the configured address. Azure Managed Redis rejects handshakes that omit
// ServerName even when certificate verification is otherwise enabled.
func (c RedisConfig) TLSConfig() *tls.Config {
	serverName := c.Address
	if idx := strings.IndexByte(serverName, ','); idx >= 0 {
		serverName = serverName[:idx]
	}
	if host, _, err := net.SplitHostPort(serverName); err == nil {
		serverName = host
	}
	return &tls.Config{
		ServerName:         serverName,
		InsecureSkipVerify: c.TLSSkipVerify,
	}
}

func DefaultRedisConfig() RedisConfig {
	return RedisConfig{
		Mode:            "single",
		PoolSize:        10,
		MinIdleConns:    5,
		DialTimeout:     5 * time.Second,
		ReadTimeout:     3 * time.Second,
		WriteTimeout:    3 * time.Second,
		MaxRetries:      3,
		MinRetryBackoff: 100 * time.Millisecond,
		MaxRetryBackoff: 3 * time.Second,
		DefaultTTL:      5 * time.Minute,
	}
}

func mergeRedisWithDefaults(cfg *RedisConfig, def RedisConfig) {
	if cfg.Mode == "" {
		cfg.Mode = def.Mode
	}
	if cfg.PoolSize == 0 {
		cfg.PoolSize = def.PoolSize
	}
	if cfg.MinIdleConns == 0 {
		cfg.MinIdleConns = def.MinIdleConns
	}
	if cfg.DialTimeout == 0 {
		cfg.DialTimeout = def.DialTimeout
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = def.ReadTimeout
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = def.WriteTimeout
	}
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = def.MaxRetries
	}
	if cfg.MinRetryBackoff == 0 {
		cfg.MinRetryBackoff = def.MinRetryBackoff
	}
	if cfg.MaxRetryBackoff == 0 {
		cfg.MaxRetryBackoff = def.MaxRetryBackoff
	}
	if cfg.DefaultTTL == 0 {
		cfg.DefaultTTL = def.DefaultTTL
	}
}

type IntegrationConfig struct {
	ResendAPIKey string `koanf:"resend_api_key" validate:"required"`
}

type AuthConfig struct {
	SecretKey     string `koanf:"secret_key" validate:"required"`
	EncryptionKey string `koanf:"encryption_key" validate:"required"`
}

// DeliveryConfig controls outbound webhook delivery and retry behaviour.
type DeliveryConfig struct {
	Timeout             time.Duration `koanf:"timeout"`
	ConnectTimeout      time.Duration `koanf:"connect_timeout"`
	MaxAttempts         int           `koanf:"max_attempts"`
	InitialBackoff      time.Duration `koanf:"initial_backoff"`
	MaxBackoff          time.Duration `koanf:"max_backoff"`
	BackoffMultiplier   float64       `koanf:"backoff_multiplier"`
	DispatcherInterval  time.Duration `koanf:"dispatcher_interval"`
	DispatcherBatchSize int           `koanf:"dispatcher_batch_size"`
	MaxResponseBytes    int64         `koanf:"max_response_bytes"`
	ProcessingLease     time.Duration `koanf:"processing_lease"`
	UserAgent           string        `koanf:"user_agent"`
	AllowedPrivateCIDRs []string      `koanf:"allowed_private_cidrs"`
}

// DefaultDeliveryConfig returns the documented delivery defaults.
func DefaultDeliveryConfig() DeliveryConfig {
	return DeliveryConfig{
		Timeout:             10 * time.Second,
		ConnectTimeout:      5 * time.Second,
		MaxAttempts:         8,
		InitialBackoff:      5 * time.Second,
		MaxBackoff:          time.Hour,
		BackoffMultiplier:   2,
		DispatcherInterval:  time.Second,
		DispatcherBatchSize: 50,
		MaxResponseBytes:    64 << 10,
		ProcessingLease:     time.Minute,
		UserAgent:           "Cove/1.0",
	}
}

// NormalizeDeliveryConfig fills unset fields with their defaults. It is safe to
// call on a config assembled outside LoadConfig, such as tests.
func NormalizeDeliveryConfig(cfg DeliveryConfig) DeliveryConfig {
	def := DefaultDeliveryConfig()
	if cfg.Timeout == 0 {
		cfg.Timeout = def.Timeout
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = def.ConnectTimeout
	}
	if cfg.MaxAttempts == 0 {
		cfg.MaxAttempts = def.MaxAttempts
	}
	if cfg.InitialBackoff == 0 {
		cfg.InitialBackoff = def.InitialBackoff
	}
	if cfg.MaxBackoff == 0 {
		cfg.MaxBackoff = def.MaxBackoff
	}
	if cfg.BackoffMultiplier == 0 {
		cfg.BackoffMultiplier = def.BackoffMultiplier
	}
	if cfg.DispatcherInterval == 0 {
		cfg.DispatcherInterval = def.DispatcherInterval
	}
	if cfg.DispatcherBatchSize == 0 {
		cfg.DispatcherBatchSize = def.DispatcherBatchSize
	}
	if cfg.MaxResponseBytes == 0 {
		cfg.MaxResponseBytes = def.MaxResponseBytes
	}
	if cfg.ProcessingLease == 0 {
		cfg.ProcessingLease = def.ProcessingLease
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = def.UserAgent
	}
	return cfg
}

func LoadConfig() (*Config, error) {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).With().Timestamp().Logger()

	k := koanf.New(".")

	err := k.Load(env.Provider("COVE_", ".", func(s string) string {
		// Replace __ with . for nested config structure
		s = strings.ReplaceAll(s, "__", ".")
		return strings.ToLower(strings.TrimPrefix(s, "COVE_"))
	}), nil)
	if err != nil {
		return nil, err
	}

	mainConfig := &Config{}

	err = k.Unmarshal("", mainConfig)
	if err != nil {
		return nil, err
	}

	// Set default observability config if not provided, otherwise merge the
	// partially provided values over the defaults.
	if mainConfig.Observability == nil {
		mainConfig.Observability = DefaultObservabilityConfig()
	} else {
		mergeObservabilityWithDefaults(mainConfig.Observability, DefaultObservabilityConfig())
	}

	// Override service name and environment from primary config
	mainConfig.Observability.ServiceName = DefaultServiceName
	mainConfig.Observability.Environment = mainConfig.Primary.Env

	// Merge Redis defaults for any unset fields.
	mergeRedisWithDefaults(&mainConfig.Redis, DefaultRedisConfig())

	// Merge delivery defaults for any unset fields.
	mainConfig.Delivery = NormalizeDeliveryConfig(mainConfig.Delivery)

	if validateErr := validateConfig(mainConfig); validateErr != nil {
		logger.Error().Err(validateErr).Msg("config validation failed")
		return nil, validateErr
	}

	return mainConfig, nil
}

func validateConfig(cfg *Config) error {
	validate := validator.New()

	if err := validate.Struct(cfg); err != nil {
		return err
	}

	if err := cfg.Observability.Validate(); err != nil {
		return err
	}

	validRedisModes := map[string]bool{"single": true, "cluster": true, "sentinel": true}
	if !validRedisModes[cfg.Redis.Mode] {
		return fmt.Errorf("redis.mode must be one of: single, cluster, sentinel; got %q", cfg.Redis.Mode)
	}

	if err := validateDeliveryConfig(cfg.Delivery); err != nil {
		return err
	}

	if cfg.Primary.Env == "production" && len(cfg.Delivery.AllowedPrivateCIDRs) > 0 {
		return errors.New("delivery.allowed_private_cidrs is not allowed in production")
	}

	return nil
}

func validateDeliveryConfig(cfg DeliveryConfig) error {
	if cfg.Timeout <= 0 {
		return errors.New("delivery.timeout must be greater than zero")
	}
	if cfg.ConnectTimeout <= 0 {
		return errors.New("delivery.connect_timeout must be greater than zero")
	}
	if cfg.MaxAttempts < 1 || cfg.MaxAttempts > 20 {
		return errors.New("delivery.max_attempts must be between 1 and 20")
	}
	if cfg.InitialBackoff <= 0 {
		return errors.New("delivery.initial_backoff must be greater than zero")
	}
	if cfg.MaxBackoff < cfg.InitialBackoff {
		return errors.New("delivery.max_backoff must be greater than or equal to delivery.initial_backoff")
	}
	if cfg.BackoffMultiplier < 1 {
		return errors.New("delivery.backoff_multiplier must be at least 1")
	}
	if cfg.DispatcherInterval <= 0 {
		return errors.New("delivery.dispatcher_interval must be greater than zero")
	}
	if cfg.DispatcherBatchSize < 1 || cfg.DispatcherBatchSize > 500 {
		return errors.New("delivery.dispatcher_batch_size must be between 1 and 500")
	}
	if cfg.MaxResponseBytes < 1024 || cfg.MaxResponseBytes > 1<<20 {
		return errors.New("delivery.max_response_bytes must be between 1 KiB and 1 MiB")
	}
	if cfg.ProcessingLease <= cfg.Timeout {
		return errors.New("delivery.processing_lease must be greater than delivery.timeout")
	}
	for _, cidr := range cfg.AllowedPrivateCIDRs {
		if strings.TrimSpace(cidr) == "" {
			continue
		}
		if _, _, err := net.ParseCIDR(strings.TrimSpace(cidr)); err != nil {
			return fmt.Errorf("delivery.allowed_private_cidrs contains invalid CIDR %q", cidr)
		}
	}
	return nil
}

// mergeObservabilityWithDefaults fills any unset fields of the loaded
// observability config with the default values.
func mergeObservabilityWithDefaults(cfg, def *ObservabilityConfig) {
	if cfg.Logging.Level == "" {
		cfg.Logging.Level = def.Logging.Level
	}
	if cfg.Logging.Format == "" {
		cfg.Logging.Format = def.Logging.Format
	}
	if cfg.Logging.SlowQueryThreshold == 0 {
		cfg.Logging.SlowQueryThreshold = def.Logging.SlowQueryThreshold
	}
	if cfg.HealthChecks.Interval == 0 {
		cfg.HealthChecks.Interval = def.HealthChecks.Interval
	}
	if cfg.HealthChecks.Timeout == 0 {
		cfg.HealthChecks.Timeout = def.HealthChecks.Timeout
	}
	if len(cfg.HealthChecks.Checks) == 0 {
		cfg.HealthChecks.Checks = def.HealthChecks.Checks
	}

	// Tracing defaults
	if cfg.Tracing.Endpoint == "" {
		cfg.Tracing.Endpoint = def.Tracing.Endpoint
	}
	if cfg.Tracing.SampleRate == 0 {
		cfg.Tracing.SampleRate = def.Tracing.SampleRate
	}

	// Metrics defaults
	if cfg.Metrics.Endpoint == "" {
		cfg.Metrics.Endpoint = def.Metrics.Endpoint
	}
	if cfg.Metrics.Interval == 0 {
		cfg.Metrics.Interval = def.Metrics.Interval
	}
}
