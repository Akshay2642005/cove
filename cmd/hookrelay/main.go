package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/handler"
	"backend/internal/logger"
	"backend/internal/otel"
	"backend/internal/repository"
	"backend/internal/router"
	"backend/internal/server"
	"backend/internal/service"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	log := logger.NewLogger(cfg.Observability)

	// Initialize OpenTelemetry (no-op when disabled)
	otelShutdown, err := otel.Init(context.Background(), cfg.Observability, cfg.Observability.ServiceName)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize OpenTelemetry")
	}

	// Auto-migrate if configured (runs in any environment when enabled)
	if cfg.Database.AutoMigrate {
		log.Info().Msg("auto-migrate enabled, running database migrations")
		if migrateErr := database.Migrate(context.Background(), &log, cfg); migrateErr != nil {
			log.Fatal().Err(migrateErr).Msg("auto-migration failed")
		}
	} else if cfg.Primary.Env != "local" {
		if migrateErr := database.Migrate(context.Background(), &log, cfg); migrateErr != nil {
			log.Fatal().Err(migrateErr).Msg("failed to migrate database")
		}
	}

	// Initialize server
	srv, err := server.New(cfg, &log)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to initialize server")
	}

	// Initialize repositories, services, and handlers
	repos := repository.NewRepositories(srv)
	services, serviceErr := service.NewServices(srv, repos)
	if serviceErr != nil {
		log.Fatal().Err(serviceErr).Msg("could not create services")
	}
	handlers := handler.NewHandlers(srv, services)

	// Initialize router
	r := router.NewRouter(srv, handlers)

	// Setup HTTP server
	srv.SetupHTTPServer(r)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	// Register the delivery executor before the job server starts, so the
	// Asynq worker can dispatch delivery tasks. The job server blocks.
	services.Job.RegisterDeliveryExecutor(services.Delivery)
	go func() {
		if startErr := services.Job.Start(); startErr != nil {
			log.Error().Err(startErr).Msg("job server failed to start")
		}
	}()

	// Start the transactional outbox dispatcher.
	services.Outbox.Start(ctx)

	// Start server
	go func() {
		if err = srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("failed to start server")
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()
	log.Info().Msg("interrupt received, starting graceful shutdown")

	// Use configured shutdown timeout instead of hardcoded value
	shutdownTimeout := srv.GetShutdownTimeout()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)

	// Shutdown OpenTelemetry first (flush pending traces/metrics)
	if shutdownErr := otelShutdown(shutdownCtx); shutdownErr != nil {
		log.Warn().Err(shutdownErr).Msg("failed to shutdown OpenTelemetry")
	}

	// Stop the outbox dispatcher before the HTTP server drains and the
	// database closes, so no new delivery work is scheduled during shutdown.
	services.Outbox.Stop()

	// Shutdown server (ordered: HTTP drain → jobs → DB → cache)
	if err = srv.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("server forced to shutdown")
	}

	stop()
	cancel()
	log.Info().Msg("server exited properly")
}
