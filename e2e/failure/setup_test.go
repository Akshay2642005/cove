//go:build failure

package failure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"backend/internal/config"
	"backend/internal/database"
	"backend/internal/lib/job"
	"backend/internal/lib/propagation"
	"backend/internal/lib/security"
	"backend/internal/lib/webhook"
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/server"
	"backend/internal/service"
)

// receiverControl is a mutable httptest receiver used by failure tests.
type receiverControl struct {
	mu          sync.Mutex
	status      int
	delay       time.Duration
	blockFirst  bool
	blocked     chan struct{}
	release     chan struct{}
	blockedOnce sync.Once

	requests   int32
	lastHeader http.Header
	lastBody   []byte
}

func newReceiverControl() *receiverControl {
	return &receiverControl{status: http.StatusOK, blocked: make(chan struct{}), release: make(chan struct{})}
}

func (r *receiverControl) setStatus(status int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.status = status
}

func (r *receiverControl) setDelay(delay time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.delay = delay
}

func (r *receiverControl) blockFirstRequest() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.blockFirst = true
}

func (r *receiverControl) releaseBlocked() {
	select {
	case <-r.release:
	default:
		close(r.release)
	}
}

func (r *receiverControl) requestCount() int {
	return int(atomic.LoadInt32(&r.requests))
}

func (r *receiverControl) handler(w http.ResponseWriter, req *http.Request) {
	atomic.AddInt32(&r.requests, 1)

	body, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	r.lastHeader = req.Header.Clone()
	r.lastBody = body
	status := r.status
	delay := r.delay
	block := r.blockFirst
	r.mu.Unlock()

	if block && atomic.LoadInt32(&r.requests) == 1 {
		r.blockedOnce.Do(func() { close(r.blocked) })
		<-r.release
	}

	if delay > 0 {
		time.Sleep(delay)
	}

	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = w.Write([]byte("ok"))
}

func fastTune(cfg *config.DeliveryConfig) {
	cfg.Timeout = time.Second
	cfg.ConnectTimeout = time.Second
	cfg.MaxAttempts = 3
	cfg.InitialBackoff = 10 * time.Millisecond
	cfg.MaxBackoff = 100 * time.Millisecond
	cfg.DispatcherInterval = 50 * time.Millisecond
	cfg.ProcessingLease = time.Second
}

func readAll(r interface{ Read([]byte) (int, error) }) []byte {
	buf := make([]byte, 0, 512)
	tmp := make([]byte, 512)
	for {
		n, err := r.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)
		}
		if err != nil {
			break
		}
	}
	return buf
}

// harness holds all dependencies for one failure test.
type harness struct {
	t              *testing.T
	ctx            context.Context
	cfg            *config.Config
	db             *database.Database
	pool           *pgxpool.Pool
	redisAddr      string
	redisContainer testcontainers.Container
	logger         zerolog.Logger
	server         *server.Server
	repos          *repository.Repositories
	endpoint       *service.EndpointService
	event          *service.EventService
	webhook        *webhook.Client
	delivery       *service.DeliveryService
	job            *job.JobService
	outbox         *service.OutboxDispatcher
	receiver       *receiverControl
	recSrv         *httptest.Server
	userID         uuid.UUID
	projectID      uuid.UUID
	endpointID     uuid.UUID
	apiKey         string
	cleanup        func()
}

