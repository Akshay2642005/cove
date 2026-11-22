# Phase 03 — Delivery Engine and Reliability

## 1. Objective

Turn pending delivery records into signed HTTP webhook deliveries, durably and observably.

This phase implements product Milestones 3 (Delivery Engine) and 4 (Reliability), except for the operator-facing features that remain future work.

```text
Event ingestion transaction
  ├── events
  ├── deliveries (pending)
  └── outbox_messages (pending)
            |
            v
   Outbox dispatcher (service goroutine)
            |
            v
   Asynq queue "deliveries"
            |
            v
   Delivery worker (Asynq task handler)
            |
            v
   DeliveryService.ExecuteDelivery
     ├── claim delivery
     ├── load event + endpoint
     ├── decrypt signing secret
     ├── re-validate destination (SSRF)
     ├── sign and send HTTP request
     ├── persist delivery_attempt
     └── delivered | retry_scheduled | failed
            |
            └── retry_scheduled -> new outbox row at next_attempt_at
```

## 2. Why this phase exists

Phases 01, 02 and 02b produce durable events and pending delivery rows, but nothing consumes them. The product's core promise — reliable, signed webhook delivery with retries — is not implemented yet.

This phase introduces the transactional outbox, the dispatcher, the delivery worker, the outbound HTTP client, HMAC signing, attempt history and the retry policy, using the existing pgx, Asynq, repository, service and job infrastructure. It does not introduce a second queue, a second HTTP stack or a new architectural layer.

## 3. Mandatory engineering instructions

Before writing code:

1. Read `AGENTS.md`.
2. Read `docs/product.md`.
3. Read `docs/specs/phase-01.md`.
4. Read `docs/specs/phase-02.md`.
5. Read `docs/specs/phase-02b.md`.
6. Read `docs/specs/phase-02t.md`.

Then inspect the actual implementations, not just the file names:

- `internal/database/tx.go`
- `internal/database/migrations/001` … `009`
- `internal/model/delivery.go`, `event.go`, `endpoint.go`
- `internal/repository/delivery_repository.go`, `event_repository.go`, `endpoint_repository.go`, `repositories.go`
- `internal/service/event_service.go`, `endpoint_service.go`, `services.go`
- `internal/lib/job/job.go`, `handlers.go`, `context.go`, `email_tasks.go`
- `internal/lib/security/url.go`, `crypto.go`
- `internal/server/server.go`
- `cmd/hookrelay/main.go`
- `internal/config/config.go`
- `internal/testing`
- existing repository, service, handler and job tests

Mandatory rules:

- Extend the existing architecture. Do not introduce a new one.
- Reuse `database.WithTx` for transactions.
- Reuse `errs` for HTTP-facing errors.
- Reuse `propagation` for request-scoped identity.
- Reuse the existing Asynq client/server. Do not add another queue or worker framework.
- Reuse `internal/testing` helpers. Do not mock the database.
- All schema changes go through tern migrations.
- Do not add dependencies unless the existing stack cannot do the job.

## 4. Scope

### Included

- Migration `010_delivery_engine.sql`.
- Extend `deliveries` with attempts, retry scheduling, response and error fields.
- New `delivery_attempts` table.
- New `outbox_messages` table.
- Backfill outbox rows for deliveries that already exist.
- Outbox insert inside the event ingestion transaction.
- `OutboxRepository`.
- `OutboxDispatcher` service.
- `delivery:deliver` Asynq task, payload, constructor, queue and handler.
- `DeliveryService` with claim, execute and state transitions.
- HMAC-SHA256 signing helpers.
- SSRF-safe outbound HTTP client.
- Attempt persistence, exponential backoff with jitter, terminal failure.
- Stale `processing` lease recovery.
- Delivery configuration.
- Startup and shutdown lifecycle corrections.
- Tests.
- Documentation updates.

### Explicitly excluded

- Manual replay endpoint or service action.
- Dead-letter administration endpoints.
- Public delivery or attempt read APIs.
- A separate `cmd/hookrelay/worker` binary.
- Per-endpoint retry policy overrides.
- `Retry-After` response header handling.
- Metrics dashboards or alert rules beyond existing instrumentation.
- Exactly-once delivery guarantees. The system remains at-least-once.
- Schema changes to `events`, `endpoints`, `projects`, `users` or `api_keys`.
- Changes to ingestion request/response contracts.
- Changes to the public event retrieval contract.

