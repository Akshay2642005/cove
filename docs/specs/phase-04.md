# Phase 04 — Delivery Management, Dead Letter and Manual Replay

## 1. Objective

Make failed deliveries visible, inspectable and recoverable.

This phase adds the delivery management API, immutable attempt history reads, dead letter semantics and manual replay. It builds directly on the Phase 03 delivery engine and does not change ingestion, signing or retry behaviour.

## 2. Why this phase exists

Phase 03 can deliver, retry and terminally fail a webhook, but an operator or customer still cannot inspect a delivery, read its attempt history or recover a failed delivery. The product also requires an auditable replay operation that preserves the original event and history while preventing duplicate concurrent replay scheduling.

This phase closes that gap using the existing repository, service, handler and router layers.

## 3. Mandatory engineering instructions

Before writing code:

1. Read `AGENTS.md`.
2. Read `docs/product.md`.
3. Read `docs/specs/phase-01.md`.
4. Read `docs/specs/phase-02.md`.
5. Read `docs/specs/phase-02b.md`.
6. Read `docs/specs/phase-03.md`.

Then inspect the actual implementations, not just the file names:

- `internal/model/delivery.go`
- `internal/repository/delivery_repository.go`
- `internal/repository/outbox_repository.go`
- `internal/repository/repositories.go`
- `internal/service/delivery_service.go`
- `internal/service/services.go`
- `internal/handler` package
- `internal/router` package
- `internal/server/server.go`
- `cmd/hookrelay/main.go`
- `internal/testing`

Mandatory rules:

- Extend the existing architecture. Do not introduce a new one.
- Reuse `database.WithTx` for transactions.
- Reuse `errs` for HTTP-facing errors.
- Reuse `propagation` for request-scoped identity.
- Reuse the existing authentication and project middleware.
- Reuse `internal/testing` helpers. Do not mock the database.
- All schema changes go through tern migrations.
- Do not add dependencies unless the existing stack cannot do the job.

## 4. Scope

### Included

- Migration `011_delivery_management.sql`.
- Delivery management routes.
- Delivery detail and attempt history responses.
- Project-scoped delivery listing with filters and pagination.
- Dead letter semantics for terminally failed deliveries.
- Manual replay with an auditable replay record.
- Replay concurrency control.
- Replay attempt distinction.
- Handler and router registration.
- Tests.
- Documentation updates.

### Explicitly excluded

- Metrics dashboards or alert rules.
- Separate worker binary.
- Custom retry policies per endpoint.
- Replay of non failed deliveries.
- Bulk replay.
- Replay time windows.
- Organization or multi-tenant management.
- Public anonymous delivery access.
- Changes to ingestion, signing, retry or dispatcher behaviour.

## 5. Current-state gaps

| Gap | Location |
|---|---|
| No delivery read API | `internal/handler`, `internal/router` |
| No project-scoped delivery repository methods | `internal/repository/delivery_repository.go` |
| No replay service or audit record | `internal/service` |
| No delivery detail or attempt response models | `internal/model/delivery.go` |
| `Handlers` has no delivery handler | `internal/handler/handlers.go` |
| Dead letter is only an implicit failed status | `internal/model/delivery.go` |

## 6. Migration `011_delivery_management.sql`

Create `internal/database/migrations/011_delivery_management.sql`.

```sql
ALTER TABLE deliveries
    ADD COLUMN replay_of_delivery_id UUID REFERENCES deliveries (id) ON DELETE SET NULL;

CREATE INDEX idx_deliveries_project_replay
    ON deliveries (replay_of_delivery_id)
    WHERE replay_of_delivery_id IS NOT NULL;

CREATE TABLE delivery_replays (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    replay_delivery_id UUID NOT NULL REFERENCES deliveries (id) ON DELETE CASCADE,
    project_id UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    requested_by_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_delivery_replays_original
    ON delivery_replays (original_delivery_id, created_at DESC);

CREATE INDEX idx_delivery_replays_project
    ON delivery_replays (project_id, created_at DESC);

ALTER TABLE delivery_attempts
    ADD COLUMN is_replay BOOLEAN NOT NULL DEFAULT false;
```

### Migration rules

- `replay_of_delivery_id` is null for normal deliveries.
- A replay delivery references the original failed delivery.
- `delivery_replays` is the audit record for a replay request.
- `is_replay` marks attempts that belong to a replay delivery.
- Do not modify migration `010_delivery_engine.sql` or any applied migration.
- Verify the migration applies cleanly on a fresh database and on a database containing Phase 03 deliveries.

## 7. Data model

Extend `internal/model/delivery.go`.

