<p align="center">
  <picture>
    <img src="assets/logo-light.svg" alt="Cove" width="72" height="72" />
  </picture>
</p>

<h1 align="center">Cove</h1>

<p align="center">
  <strong>Reliable, developer-first webhook delivery.</strong><br />
  Publish an event once. Cove handles retries, HMAC-SHA256 signatures,
  idempotency, replay, and a complete delivery history you can audit at any time.
</p>

<p align="center">
  <a href="https://go.dev"><img src="https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white" alt="Go" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License: MIT" /></a>
  <a href="#"><img src="https://img.shields.io/badge/build-passing-brightgreen" alt="Build" /></a>
  <a href="https://www.postgresql.org"><img src="https://img.shields.io/badge/Postgres-16-336791?logo=postgresql&logoColor=white" alt="Postgres" /></a>
  <a href="https://redis.io"><img src="https://img.shields.io/badge/Redis-8-DC382D?logo=redis&logoColor=white" alt="Redis" /></a>
</p>

Cove is a production-grade webhook delivery platform: a signed ingestion API,
a transactional outbox, an asynchronous delivery engine with exponential
backoff, SSRF-protected HTTP dispatch, and an OpenTelemetry-instrumented
pipeline. It ships as a single Go binary backed by Postgres and Redis, plus a
marketing site and an admin dashboard in the same Bun workspace.

---

## Table of contents