## 5. Current-state gaps

| Gap | Location |
|---|---|
| Delivery table lacks reliability columns | `internal/database/migrations/004_deliveries.sql` |
| No attempt history | no `delivery_attempts` table |
| No transactional outbox | no `outbox_messages` table |
| Ingestion writes deliveries but no outbox | `internal/repository/event_repository.go` |
| Delivery repository is read-only | `internal/repository/delivery_repository.go` |
| No delivery service | `internal/service` |
| Asynq starts inside `server.New` before services exist | `internal/server/server.go` |
| Shutdown closes DB before stopping jobs | `internal/server/server.go` |
| No outbound HTTP client or signing | `internal/lib` |
| No delivery configuration | `internal/config/config.go` |

The first two lifecycle rows are correctness issues, not optional cleanup. The delivery executor cannot be injected through the existing dependency graph while jobs start before services are constructed, and workers cannot safely use the database if it is closed first.

## 6. Migration `010_delivery_engine.sql`

Create `internal/database/migrations/010_delivery_engine.sql`.

```sql
ALTER TABLE deliveries
    ADD COLUMN attempts INT NOT NULL DEFAULT 0,
    ADD COLUMN next_attempt_at TIMESTAMPTZ,
    ADD COLUMN last_response_code INT,
    ADD COLUMN last_error TEXT,
    ADD COLUMN delivered_at TIMESTAMPTZ;

UPDATE deliveries
SET next_attempt_at = created_at
WHERE status IN ('pending', 'retry_scheduled');

CREATE INDEX idx_deliveries_due
    ON deliveries (next_attempt_at)
    WHERE status IN ('pending', 'retry_scheduled');

CREATE TABLE delivery_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    attempt_number INT NOT NULL,
    response_status INT,
    response_body TEXT,
    duration_ms INT NOT NULL,
    error TEXT,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_delivery_attempts_delivery_number UNIQUE (delivery_id, attempt_number)
);

CREATE INDEX idx_delivery_attempts_delivery_id
    ON delivery_attempts (delivery_id, attempted_at);

CREATE TABLE outbox_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aggregate_id UUID NOT NULL,
    message_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    available_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    dispatched_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_outbox_status CHECK (
        status IN ('pending', 'processing', 'dispatched', 'failed')
    )
);

CREATE INDEX idx_outbox_pending_due
    ON outbox_messages (available_at)
    WHERE status = 'pending';

-- Backfill deliveries created before the outbox existed.
INSERT INTO outbox_messages (aggregate_id, message_type, payload, available_at)
SELECT id, 'delivery.requested', jsonb_build_object('delivery_id', id), created_at
FROM deliveries
WHERE status IN ('pending', 'retry_scheduled');
```

### Migration rules

- `aggregate_id` stores the delivery UUID. Do not add a foreign key; the outbox is intentionally generic.
- `payload` stores only stable identifiers:

  ```json
  { "delivery_id": "<uuid>" }
  ```

- `next_attempt_at` stays nullable. Claim logic treats `NULL` as due.
- `attempts` on `deliveries` counts claimed attempts, not successful deliveries.
- `delivery_attempts` rows are immutable once written.
- Do not modify migration `004_deliveries.sql` or any applied migration.
- Verify the migration applies cleanly on a fresh database and on an existing database with pending deliveries.

## 7. Data model

Extend `internal/model/delivery.go`.

```go
type Delivery struct {
    ID               uuid.UUID  `db:"id"`
    EventID          uuid.UUID  `db:"event_id"`
    EndpointID       uuid.UUID  `db:"endpoint_id"`
    Status           string     `db:"status"`
    Attempts         int        `db:"attempts"`
    NextAttemptAt    *time.Time `db:"next_attempt_at"`
    LastResponseCode *int       `db:"last_response_code"`
    LastError        *string    `db:"last_error"`
    DeliveredAt      *time.Time `db:"delivered_at"`
    CreatedAt        time.Time  `db:"created_at"`
    UpdatedAt        time.Time  `db:"updated_at"`
}

type DeliveryAttempt struct {
    ID             uuid.UUID  `db:"id"`
    DeliveryID     uuid.UUID  `db:"delivery_id"`
    AttemptNumber  int        `db:"attempt_number"`
    ResponseStatus *int       `db:"response_status"`
    ResponseBody   *string    `db:"response_body"`
    DurationMS     int        `db:"duration_ms"`
    Error          *string    `db:"error"`
    AttemptedAt    time.Time  `db:"attempted_at"`
}
```