```go
type DeliveryDetailResponse struct {
    ID                 uuid.UUID  `json:"id"`
    EventID            uuid.UUID  `json:"event_id"`
    EndpointID         uuid.UUID  `json:"endpoint_id"`
    Status             string     `json:"status"`
    Attempts           int        `json:"attempts"`
    NextAttemptAt      *time.Time `json:"next_attempt_at,omitempty"`
    LastResponseCode   *int       `json:"last_response_code,omitempty"`
    LastError          *string    `json:"last_error,omitempty"`
    DeliveredAt        *time.Time `json:"delivered_at,omitempty"`
    CreatedAt          time.Time  `json:"created_at"`
    UpdatedAt          time.Time  `json:"updated_at"`
    ReplayOfDeliveryID *uuid.UUID `json:"replay_of_delivery_id,omitempty"`
}

type DeliveryAttemptResponse struct {
    ID             uuid.UUID `json:"id"`
    DeliveryID     uuid.UUID `json:"delivery_id"`
    AttemptNumber  int       `json:"attempt_number"`
    ResponseStatus *int      `json:"response_status,omitempty"`
    ResponseBody   *string   `json:"response_body,omitempty"`
    DurationMS     int       `json:"duration_ms"`
    Error          *string   `json:"error,omitempty"`
    AttemptedAt    time.Time `json:"attempted_at"`
    IsReplay       bool      `json:"is_replay"`
}

type ReplayDeliveryResponse struct {
    DeliveryID         uuid.UUID `json:"delivery_id"`
    OriginalDeliveryID uuid.UUID `json:"original_delivery_id"`
    Status             string    `json:"status"`
}

type DeliveryListFilter struct {
    Status     string
    EndpointID *uuid.UUID
    EventID    *uuid.UUID
    Limit      int
    Offset     int
}
```

Add converters `DeliveryDetailFromModel` and `DeliveryAttemptFromModel`. Do not change `DeliverySummaryResponse` or event response shapes.

## 8. Delivery management API

Base path remains `/api/v1`. All routes below use `RequireAuth` and `RequireProject`.

| Method | Route | Description |
|---|---|---|
| GET | `/deliveries` | List deliveries for the selected project |
| GET | `/deliveries/:id` | Get one delivery |
| GET | `/deliveries/:id/attempts` | Get attempt history |
| POST | `/deliveries/:id/replay` | Replay a failed delivery |

List query parameters: `status`, `endpoint_id`, `event_id`, `limit` (default 20, max 100), `offset` (default 0).

Replay accepts only deliveries whose status is `failed`. It creates a new pending delivery for the same event and endpoint, creates its outbox row, and creates an audit record. Return 202 with the new delivery identifier and `pending` status.

Return 409 when the delivery is not failed or a replay is already scheduled for the original delivery. Return 404 when the delivery does not exist or belongs to another project.

## 9. Dead letter handling

A delivery becomes dead letter when it reaches `failed`. This phase does not introduce a new status. Failed deliveries remain visible through the management API and can be replayed.

- Failed deliveries are never retried automatically.
- Failed deliveries remain in the database.
- Failed deliveries can be replayed manually.
- Replay does not mutate the original failed delivery.
- Original attempt history remains immutable.

## 10. Manual replay

Create `DeliveryService.ReplayDelivery(ctx, projectID, userID, deliveryID)`.

Steps:

1. Start a transaction.
2. Lock the original delivery row together with its event and endpoint.
3. Verify project ownership through the event.
4. Require `status = 'failed'`.
5. Check for an existing pending, processing or retry scheduled delivery with `replay_of_delivery_id = original delivery id`.
6. If one exists, return a conflict error.
7. Create a new delivery with a new UUID, same event ID and endpoint ID, `status = 'pending'`, `attempts = 0`, `replay_of_delivery_id = original delivery ID`.
8. Insert one outbox row for the new delivery.
9. Insert one `delivery_replays` audit row with the original delivery, new delivery, project and requesting user.
10. Commit.

The new delivery is then dispatched by the existing outbox dispatcher and executed by the existing worker. No new queue or worker is introduced.

Replay attempt distinction:

- A replay delivery has `replay_of_delivery_id` set.
- Attempts created for a replay delivery set `is_replay = true`.
- The worker determines `is_replay` from the delivery row when creating the attempt.
- Normal deliveries keep `is_replay = false`.

The `delivery_replays` table is append only. Do not update or delete audit rows.

## 11. Repository layer

`DeliveryRepository` gains:

- `GetByIDAndProject(ctx, deliveryID, projectID)` joined read including event and endpoint data.
- `ListByProject(ctx, projectID, filter)` count and rows.
- `ScheduleReplay(ctx, originalDeliveryID, projectID, userID)` transactional replay creation.
- `HasPendingReplay(ctx, originalDeliveryID)` boolean check used inside the transaction.
- `CreateReplayAudit(ctx, tx, replay)` insert into `delivery_replays`.

Reuse `OutboxRepository.Enqueue`. No new outbox methods are required.

## 12. Service layer

Add to `service.Services`: `Delivery *DeliveryService` already exists from Phase 03.