- [Why Cove](#why-cove)
- [Architecture](#architecture)
- [Features](#features)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [API overview](#api-overview)
- [Delivery pipeline](#delivery-pipeline)
- [Development](#development)
- [Testing](#testing)
- [Security](#security)
- [Contributing](#contributing)
- [License](#license)

---

## Why Cove

Most webhook implementations are an afterthought: a goroutine, a retry loop, and
a prayer. Cove treats delivery as a first-class system:

- **Nothing is lost.** Events, deliveries, and outbox rows commit in a single
  database transaction. Redis is only the transport — a broker outage never
  drops a committed event.
- **At-least-once, on purpose.** Up to eight attempts on a 5 s → 1 h
  exponential backoff with jitter. Every attempt is recorded with timing and
  response details.
- **Verifiable.** Every request carries an HMAC-SHA256 signature over the raw
  body. Rotate signing secrets per endpoint without downtime.
- **Idempotent by default.** An `Idempotency-Key` makes publishing safe to
  retry — same key, same payload returns the original event, never a duplicate.
- **Replayable.** Re-send any failed delivery from its full attempt history
  with one call.
- **Observable.** OpenTelemetry traces and metrics for every hop, plus
  structured JSON logs you can search by request ID.

---

## Architecture

```mermaid
flowchart LR
    A[Your app] -->|POST /api/v1/events<br/>Idempotency-Key| B[Cove API]
    B -->|single tx| C[(Postgres<br/>events · deliveries · outbox)]
    C -->|outbox dispatcher| D[(Redis)]
    D -->|asynq queue| E[Delivery worker]
    E -->|SSRF check · sign · POST| F[Your endpoint]
    F -->|2xx| E
    E -->|non-2xx / timeout| D
    G[Replay API] -->|re-queue| D
```

### Request flow

```mermaid
sequenceDiagram
    participant C as Client
    participant E as Echo + middleware
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as Postgres
    C->>E: POST /api/v1/events (JWT + Idempotency-Key)
    E->>E: Clerk auth, rate limit, request ID, context enhance
    E->>H: Handle(ctx, req)
    H->>S: Create(ctx, req)
    S->>R: Insert event + deliveries + outbox (one tx)
    R->>DB: COMMIT
    S-->>H: event + delivery count
    H-->>C: 202 Accepted
    DB->>D: outbox dispatcher relays to Redis
    D->>W: worker picks up delivery
    W->>Endpoint: signed POST
```

The HTTP layer never leaks past the handler. Everything below speaks plain
`context.Context`, so services stay testable and reusable from background jobs.

---

## Features

| Capability | Details |
|---|---|
| **Ingestion** | `POST /api/v1/events` with `Idempotency-Key`; 202 with delivery count |
| **Transactional outbox** | Event + deliveries + outbox rows in one DB transaction |
| **Async delivery** | asynq workers over Redis; critical / default / low queues |
| **Signing** | HMAC-SHA256 over `<timestamp>.<body>`, `X-Cove-Signature: v1=<hex>` |
| **Retries** | Up to 8 attempts, 5 s → 1 h exponential backoff + jitter |
| **States** | `pending → processing → delivered \| retry_scheduled \| failed` |
| **Idempotency** | DB-enforced, project-scoped, payload-aware (409 on mismatch) |
| **Replay** | `POST /api/v1/deliveries/:id/replay` → 202, history preserved |
| **SSRF protection** | Scheme, DNS, and connection-target validation; redirects disabled |
| **Observability** | OpenTelemetry traces + metrics, structured JSON logs, request IDs |
| **Tenancy** | Clerk users → projects → endpoints; project-scoped API keys (`hrk_`) |

---

## Quick start

**Prerequisites:** Go 1.27+, Docker, [Task](https://taskfile.dev), and
[Bun](https://bun.sh) 1.4+ (for the site and dashboard).

```bash
git clone https://github.com/Akshay2642005/cove.git
cd cove
bun install                              # workspace dependencies
cd apps/backend && go mod download && cd ../..
cp apps/backend/.env.example apps/backend/.env
```

Open `apps/backend/.env` and set `COVE_AUTH.SECRET_KEY` to a real Clerk secret
key (test-mode is fine locally). Then:

```bash
task compose:up      # Postgres 16 + Redis 8 in Docker
task migrations:up   # create tables
task run             # API on :8080
```

Verify:

```bash
curl -s http://localhost:8080/healthz   # 200 OK
```

Web apps:

```bash
bun run dev          # site :3000 and dashboard :3001 via Turbo
bun run build        # build both Next.js apps
```

The dashboard needs `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY` and
`CLERK_SECRET_KEY` in `apps/dashboard/.env.local`; see
`apps/dashboard/.env.example`.

Daily commands:

```bash
task test                          # full suite (needs Docker)
task migrations:new name=add_x     # scaffold a migration
task tidy                          # format, tidy modules, verify deps
bun run typecheck                  # all workspaces
bun run lint                       # all workspaces
task compose:down                  # stop infra, keep data
task compose:down-v                # stop infra and wipe data
```

---

## Configuration

All settings come from the environment. Variables start with `COVE_` and use
dots to mirror the config structs (`COVE_SERVER.PORT` → `Config.Server.Port`).
The app validates everything at startup and refuses to boot on misconfiguration.

See [`apps/backend/.env.example`](apps/backend/.env.example) for the full list. Key areas:

| Area | Highlights |
|---|---|
| **Server** | Ports, timeouts, CORS origins, graceful-shutdown budgets |
| **Database** | Connection details, pool sizing, `AUTO_MIGRATE` |
| **Auth** | Clerk secret key (the one value with no usable default) |
| **Redis** | Topology (`single`/`cluster`/`sentinel`), TLS flags for managed providers |
| **Integrations** | Resend API key for email |
| **Observability** | Log level/format, OTel endpoints (disabled by default), readiness checks |

---

## API overview

Protected routes expect `Authorization: Bearer <clerk-jwt>`. Project-scoped
routes also require `X-Cove-Project: <project-uuid>`.

| Method | Path | Auth | What it does |
|---|---|---|---|
| GET | `/healthz` | — | Liveness |
| GET | `/readyz` | — | Readiness (DB + Redis) |
| POST | `/api/v1/projects` | Clerk | Create a project |
| GET | `/api/v1/projects` | Clerk | List projects |
| POST | `/api/v1/api-keys` | Clerk + project | Create a project API key (plaintext once) |
| POST | `/api/v1/endpoints` | Clerk + project | Register an endpoint (returns signing secret once) |
| GET | `/api/v1/endpoints` | Clerk + project | List endpoints |
| PUT | `/api/v1/endpoints/:id/subscriptions` | Clerk + project | Replace event subscriptions |
| POST | `/api/v1/events` | Project API key | Publish an event (requires `Idempotency-Key`) |
| GET | `/api/v1/events/:id` | Clerk + project | Event + delivery summaries |
| GET | `/api/v1/deliveries` | Clerk + project | List deliveries (filterable) |
| POST | `/api/v1/deliveries/:id/replay` | Clerk + project | Replay a failed delivery (202) |

Full request/response shapes and limits are documented in
[`docs/product.md`](docs/product.md).

### Publishing an event

```sh
curl -X POST "$COVE_BASE_URL/api/v1/events" \
  -H "Authorization: Bearer $PROJECT_API_KEY" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-123-created" \
  -d '{"type":"order.created","data":{"order_id":"order_123","amount":1499}}'
```

Response `202 Accepted`:

```json
{
  "id": "9f0a...",
  "project_id": "1111...",
  "type": "order.created",
  "created_at": "2026-11-20T10:00:00Z",
  "deliveries_created": 2
}
```

---

## Delivery pipeline

```mermaid
flowchart TB
    A[1. Publish<br/>POST /api/v1/events] --> B[2. Outbox<br/>event + deliveries + outbox rows in one tx]
    B --> C[3. Dispatcher<br/>relay committed rows to Redis]
    C --> D[4. Worker<br/>SSRF check, sign, POST with timeouts]
    D --> E[5. Endpoint<br/>verify signature, return 2xx]
    E -->|non-2xx / timeout| C
    F[Replay API] --> C
```

Delivery states: `pending → processing → delivered | retry_scheduled | failed`.

---

## Development

### Project layout

```
cove/
├── apps/
│   ├── backend/         # Go API (module `backend`)
│   │   ├── cmd/cove/    # entry point
│   │   ├── internal/    # handler, service, repository, model, router, ...
│   │   ├── e2e/         # smoke, failure, load, request collections
│   │   ├── mocks/       # local webhook receiver
│   │   └── templates/   # HTML email templates
│   ├── site/            # marketing site (Next.js static export)
│   └── dashboard/       # admin dashboard (Next.js + Clerk)
├── packages/
│   ├── ui/              # @cove/ui shared primitives
│   └── api-client/      # @cove/api-client typed client
├── docs/                # product spec + phase specs
├── compose.yaml         # local infrastructure + API
└── package.json         # Bun workspaces + Turbo
```

### Adding a resource

Follow the layered rhythm — model → migration → repository → service →
handler → routes. Each layer receives its dependencies from the one above;
the compiler guides you if you miss a step. See the existing `posts` resource
as the reference implementation.

### Code style

- `gofmt` + `golangci-lint` (see `.golangci.yml`).
- Errors are RFC 7807 Problem Details (`apps/backend/internal/errs`).
- No global state; dependencies are injected via constructors in `main.go`.
- `context.Context` flows through every layer; `echo.Context` stops at the handler.

---

## Testing

```bash
task test   # needs Docker running
```

Tests run against real Postgres and Redis via testcontainers — no mocks that
drift from reality. Follow the existing shape: `*_test.go` next to the code,
table-driven cases with `testify/require`, real database for storage, no
dependence on `.env` or shared state.

---

## Local end-to-end testing

A small mock webhook receiver and smoke harness live under
`apps/backend/mocks/` and `apps/backend/e2e/` (not required by `go test`):

```bash
# 1. Start Cove + infra (+ Jaeger + receiver) in one command
docker compose -f compose.yaml -f apps/backend/e2e/docker-compose.test.yml up -d --build

# 2. Run the mock receiver directly (alternative to the compose service)
(cd apps/backend && go run ./mocks/receiver)   # listens on :9090, PORT to override
#    NOTE: Cove rejects localhost/private IPs as endpoint URLs (SSRF protection),
#    so expose the receiver via a public URL for delivery testing, e.g.
#    cloudflared tunnel --url http://localhost:9090  -> https://<random>.trycloudflare.com

# 3. Exercise the full delivery flow. Token is minted automatically when
#    COVE_AUTH__SECRET_KEY is a real Clerk key (sk_test_... / sk_live_...).
./apps/backend/e2e/smoke.sh
#    Or mint one explicitly:
#    CLERK_TOKEN=$(./apps/backend/e2e/get-clerk-token.sh) ./apps/backend/e2e/smoke.sh
```

The receiver accepts `?status=500&delay=2s` on its URL so you can drive retries,
timeouts, dead-lettering and backoff without a real consumer. Request
simulations for every endpoint are in `apps/backend/e2e/requests/*.http` (VS Code REST
Client / JetBrains HTTP Client). Jaeger UI is at http://localhost:16686.

## Failure injection and load testing

```bash
task test:failure          # deterministic failure modes
task test:failure:nightly # worker termination and DNS change
task test:load:ingestion  # k6 ingestion scenario
task test:load:read        # k6 read API scenario
task test:load:delivery    # k6 delivery pipeline scenario

# Run all available scenarios with one script:
./apps/backend/e2e/run-load-tests.sh
```

Failure tests use real Postgres and Redis through testcontainers. k6 reports are
written to `apps/backend/e2e/load/reports`. Set `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` only
in development and test environments.

---

## Observability

OpenTelemetry is disabled by default. Enable it with environment variables:

```sh
COVE_OBSERVABILITY__TRACING__ENABLED=true
COVE_OBSERVABILITY__TRACING__ENDPOINT=localhost:4317
COVE_OBSERVABILITY__TRACING__INSECURE=true
COVE_OBSERVABILITY__METRICS__ENABLED=true
COVE_OBSERVABILITY__METRICS__ENDPOINT=localhost:4317
COVE_OBSERVABILITY__METRICS__INTERVAL=15s
```

- **Tracing** emits spans for `delivery.execute`, `delivery.claim`,
  `delivery.load_execution`, `webhook.deliver`, `outbox.dispatch` and
  `job.delivery.handle`, with error recording on every failure path.
- **Metrics** (when enabled) include `cove.delivery.attempts`,
  `cove.delivery.duration`, `cove.delivery.retries_scheduled`,
  `cove.delivery.dead_letters`, `cove.outbox.messages_claimed`,
  `cove.outbox.messages_dispatched`, `cove.outbox.dispatch_errors` and
  `cove.outbox.pending`, plus the HTTP server metrics from the middleware.
- **Logs** are structured JSON (production) or console (development) via
  zerolog. Every delivery attempt log carries `delivery_id`, `event_id`,
  `endpoint_id`, `project_id`, `attempt`, `status_code`, `duration_ms`,
  `outcome`, `is_replay`, `error` (when present) and `trace_id` (when a span
  is active). Dispatcher logs carry `claimed`, `dispatched`, `errors`,
  `recovered` and `oldest_pending_available_at`.

## Security

- **Authentication:** Clerk JWT validation; project API keys stored as
  SHA-256 hashes with a short prefix.
- **Authorization:** project ownership enforced on every scoped route;
  missing/malformed project header → 400, non-owned project → 404.
- **SSRF protection:** only `http`/`https`; localhost and private, link-local,
  multicast and unspecified addresses (including cloud metadata
  `169.254.169.254`) are rejected at validation time and again at connection
  time to defeat DNS rebinding; redirects are not followed; request and response
  sizes are bounded.
- **Signing:** HMAC-SHA256 over `<timestamp>.<body>` with constant-time
  verification; per-endpoint secret rotation invalidates the previous secret.
  See [docs/signing.md](docs/signing.md).
- **Secrets at rest:** endpoint signing secrets are encrypted with AES-256-GCM
  using `COVE_AUTH.ENCRYPTION_KEY`; API keys are stored as SHA-256 hashes.
  Rotating the encryption key invalidates stored secrets.
- **Rate limiting:** Redis-backed sliding window (Lua, `ZSET`) applies to all
  routes including `/api/v1`; keys are `ip:<realIP>` or `user:<id>` when
  `ByUser`; fails open on Redis errors; returns `429` with
  `X-Ratelimit-*` and `Retry-After` headers. No-op when disabled or when the
  Lua script fails to load.
- **Idempotency:** DB-enforced uniqueness, project-scoped.
- **Observability:** request IDs in every error response and log line;
  no secrets or payload bodies are logged.

Report security issues privately — do not open a public issue.

---

## Contributing

Contributions are welcome. Please:

1. Fork the repository and create a feature branch.
2. Run `task tidy` and `task test` before submitting.
3. Follow the layered architecture (handler → service → repository) and the
   existing naming conventions.
4. Write tests for new behavior; don't weaken existing ones.
5. Open a pull request with a clear description of the change and its
   motivation.

For large changes, open an issue first to discuss the approach.

---

## License

MIT — see [LICENSE](LICENSE).

---

Built with Go, Echo, Postgres, Redis, asynq, Clerk, and OpenTelemetry.