Add `internal/model/outbox.go`.

```go
const (
    OutboxStatusPending    = "pending"
    OutboxStatusProcessing = "processing"
    OutboxStatusDispatched = "dispatched"
    OutboxStatusFailed     = "failed"

    OutboxMessageDeliveryRequested = "delivery.requested"
)

type OutboxMessage struct {
    ID           uuid.UUID  `db:"id"`
    AggregateID  uuid.UUID  `db:"aggregate_id"`
    MessageType  string     `db:"message_type"`
    Payload      []byte     `db:"payload"`
    Status       string     `db:"status"`
    Attempts     int        `db:"attempts"`
    AvailableAt  time.Time  `db:"available_at"`
    DispatchedAt *time.Time `db:"dispatched_at"`
    LastError    *string    `db:"last_error"`
    CreatedAt    time.Time  `db:"created_at"`
}
```

Do not change `DeliverySummaryResponse` or any public response shape in this phase.

## 8. Delivery state machine

```text
pending ──claim──> processing ──2xx──> delivered
                      │
                      ├── retryable and attempts < max ──> retry_scheduled
                      │                                        │
                      │                                        └── due ──> processing
                      │
                      └── permanent or attempts = max ────> failed
```

Rules:

- `attempts` is incremented atomically at claim time.
- `delivery_attempts.attempt_number` equals the post-increment `attempts`.
- `processing` is a lease, not a terminal state.
- `retry_scheduled` must have `next_attempt_at` set.
- `delivered` must set `delivered_at` and clear or ignore `next_attempt_at`.
- `failed` is terminal in this phase. Manual replay is future work.
- Status values remain exactly those allowed by the existing `004_deliveries.sql` check constraint.

## 9. Transactional outbox

### Ingestion

Modify `EventRepository.CreateWithDeliveries` so that, inside the existing `database.WithTx` function:

1. Insert the event.
2. Select subscribed endpoints, unchanged.
3. Insert each delivery with a pre-generated UUID and `status = 'pending'`.
4. Insert one outbox message per delivery:

   ```go
   OutboxMessage{
       ID:          uuid.New(),
       AggregateID: deliveryID,
       MessageType: OutboxMessageDeliveryRequested,
       Payload:     payload, // {"delivery_id":"..."}
       Status:      OutboxStatusPending,
       AvailableAt: now,
   }
   ```

5. Commit.

Any failure rolls back the event, the deliveries and the outbox rows together. No Asynq call occurs inside the transaction.

`CreateWithDeliveries` must keep its current return semantics so `EventService.Ingest` and its tests are not rewritten. If a signature change is genuinely required, make the smallest possible change and update all callers.

### Dispatch

Create `internal/service/outbox_dispatcher.go`.

```go
type OutboxDispatcher struct {
    // repository, job service, config, logger, stop channel
}

func NewOutboxDispatcher(
    repo *repository.OutboxRepository,
    jobs *job.JobService,
    cfg config.DeliveryConfig,
    logger *zerolog.Logger,
) *OutboxDispatcher

func (d *OutboxDispatcher) Start(ctx context.Context)
func (d *OutboxDispatcher) Stop()
```

Per tick, at `Delivery.DispatcherInterval` (default `1s`):

1. Reset outbox rows stuck in `processing` beyond the dispatch lease back to `pending`.
2. Claim a batch of due pending rows with `FOR UPDATE SKIP LOCKED` and set them to `processing`.
3. For each claimed row:
   - Build `job.NewDeliveryTask(deliveryID)`.
   - Enqueue through the existing `jobs.Client`.
4. On enqueue success:
   - `status = 'dispatched'`
   - `dispatched_at = now()`
5. On enqueue failure:
   - `status = 'pending'`
   - `attempts = attempts + 1`
   - `last_error = ...`
   - `available_at = now() + dispatcher retry backoff`