`DeliveryService` gains:

- `ListDeliveries(ctx, projectID, filter) ([]model.DeliveryDetailResponse, int, error)`
- `GetDelivery(ctx, projectID, deliveryID) (*model.DeliveryDetailResponse, error)`
- `ListDeliveryAttempts(ctx, projectID, deliveryID) ([]model.DeliveryAttemptResponse, error)`
- `ReplayDelivery(ctx, projectID, userID, deliveryID) (*model.ReplayDeliveryResponse, error)`

Service rules:

- Verify project ownership before returning or replaying a delivery.
- Validate list filters.
- Convert repository models to response models.
- Do not expose endpoint secrets.
- Do not enqueue directly. Replay uses the outbox repository inside the transaction.

## 13. Handler and router

Create `internal/handler/delivery_handler.go`.

```go
type DeliveryHandler struct {
    service *service.DeliveryService
    logger  *zerolog.Logger
}

func NewDeliveryHandler(service *service.DeliveryService, logger *zerolog.Logger) *DeliveryHandler
```

Methods: `ListDeliveries`, `GetDelivery`, `GetDeliveryAttempts`, `ReplayDelivery`.

Add `Delivery *DeliveryHandler` to `handler.Handlers` and construct it in `NewHandlers`.

Register routes in the versioned group:

```go
deliveries := v1.Group("/deliveries", middleware.RequireAuth, middleware.RequireProject)
deliveries.GET("", h.Delivery.ListDeliveries)
deliveries.GET("/:id", h.Delivery.GetDelivery)
deliveries.GET("/:id/attempts", h.Delivery.GetDeliveryAttempts)
deliveries.POST("/:id/replay", h.Delivery.ReplayDelivery)
```

## 14. Security requirements

- Enforce project ownership for every delivery route.
- Never expose endpoint secrets.
- Validate UUID path and query parameters.
- Prevent replay of deliveries that are not failed.
- Prevent concurrent duplicate replay scheduling with row locking.
- Do not allow cross-project delivery access.
- Do not log request bodies or secrets.

## 15. Testing requirements

### Repository integration tests

- List deliveries by project with status filter.
- List deliveries by project with endpoint filter.
- List deliveries by project with event filter.
- Pagination returns stable ordering and total count.
- Get delivery by ID enforces project ownership.
- Replay creates a new delivery, outbox row and audit row.
- Replay rejects non failed deliveries.
- Replay rejects a second concurrent replay.
- Replay preserves the original delivery and its attempts.

### Service tests

- List, get and attempts return project-scoped data.
- Invalid filters return bad request.
- Replay returns the new delivery identifier.
- Replay of a non failed delivery returns conflict.
- Duplicate replay returns conflict.

### Handler tests

- Routes return 200, 404 and 409 as expected.
- Query parameter parsing works.
- Replay returns 202.

### Integration tests

- Replay a failed delivery and observe it become delivered.
- Replay attempts are marked `is_replay = true`.
- Original delivery remains failed with original attempts.
- Cross-project replay returns 404.

Commands:

```sh
gofmt -l .
go vet ./...
go build ./...
go test ./... -count=1
git diff --check
```

Do not claim tests passed unless they were executed.

## 16. Documentation

Update `README.md` with delivery management routes, replay behaviour, dead letter meaning and attempt history shape. Update `ARCHITECTURE.md` with delivery management and replay flow and the auditability note. No new environment variables are expected.

## 17. Definition of done

- [x] Migration 011 applies cleanly up and down.
- [x] Delivery list, get and attempts routes work.
- [x] Routes enforce project ownership.
- [x] Failed deliveries can be replayed.
- [x] Replay creates a new delivery and outbox row.
- [x] Replay creates an audit record.
- [x] Concurrent duplicate replay is rejected.
- [x] Replay attempts are marked as replay.
- [x] Original delivery and history remain unchanged.
- [x] Existing tests still pass.
- [x] New tests cover the behaviours listed above.
- [x] Documentation is updated.
- [x] No public API behaviour regresses.

## 18. Out-of-scope verification

Confirm explicitly that this phase does not implement:

- metrics dashboards
- separate worker binary
- custom retry policies per endpoint
- bulk replay
- replay time windows
- multi-tenant organization management
- non failed delivery replay

## 19. Required implementation report

Report:

1. What was implemented.
2. Which existing patterns were reused.
3. Which files were created.
4. Which files were modified.
5. Which migration was applied and the resulting schema version.
6. Which tests were executed and their actual results.
7. Security and ownership checks added.
8. Known limitations.
9. Any deviations from `product.md` or `AGENTS.md`.

## Final instruction

**Extend the existing delivery, repository, service, handler and router architecture. Do not replace it.**

Dead letter is a state, not a new system. Replay is a new delivery with an audit trail, not a mutation of the original.
