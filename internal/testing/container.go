package testing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	"backend/internal/config"
	"backend/internal/database"

	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type TestDB struct {
	Pool      *pgxpool.Pool
	Container testcontainers.Container
	Config    *config.Config
}

// SetupTestDB creates a Postgres container and applies migrations
func SetupTestDB(t *testing.T) (*TestDB, func()) { //nolint:funlen // lint exception
	t.Helper()

	defer func() {
		if r := recover(); r != nil {
			t.Skipf("Skipping test: Docker not available or testcontainers error: %v", r)
		}
	}()

	ctx := context.Background()
	dbName := fmt.Sprintf("test_db_%s", uuid.New().String()[:8])
	dbUser := "testuser"
	dbPassword := "testpassword"

	req := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       dbName,
			"POSTGRES_USER":     dbUser,
			"POSTGRES_PASSWORD": dbPassword,
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithStartupTimeout(30 * time.Second), //nolint:mnd,lll // lint exception
	}

	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Skipf("Skipping test: Docker not available: %v", err)
	}

	host, err := pgContainer.Host(ctx)
	require.NoError(t, err, "failed to get container host")

	mappedPort, err := pgContainer.MappedPort(ctx, "5432")
	require.NoError(t, err, "failed to get mapped port")
	port := mappedPort.Num()

	// Make sure the test cleans up the container
	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil { //nolint:govet // lint exception
			t.Logf("failed to terminate container: %v", err)
		}
	})

	// Create configuration
	cfg := &config.Config{
		Database: config.DatabaseConfig{
			Host:            host,
			Port:            int(port),
			User:            dbUser,
			Password:        dbPassword,
			Name:            dbName,
			SSLMode:         "disable",
			MaxOpenConns:    25,  //nolint:mnd // lint exception
			MaxIdleConns:    25,  //nolint:mnd // lint exception
			ConnMaxLifetime: 300, //nolint:mnd // lint exception
			ConnMaxIdleTime: 300, //nolint:mnd // lint exception
		},
		Primary: config.Primary{
			Env: "test",
		},
		Server: config.ServerConfig{
			Port:               "8080",
			ReadTimeout:        30, //nolint:mnd // lint exception
			WriteTimeout:       30, //nolint:mnd // lint exception
			IdleTimeout:        30, //nolint:mnd // lint exception
			CORSAllowedOrigins: []string{"*"},
		},
		Integration: config.IntegrationConfig{
			ResendAPIKey: "test-key",
		},
		Redis: config.RedisConfig{
			Address:    "localhost:6379",
			Mode:       "single",
			PoolSize:   10,       //nolint:mnd // lint exception
			DefaultTTL: 5 * 60e9, //nolint:mnd // 5m in nanoseconds  //
		},
		Auth: config.AuthConfig{
			SecretKey:     "test-secret",
			EncryptionKey: "test-encryption-key-32-bytes-long!!",
		},
	}

	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()

	var db *database.Database
	var lastErr error
	for i := range 5 {
		// Sleep before first attempt too to give PostgreSQL time to initialize
		time.Sleep(2 * time.Second) //nolint:mnd // lint exception

		db, lastErr = database.New(cfg, &logger)
		if lastErr == nil {
			// Try a ping to verify the connection
			if err := db.Pool.Ping(ctx); err == nil { //nolint:govet // lint exception
				break
			} else {
				lastErr = err
				logger.Warn().Err(err).Msg("Failed to ping database, will retry")
				db.Pool.Close() // Close the failed connection
			}
		} else {
			logger.Warn().Err(lastErr).Msgf("Failed to connect to database (attempt %d/5)", i+1)
		}
	}
	require.NoError(t, lastErr, "failed to connect to database after multiple attempts")

	// Apply migrations
	err = database.Migrate(ctx, &logger, cfg)
	require.NoError(t, err, "failed to apply database migrations")

	testDB := &TestDB{
		Pool:      db.Pool,
		Container: pgContainer,
		Config:    cfg,
	}

	// Return cleanup function that just closes the pool (container is managed by t.Cleanup)
	cleanup := func() {
		if db.Pool != nil {
			db.Pool.Close()
		}
	}

	return testDB, cleanup
}

// CleanupTestDB closes the database connection and terminates the container
func (db *TestDB) CleanupTestDB(ctx context.Context, logger *zerolog.Logger) error {
	logger.Info().Msg("cleaning up test database")

	if db.Pool != nil {
		db.Pool.Close()
	}

	if db.Container != nil {
		if err := db.Container.Terminate(ctx); err != nil {
			return fmt.Errorf("failed to terminate container: %w", err)
		}
	}

	return nil
}