6. Exit promptly on context cancellation and wait for the loop to stop in `Stop`.

At-least-once semantics: a crash between enqueue and mark-dispatched produces a duplicate task. The worker's atomic claim makes the duplicate a no-op. This is intentional and must be documented.

## 10. Asynq delivery task

Create `internal/lib/job/delivery_tasks.go`.

```go
const TaskDeliver = "delivery:deliver"

type DeliveryPayload struct {
    DeliveryID string `json:"delivery_id"`
}

func NewDeliveryTask(deliveryID uuid.UUID) (*asynq.Task, error)
```

Task options:

- `asynq.Queue("deliveries")`
- `asynq.MaxRetry(0)`
- `asynq.Timeout(delivery timeout + small overhead)`

`MaxRetry(0)` is required. Retries are persisted and scheduled through the outbox, not through Asynq. Do not create two competing retry mechanisms.

The payload must contain only the delivery UUID. Do not put the URL, payload body, secret or event type in Redis.

## 11. Delivery worker

### Executor interface

To avoid an import cycle (`service` already imports `job`), define the dependency in the `job` package:

```go
type DeliveryExecutor interface {
    ExecuteDelivery(ctx context.Context, deliveryID uuid.UUID) error
}
```

Extend `JobService`:

- field `deliveryExecutor DeliveryExecutor`
- `RegisterDeliveryExecutor(e DeliveryExecutor)`
- `Start()` returns an error if no executor is registered
- `Start()` registers `mux.HandleFunc(TaskDeliver, j.handleDeliveryTask)`

Queue configuration adds `"deliveries": 6` and adjusts other weights so the configuration remains sensible. Keep the existing concurrency and logger adapter unless there is a concrete reason to change them.

### Handler

In `internal/lib/job/handlers.go`:

```go
func (j *JobService) handleDeliveryTask(ctx context.Context, t *asynq.Task) error
```

Behavior:

1. `ExtractMetadata`.
2. Unmarshal `DeliveryPayload`.
3. Validate the UUID.
4. Call `j.deliveryExecutor.ExecuteDelivery(ctx, deliveryID)`.
5. Return `nil` after any attempt outcome is persisted, including retry and terminal failure.
6. Return an error only when the outcome could not be persisted.

Returning an error for a persisted HTTP failure would make Asynq retry independently of the outbox and violate the retry design.

## 12. Delivery service

Create `internal/service/delivery_service.go`.

```go
type DeliveryService struct {
    deliveries *repository.DeliveryRepository
    outbox     *repository.OutboxRepository
    client     *webhook.Client
    keyBytes   []byte
    cfg        config.DeliveryConfig
    logger     *zerolog.Logger
}

func NewDeliveryService(...) *DeliveryService
func (s *DeliveryService) ExecuteDelivery(ctx context.Context, deliveryID uuid.UUID) error
```

`ExecuteDelivery` must follow this order:

1. Claim the delivery for an attempt.
2. Load the event, endpoint and their project relationship.
3. Handle missing, disabled or inconsistent records.
4. Decrypt the endpoint signing secret.
5. Re-validate the destination URL.
6. Build headers and sign the body.
7. Send the request.
8. Persist the attempt.
9. Persist the next state.

### Claim

Atomic update:

```sql
UPDATE deliveries
SET status = 'processing',
    attempts = attempts + 1,
    updated_at = now()
WHERE id = $1
  AND status IN ('pending', 'retry_scheduled')
  AND attempts < $2
  AND (next_attempt_at IS NULL OR next_attempt_at <= now())
RETURNING id, event_id, endpoint_id, attempts, next_attempt_at
```

If zero rows are updated, return `nil`. This covers:

- duplicate task delivery
- already delivered or failed
- not yet due
- attempts exhausted

### Load and validate

Load the delivery together with its event and endpoint in a single query. Verify `endpoint.project_id = event.project_id`.

- Endpoint deleted: deliveries cascade, so the claim usually finds nothing. Treat a missing endpoint as a no-op.
- Endpoint disabled: record an attempt with `error = "endpoint disabled"` and mark the delivery `failed`.
- Project mismatch: mark `failed` with a clear error and do not send.
- Event missing: mark `failed`.