func newHarness(t *testing.T, control *receiverControl, allowlist []string, tune func(*config.DeliveryConfig)) *harness {
	t.Helper()

	ctx := context.Background()
	h := &harness{t: t, ctx: ctx, receiver: control}

	// Postgres
	dbName := fmt.Sprintf("failure_%s", uuid.New().String()[:8])
	pgReq := testcontainers.ContainerRequest{
		Image:        "postgres:16-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_DB":       dbName,
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpassword",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").WithStartupTimeout(30 * time.Second),
	}
	pgContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: pgReq, Started: true})
	if err != nil {
		t.Skipf("Skipping test: Docker not available: %v", err)
	}

	pgHost, err := pgContainer.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pgPort, err := pgContainer.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatal(err)
	}

	// Redis
	redisReq := testcontainers.ContainerRequest{
		Image:        "redis:8-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(30 * time.Second),
	}
	redisContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{ContainerRequest: redisReq, Started: true})
	if err != nil {
		_ = pgContainer.Terminate(ctx)
		t.Skipf("Skipping test: Docker not available: %v", err)
	}
	redisHost, err := redisContainer.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	redisPort, err := redisContainer.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatal(err)
	}
	redisAddr := fmt.Sprintf("%s:%d", redisHost, redisPort.Num())

	cfg := &config.Config{
		Primary: config.Primary{Env: "test"},
		Server: config.ServerConfig{
			Port:               "8080",
			ReadTimeout:        30,
			WriteTimeout:       30,
			IdleTimeout:        30,
			CORSAllowedOrigins: []string{"*"},
		},
		Database: config.DatabaseConfig{
			Host:              pgHost,
			Port:              int(pgPort.Num()),
			User:              "testuser",
			Password:          "testpassword",
			Name:              dbName,
			SSLMode:           "disable",
			MaxOpenConns:      25,
			MaxIdleConns:      25,
			ConnMaxLifetime:   300,
			ConnMaxIdleTime:   300,
			ConnectRetries:    5,
			ConnectRetryDelay: 1,
		},
		Auth: config.AuthConfig{
			SecretKey:     "test-secret",
			EncryptionKey: "test-encryption-key-32-bytes-long!!",
		},
		Integration: config.IntegrationConfig{ResendAPIKey: "test-key"},
		Redis: config.RedisConfig{
			Address:         redisAddr,
			Mode:            "single",
			PoolSize:        10,
			MinIdleConns:    2,
			DialTimeout:     5 * time.Second,
			ReadTimeout:     3 * time.Second,
			WriteTimeout:    3 * time.Second,
			MaxRetries:      3,
			MinRetryBackoff: 100 * time.Millisecond,
			MaxRetryBackoff: 3 * time.Second,
			DefaultTTL:      5 * time.Minute,
		},
		Observability: &config.ObservabilityConfig{
			ServiceName:  "cove-failure",
			Environment:  "test",
			Logging:      config.LoggingConfig{Level: "info", Format: "json", SlowQueryThreshold: 100 * time.Millisecond},
			HealthChecks: config.HealthChecksConfig{Enabled: false},
		},
	}
	deliveryCfg := config.DefaultDeliveryConfig()
	deliveryCfg.AllowedPrivateCIDRs = allowlist
	if tune != nil {
		tune(&deliveryCfg)
	}
	cfg.Delivery = deliveryCfg
	cfg.Delivery = config.NormalizeDeliveryConfig(cfg.Delivery)
	cfg.Delivery.AllowedPrivateCIDRs = allowlist

	logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
	db, err := database.New(cfg, &logger)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(ctx, &logger, cfg); err != nil {
		t.Fatal(err)
	}

	srv := &server.Server{Logger: &logger, DB: db, Config: cfg}
	repos := repository.NewRepositories(srv)

	policy, err := security.NewDestinationPolicy(allowlist)
	if err != nil {
		t.Fatal(err)
	}
	endpointSvc := service.NewEndpointServiceWithPolicy(repos.Endpoint, policy, cfg.Auth.EncryptionKey)
	eventSvc := service.NewEventService(repos.Event, repos.Delivery)
	webhookClient := webhook.NewClientWithPolicy(cfg.Delivery, nil, policy)

	deliverySvc := service.NewDeliveryService(repos.Delivery, repos.Outbox, endpointSvc, webhookClient, cfg.Delivery, &logger, nil)
	deliverySvc.Now = func() time.Time { return time.Now().UTC() }
	deliverySvc.RandFloat = func() float64 { return 1 }

	jobSvc := job.NewJobService(&logger, cfg)
	jobSvc.RegisterDeliveryExecutor(deliverySvc)

	dispatcher := service.NewOutboxDispatcher(repos.Outbox, deliverySvc, jobSvc, cfg.Delivery, &logger, nil)

	recSrv := httptest.NewServer(http.HandlerFunc(control.handler))

	h.cfg = cfg
	h.db = db
	h.pool = db.Pool
	h.redisAddr = redisAddr
	h.redisContainer = redisContainer
	h.logger = logger
	h.server = srv
	h.repos = repos
	h.endpoint = endpointSvc
	h.event = eventSvc
	h.webhook = webhookClient
	h.delivery = deliverySvc
	h.job = jobSvc
	h.outbox = dispatcher
	h.recSrv = recSrv

	// Seed user, project, endpoint, subscription, API key.
	user, err := repos.User.EnsureByExternalID(ctx, "failure-user", nil)
	if err != nil {
		t.Fatal(err)
	}
	h.userID = user.ID

	project, err := repos.Project.CreateWithLimit(ctx, user.ID, fmt.Sprintf("failure-project-%s", uuid.New().String()[:8]), 100)
	if err != nil {
		t.Fatal(err)
	}
	h.projectID = project.ID

	secret, err := security.GenerateSecret()
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := security.EncryptSecret(secret, security.DeriveKey(cfg.Auth.EncryptionKey))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	endpoint := &model.Endpoint{
		Base: model.Base{
			BaseWithId:        model.BaseWithId{ID: uuid.New()},
			BaseWithCreatedAt: model.BaseWithCreatedAt{CreatedAt: now},
			BaseWithUpdatedAt: model.BaseWithUpdatedAt{UpdatedAt: now},
		},
		ProjectID:       project.ID,
		URL:             fmt.Sprintf("%s/?status=200", recSrv.URL),
		SecretEncrypted: encrypted,
		Enabled:         true,
	}
	if err := repos.Endpoint.Create(ctx, endpoint); err != nil {
		t.Fatal(err)
	}
	h.endpointID = endpoint.ID

	if _, err := repos.Subscription.ReplaceForEndpoint(ctx, endpoint.ID, []string{"order.created"}); err != nil {
		t.Fatal(err)
	}

	gen, err := security.GenerateAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	apiKey, err := repos.APIKey.CreateWithLimit(ctx, project.ID, "failure-key", gen.Hash, gen.Prefix, 100)
	if err != nil {
		t.Fatal(err)
	}
	_ = apiKey
	h.apiKey = gen.Plaintext

	h.cleanup = func() {
		recSrv.Close()
		jobSvc.Stop()
		dispatcher.Stop()
		db.Pool.Close()
		_ = redisContainer.Terminate(ctx)
		_ = pgContainer.Terminate(ctx)
	}
	t.Cleanup(h.cleanup)

	return h
}

func (h *harness) projectCtx() context.Context {
	values := &propagation.PropagatedValues{
		ProjectID: h.projectID.String(),
		UserID:    h.userID.String(),
	}
	return propagation.WithPropagatedValues(h.ctx, values)
}

func (h *harness) ingestEvent(idempotencyKey string) (uuid.UUID, int, error) {
	resp, err := h.event.Ingest(h.projectCtx(), idempotencyKey, model.CreateEventRequest{
		Type: "order.created",
		Data: json.RawMessage(`{"hello":"world"}`),
	})
	if err != nil {
		return uuid.Nil, 0, err
	}
	return resp.ID, resp.DeliveriesCreated, nil
}
