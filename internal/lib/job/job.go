package job

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/rs/zerolog"

	"backend/internal/config"
	"backend/internal/lib/email"
)

// DeliveryExecutor performs one persisted delivery attempt. The service layer
// implements it; the job package owns only transport concerns.
type DeliveryExecutor interface {
	ExecuteDelivery(ctx context.Context, deliveryID uuid.UUID) error
}

type JobService struct {
	Client           *asynq.Client
	server           *asynq.Server
	logger           *zerolog.Logger
	emailClient      *email.Client
	deliveryExecutor DeliveryExecutor
}

// zerologLogger adapts the app's zerolog logger to asynq's Logger interface so
// background-job log lines share the same format and destination as the rest
// of the application.
type zerologLogger struct {
	log *zerolog.Logger
}

func (l *zerologLogger) Debug(args ...interface{}) { l.log.Debug().Msg(fmt.Sprint(args...)) }
func (l *zerologLogger) Info(args ...interface{})  { l.log.Info().Msg(fmt.Sprint(args...)) }
func (l *zerologLogger) Warn(args ...interface{})  { l.log.Warn().Msg(fmt.Sprint(args...)) }
func (l *zerologLogger) Error(args ...interface{}) { l.log.Error().Msg(fmt.Sprint(args...)) }
func (l *zerologLogger) Fatal(args ...interface{}) { l.log.Fatal().Msg(fmt.Sprint(args...)) }

func NewJobService(logger *zerolog.Logger, cfg *config.Config) *JobService {
	redisCfg := cfg.Redis

	// Asynq opens its own Redis connections, so it needs the same TLS/SNI
	// settings the cache client uses. Azure Managed Redis rejects plaintext
	// connections and handshakes without the SNI server name.
	redisOpt := asynq.RedisClientOpt{
		Addr:     redisCfg.Address,
		Username: redisCfg.Username,
		Password: redisCfg.Password,
		DB:       redisCfg.DB,
	}
	if redisCfg.TLSEnabled {
		redisOpt.TLSConfig = redisCfg.TLSConfig()
	}

	client := asynq.NewClient(redisOpt)

	server := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical":    6, // Higher priority queue for important emails
				"default":     3, // Default priority for most emails
				"low":         1, // Lower priority for non-urgent emails
				DeliveryQueue: 6, // Webhook delivery attempts
			},
			Logger: &zerologLogger{log: logger},
		},
	)

	return &JobService{
		Client: client,
		server: server,
		logger: logger,
	}
}

// RegisterDeliveryExecutor wires the delivery service into the job server.
func (j *JobService) RegisterDeliveryExecutor(executor DeliveryExecutor) {
	j.deliveryExecutor = executor
}

func (j *JobService) Start() error {
	if j.deliveryExecutor == nil {
		return errors.New("delivery executor is not registered")
	}

	// Register task handlers
	mux := asynq.NewServeMux()
	mux.HandleFunc(TaskWelcome, j.handleWelcomeEmailTask)
	mux.HandleFunc(TaskDeliver, j.handleDeliveryTask)

	j.logger.Info().Msg("Starting background job server")
	if err := j.server.Start(mux); err != nil {
		return err
	}

	return nil
}

func (j *JobService) Stop() {
	j.logger.Info().Msg("Stopping background job server")
	j.server.Shutdown()
	_ = j.Client.Close()
}