### Decrypt

Reuse the endpoint encryption key derivation. Do not duplicate key derivation logic. Either:

- export a small helper from `EndpointService`, or
- add an internal method that accepts the already-derived key.

The decrypted secret is used only for the current attempt and must never be logged or stored.

### Send

Use the webhook client described in section 13.

### Persist the attempt

Always insert a `delivery_attempts` row after the attempt, whether the result was HTTP, a transport error, or a pre-send validation failure:

```go
DeliveryAttempt{
    ID:             uuid.New(),
    DeliveryID:     delivery.ID,
    AttemptNumber:  delivery.Attempts,
    ResponseStatus: responseStatus,
    ResponseBody:   responseBody,
    DurationMS:     durationMS,
    Error:          errorText,
    AttemptedAt:    now,
}
```

The unique constraint `(delivery_id, attempt_number)` makes duplicate attempt writes fail loudly instead of silently corrupting history.

### Transition

In one transaction:

- Success (`2xx`):
  - `status = 'delivered'`
  - `delivered_at = now()`
  - `last_response_code = code`
  - `last_error = NULL`
  - `next_attempt_at = NULL`
- Retryable failure and `attempts < MaxAttempts`:
  - `status = 'retry_scheduled'`
  - `next_attempt_at = now() + backoff`
  - `last_response_code = code` when present
  - `last_error = message`
  - insert a new outbox row with `available_at = next_attempt_at`
- Permanent failure or attempts exhausted:
  - `status = 'failed'`
  - `last_response_code = code` when present
  - `last_error = message`
  - `next_attempt_at = NULL`

The delivery update, attempt insert and outbox insert must be atomic where they belong together. Do not enqueue directly from the service.

### Response capture

- Read at most `MaxResponseBytes` from the response body.
- Convert to valid UTF-8 with `strings.ToValidUTF8`.
- Store the result in `response_body`.
- Truncate `last_error` to 1 KiB.
- Never store or log the endpoint secret, signature or authorization material.
- Never log the full response body.

## 13. HTTP client, signing and SSRF

### Signing

Create `internal/lib/security/signing.go`.

```go
func SignWebhook(secret string, timestamp time.Time, body []byte) string
func VerifyWebhook(secret string, timestamp time.Time, body []byte, signature string) bool
```

Algorithm:

```text
signed_payload = "<unix_seconds>" + "." + raw_body
signature      = hex(HMAC-SHA256(secret, signed_payload))
header value   = "v1=" + signature
```

Requirements:

- Use `hmac.New(sha256.New, []byte(secret))`.
- Use `hmac.Equal` in `VerifyWebhook`.
- Sign exactly the stored event payload bytes that are sent.
- Do not re-marshal the JSON before signing. JSONB normalization happens on read; the same bytes must be signed and transmitted.

### Headers

- `X-HookRelay-Event: <event UUID>`
- `X-HookRelay-Delivery: <delivery UUID>`
- `X-HookRelay-Timestamp: <unix seconds>`
- `X-HookRelay-Signature: v1=<hex>`
- `Content-Type: application/json`
- `User-Agent: HookRelay/<version>`

### Client

Create `internal/lib/webhook/client.go`.

```go
type Request struct {
    URL     string
    Headers http.Header
    Body    []byte
}

type Response struct {
    StatusCode int
    Body       []byte
    Duration   time.Duration
}

type Client struct { ... }

func NewClient(cfg config.DeliveryConfig, validator URLValidator) *Client
func (c *Client) Deliver(ctx context.Context, req Request) (Response, error)
```

Requirements:

- `http.Client` with an explicit total timeout.
- `CheckRedirect` returns `http.ErrUseLastResponse`.
- Treat `3xx` as permanent failure.
- Set `Proxy: nil` so environment proxies cannot bypass SSRF validation.
- Custom `net.Dialer` with `Control` that re-checks every resolved IP against prohibited ranges at connection time. This closes the DNS rebinding gap between validation and connection.
- Call `security.ValidateDestinationURL` before every attempt.
- Bound the response body read to `MaxResponseBytes`.
- Use an injectable validator and dialer for tests.
- Do not follow redirects.
- Do not retry inside the client.

### SSRF helper changes

In `internal/lib/security/url.go`:

- Export `IsProhibitedIP(ip net.IP) bool`.
- Keep `ValidateDestinationURL` behavior unchanged for existing callers.
- Add the connection-time check in the webhook client, not by weakening ingestion-time validation.

## 14. Retry policy

Defaults:

```text
max attempts:       8
initial backoff:    5s
multiplier:         2
max backoff:        1h
jitter:             full jitter
```

Backoff:

```text
base  = InitialBackoff * (Multiplier ^ (attempts - 1))
cap   = min(base, MaxBackoff)
delay = random duration in [0, cap]
```

Classification:

| Outcome | Classification |
|---|---|
| transport error, timeout | retryable |
| `408` | retryable |
| `429` | retryable |
| `5xx` | retryable |
| other `4xx` | permanent |
| `3xx` | permanent |
| invalid URL / SSRF rejection | permanent |
| secret decryption failure | permanent |
| endpoint disabled | permanent |
| endpoint/event project mismatch | permanent |

Inject a clock and a random source into the service so tests can assert exact delays without sleeping. Do not rely on wall-clock sleeps in tests.

## 15. Stale processing recovery

A worker may crash after claiming a delivery. Add recovery:

- `DeliveryRepository.RecoverStaleProcessing(ctx, lease)` finds deliveries with `status = 'processing'` and `updated_at < now() - lease`.
- For each:
  - if `attempts >= MaxAttempts`, mark `failed` with `last_error = "delivery lease expired"`.
  - otherwise mark `retry_scheduled`, set `next_attempt_at = now()`, keep the last known response/error, and insert a new outbox row in the same transaction.
- Return the affected delivery IDs so the caller can enqueue them if needed, or enqueue through the outbox only.

Run recovery from the dispatcher tick before claiming outbox rows, or from an explicit recovery method called by the dispatcher. Do not add a second background scheduler.

Document the consequence: if a process dies after the remote endpoint received the request but before the attempt was recorded, recovery can produce a duplicate HTTP delivery. This is at-least-once behavior and is acceptable.

## 16. Configuration

Add to `config.Config`:

```go
Delivery DeliveryConfig `koanf:"delivery"`
```

```go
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
}
```

Follow the existing defaults-merging pattern used for Redis and Observability. Defaults:

```text
timeout:                10s
connect timeout:        5s
max attempts:           8
initial backoff:        5s
max backoff:            1h
backoff multiplier:     2
dispatcher interval:    1s
dispatcher batch size:  50
max response bytes:     65536
processing lease:       60s
```

Validation:

- all durations > 0
- `MaxAttempts` between 1 and 20
- `MaxBackoff >= InitialBackoff`
- `BackoffMultiplier >= 1`
- `DispatcherBatchSize` between 1 and 500
- `MaxResponseBytes` between 1 KiB and 1 MiB
- `ProcessingLease > Timeout`

Environment variables follow the existing koanf convention:

```text
HOOKRELAY_DELIVERY__TIMEOUT
HOOKRELAY_DELIVERY__CONNECT_TIMEOUT
HOOKRELAY_DELIVERY__MAX_ATTEMPTS
HOOKRELAY_DELIVERY__INITIAL_BACKOFF
HOOKRELAY_DELIVERY__MAX_BACKOFF
HOOKRELAY_DELIVERY__BACKOFF_MULTIPLIER
HOOKRELAY_DELIVERY__DISPATCHER_INTERVAL
HOOKRELAY_DELIVERY__DISPATCHER_BATCH_SIZE
HOOKRELAY_DELIVERY__MAX_RESPONSE_BYTES
HOOKRELAY_DELIVERY__PROCESSING_LEASE
```

Update `.env.example` and the README configuration table.

## 17. Repository layer

### `DeliveryRepository`

Add:

- `GetWithEventAndEndpoint(ctx, id)` — joined read including event payload, event type, endpoint URL, endpoint secret and project IDs.
- `ClaimForAttempt(ctx, id, maxAttempts)` — atomic claim returning the delivery and attempt number.
- `CreateAttempt(ctx, attempt)` — immutable insert.
- `MarkDelivered(ctx, tx, id, result)` — or accept `pgx.Tx` where the caller needs atomicity.
- `MarkRetryScheduled(ctx, tx, id, nextAttemptAt, result)`.
- `MarkFailed(ctx, id, result)`.
- `RecoverStaleProcessing(ctx, lease)` — transactionally updates stale rows and inserts outbox rows.
- `ListAttempts(ctx, deliveryID)` — for tests and future APIs.

Keep SQL inside the repository. Do not put Asynq or HTTP concerns here.

### `OutboxRepository`

Create `internal/repository/outbox_repository.go`.

- `Enqueue(ctx, tx, message)` — accepts `pgx.Tx` so ingestion and retry transitions can join.
- `ClaimPending(ctx, batchSize, lease)` — `FOR UPDATE SKIP LOCKED`.
- `MarkDispatched(ctx, id)`.
- `MarkFailed(ctx, id, error)`.
- `Reschedule(ctx, id, availableAt, error)`.
- `ResetStaleProcessing(ctx, lease)`.

Add `Outbox *OutboxRepository` to `repository.Repositories` and wire it in `NewRepositories`.

If the repository interfaces exist for other entities, follow the same pattern. Do not create interfaces where the repository does not already use them.

## 18. Service wiring and lifecycle

### Services

Add to `service.Services`:

- `Delivery *DeliveryService`
- `Outbox *OutboxDispatcher`

`NewServices` constructs them from existing repositories and the existing `Job` service. Do not add a new dependency container.

### Startup

`server.New` must no longer start the Asynq server. Remove the implicit `go jobService.Start()`.

`cmd/hookrelay/main.go` becomes responsible for:

1. Loading config and logger.
2. Creating the server.
3. Creating repositories.
4. Creating services.
5. Registering the delivery executor:

   ```go
   services.Job.RegisterDeliveryExecutor(services.Delivery)
   ```

6. Starting jobs and handling the error:

   ```go
   if err := services.Job.Start(); err != nil { ... }
   ```

7. Starting the outbox dispatcher with the signal context.
8. Starting HTTP.

### Shutdown

Correct the order. Jobs must stop before the database closes.

```text
1. stop outbox dispatcher
2. drain HTTP server
3. stop Asynq jobs
4. close database
5. close cache
```

Update `server.Shutdown` and/or `main` so this order is guaranteed. Do not leave the current DB-before-jobs order in place.

### Tests

Existing tests that construct `server.Server` without a job service must keep working. Guard `Stop` against a nil job service as the current code does.

## 19. Security requirements

- Never log plaintext endpoint secrets, signatures or full event payloads.
- Re-validate destination URLs and resolved IPs at delivery time.
- Check IPs again at connection time to prevent DNS rebinding.
- Disable redirects.
- Do not use environment proxies.
- Apply bounded connect and total timeouts.
- Bound the response body size.
- Verify project consistency between the event and the endpoint before sending.
- Do not put secrets or payloads into Redis.
- Use constant-time comparison when verifying signatures.
- Keep the decrypted secret scoped to the attempt.

## 20. Errors and observability

- Wrap errors with context, matching existing repository/service style.
- Persist attempt outcomes; do not return HTTP failures as worker errors.
- Log structured fields:
  - `delivery_id`
  - `event_id`
  - `endpoint_id`
  - `attempt`
  - `status_code`
  - `duration_ms`
  - `outcome`
- On retry, log `next_attempt_at` and the computed delay.
- Use the existing zerolog logger. Do not add a logging library.
- Do not log response bodies or headers that may contain secrets.

## 21. Testing requirements

### Unit tests

- `SignWebhook` known-answer vector.
- `VerifyWebhook` accepts a valid signature and rejects tampering.
- Signature format is exactly `v1=<hex>`.
- Retry classification table.
- Backoff growth, cap and jitter bounds with injected randomness.
- `webhook.Client`:
  - does not follow redirects
  - honors timeout
  - truncates response body
  - rejects prohibited IPs at connection time
  - uses the injectable validator
- `security.IsProhibitedIP` table:
  - loopback
  - private
  - link-local
  - multicast
  - unspecified
  - public

### Repository integration tests

Use `testing.SetupTest`, `SetupTestDB` and the existing helpers. Do not mock the database.

- Ingestion inserts event + deliveries + outbox atomically.
- A forced failure rolls back all three.
- `ClaimPending` with `SKIP LOCKED` cannot double-claim.
- `ClaimForAttempt` returns zero rows for:
  - wrong status
  - not due
  - attempts exhausted
  - duplicate execution
- Attempt numbers are unique per delivery.
- Retry transition and outbox insert commit together.
- Stale processing recovery creates a retry outbox row.
- Stale processing recovery marks exhausted deliveries failed.
- Migration 010 backfills outbox rows for pre-existing pending deliveries.

### Service integration tests

- Ingest → outbox → dispatcher → executed delivery → `delivered`.
- `2xx` marks delivered and records the attempt.
- `400` marks failed immediately.
- `500` schedules a retry and does not mark delivered.
- Retry then success marks delivered with two attempts.
- Attempt exhaustion marks failed.
- Duplicate task execution performs one attempt.
- Disabled endpoint fails without an HTTP request.
- Event/endpoint project mismatch fails without an HTTP request.
- Endpoint secret decryption failure marks failed.

### Dispatcher tests

- Successful enqueue marks the outbox row dispatched.
- Enqueue failure keeps the row pending, increments attempts and sets backoff.
- Stale processing outbox rows are reset.
- Context cancellation stops the loop.

### HTTP-level tests

- A test receiver verifies the signature from headers and raw body.
- The bytes sent equal the stored event payload bytes.
- Response body cap is enforced.
- Transport errors record an attempt without a status code.
- Redirect responses are treated as permanent failures.

### Test infrastructure

- Use `httptest` receivers.
- Inject the URL validator and dialer so local test servers are reachable.
- Do not weaken production SSRF validation to make tests pass.
- Inject clock and randomness for deterministic backoff assertions.

### Commands

Run and report actual results:

```sh
gofmt -l .
go vet ./...
go build ./...
go test ./... -count=1
git diff --check
```

Do not claim tests passed unless they were executed.

## 22. Documentation

Update:

- `README.md`:
  - delivery lifecycle
  - retry defaults
  - signature verification example
  - required process topology
  - new configuration variables
- `.env.example`:
  - all `HOOKRELAY_DELIVERY__*` variables
- `ARCHITECTURE.md`:
  - outbox → dispatcher → Asynq → worker flow
  - at-least-once semantics
  - database-scheduled retries
  - stale lease recovery
  - note that manual replay and dead-letter admin are future work

Do not document APIs or configuration that are not implemented.

## 23. Definition of done

A phase is complete only when:

- [x] Migration 010 applies cleanly up and down.
- [x] Event ingestion commits event + deliveries + outbox atomically.
- [x] The dispatcher enqueues only due pending messages.
- [x] Enqueue failures do not lose deliveries.
- [x] The worker performs signed HTTP deliveries with SSRF protections.
- [x] Each attempt is persisted exactly once per attempt number.
- [x] Delivered, retry and failed transitions match the policy.
- [x] Retry delays use exponential backoff with jitter and the configured cap.
- [x] Duplicate task execution is a no-op.
- [x] Stale `processing` deliveries are recovered.
- [x] Jobs stop before the database closes.
- [x] Startup injects the delivery executor without globals or cycles.
- [x] Existing tests still pass.
- [x] New tests cover the behaviors listed above.
- [x] Documentation and `.env.example` are updated.
- [x] No public API behavior regresses.

## 24. Out-of-scope verification

Confirm explicitly that this phase does not implement:

- manual replay endpoint
- dead-letter administration endpoint
- public delivery or attempt read APIs
- separate worker binary
- Asynq-level delivery retries
- per-endpoint retry overrides
- `Retry-After` handling
- exactly-once delivery semantics

## 25. Required implementation report

Report:

1. What was implemented.
2. Which existing patterns were reused.
3. Which files were created.
4. Which files were modified.
5. Which migration was applied and the resulting schema version.
6. Which tests were executed and their actual results.
7. Startup and shutdown lifecycle changes.
8. Known limitations, including at-least-once delivery and the stale-lease recovery window.
9. Any deviations from `product.md` or `AGENTS.md`.

## Final instruction

**Extend the existing delivery, repository, service and job architecture. Do not replace it.**

Retries belong to the database and the outbox. Asynq is transport only. The database is the source of truth.
