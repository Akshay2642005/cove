# Go Backend Template

This is a starting point for building production Go APIs without reinventing
the same plumbing every time. It gives you a layered codebase with real
authentication, a database, caching, background jobs, and observability —
plus a fully working Posts feature you can read, run, and copy when you
build your own resources.

Everything is wired up and tested. Clone it, configure a few environment
variables, and you have an API you can deploy.

## What's Inside

The HTTP layer runs on **Echo**, which is fast and unobtrusive — it stays
out of your way once routes are registered. Data lives in **Postgres**,
accessed through `pgx` (the best Postgres driver in the Go ecosystem), with
schema changes managed by **tern** migrations. **Redis** does double duty:
it's the cache and the backbone of the background job queue (**asynq**).

Authentication is handled by **Clerk**, so you never store passwords or
manage sessions yourself — you validate a JWT and use the user ID inside
it for authorization. Outgoing mail goes through **Resend**.

For configuration, the app reads environment variables through **koanf**,
which maps them onto typed structs and validates them at startup. If you
misconfigure something, the app refuses to boot and tells you exactly which
variable is wrong — much better than a nil pointer three requests in.

Logging is structured JSON via **zerolog**, and distributed tracing works
through **OpenTelemetry** if you point it at a collector. Both are designed
to degrade gracefully: if tracing is off or Redis is down, requests still
succeed. Nothing in the observability or caching path can take down your
API.

Errors follow **RFC 7807 Problem Details**, so every failure — validation,
not-found, database constraint — comes back in the same predictable shape
with a request ID you can grep for in the logs.

Tests spin up real Postgres and Redis containers with **testcontainers**,
so you're testing against the actual infrastructure instead of mocks that
drift from reality.

## Getting Started

You'll need Go 1.26 or newer, Docker, and
[Task](https://taskfile.dev) (a simpler alternative to Make).

First, grab the dependencies and set up your environment:

```bash
go mod download
cp .env.example .env
```

Open `.env` and look through it. For local development most defaults just
work, but there's one thing you must change: `HOOKRELAY_AUTH.SECRET_KEY`
needs a real Clerk secret key. Without it, every authenticated endpoint
will reject you. Grab one from the
[Clerk dashboard](https://dashboard.clerk.com) — a test-mode key is fine
for local work.

Next, start Postgres and Redis, run the migrations, and boot the server:

```bash
task compose:up      # starts Postgres 16 + Redis 8 in Docker
task migrations:up   # creates the tables
task run             # starts the API on :8080
```

Hit `/healthz` — a 200 means you're up.

A few other commands you'll use daily:

```bash
task test                          # run the full test suite (needs Docker)
task migrations:new name=add_x     # scaffold a new migration
task tidy                          # format code, tidy modules, verify deps
task compose:down                  # stop infra, keep data
task compose:down-v                # stop infra and wipe data (fresh start)
```

## How the Code Is Organized

Everything the app does lives under `internal/`, which means Go won't let
outside modules import it — this is your private codebase. Here's the tour:

- `cmd/go-hookrelay/main.go` — the entry point. It loads config, builds
  the server, wires dependencies, starts HTTP, and handles shutdown. There
  is no business logic here, only wiring.
- `handler/` — thin HTTP adapters. A handler takes a request, calls a
  service, and returns a response. It knows about HTTP status codes and
  nothing else.
- `service/` — where your business rules live. "Can this user publish this
  post?" is answered here. Services never import Echo or touch HTTP.
- `repository/` — SQL and nothing but SQL. Each repository wraps queries
  for one resource and maps rows onto models.
- `model/` — domain structs plus the request/response shapes your API
  speaks. Validation rules live alongside the types they protect.
- `router/` — route registration. `router.go` builds the Echo instance and
  the middleware chain; `*_routes.go` files bind URLs to handlers.
- `middleware/` — everything that runs around your handlers: auth, rate
  limiting, request IDs, logging, tracing, caching headers.
- `cache/` — typed Redis helpers with stampede protection and metrics.
- `lib/` — shared libraries that don't belong to a layer: the circuit
  breaker, the email client, the job queue, context propagation, and security utilities.
- `errs/` — error types and constructors. Every error your API returns is
  built here.
- `config/`, `database/`, `server/`, `logger/`, `otel/`, `validation/` —
  infrastructure. You'll configure these more than you'll change them.
- `testing/` — helpers for tests: throwaway databases, transaction
  wrappers, assertions.
- `templates/emails/` — HTML email templates.

## How a Request Travels Through the System

Say a client sends `POST /api/v1/posts` with a Clerk JWT. Here's what
happens, in order:

1. **Echo routes the request** to the posts group, which requires
   authentication. The Clerk middleware validates the token and records
   the user ID.
2. **The middleware chain runs.** Rate limiting checks the Redis sliding
   window. A request ID is assigned. The `ContextEnhancer` bundles the
   request ID and user ID into a `PropagatedValues` struct and tucks it
   into the request's `context.Context`, alongside a logger already
   tagged with who is asking and what they're asking for.
3. **The handler takes over.** The `Handle` helper binds the JSON body
   onto a `CreatePostRequest`, validates it, and — only if everything
   checks out — calls your closure with `(ctx, req)`. If validation
   fails, the client gets a 400 with per-field details and your closure
   never runs.
4. **The service applies business logic.** It pulls the user ID out of
   the context (`propagation.UserIDFrom(ctx)`), builds the post, and
   hands it to the repository. It has no idea Echo exists.
5. **The repository runs SQL** and returns the row. The handler converts
   it to a response shape and `Handle` serializes it with status 201.

```
Client ──► Echo ──► middleware ──► ContextEnhancer ──► Handler ──► Service ──► Repository ──► Postgres
                              (user ID into ctx)       (ctx out)    (ctx in)      (ctx in)
```

The key idea: `echo.Context` never travels past the handler. Everything
below it speaks plain `context.Context`, which is why services stay
testable and reusable from background jobs.

## How Dependencies Are Wired

There is no DI framework — just constructors, called once in `main.go`
from the top down:

```go
repos    := repository.NewRepositories(srv)      // repos.Post (from s.DB.Pool)
services := service.NewServices(srv, repos)      // services.Post (from repos.Post)
handlers := handler.NewHandlers(srv, services)   // handlers.Post (from services.Post)
r        := router.NewRouter(srv, handlers)
```

Each layer receives what it needs from the layer above it. Repositories
get the database pool. Services get repositories. Handlers get services.
Nobody reaches sideways or constructs their own dependencies — if you
catch yourself calling `NewPostService(pool)` inside a handler, something
has gone wrong.

When you add a new resource, you follow the same rhythm: add a field to
`Repositories`, `Services`, and `Handlers`, and wire each constructor to
the previous layer. The compiler will guide you — miss a step and
something won't build.

## Where the User ID Comes From

This deserves its own section because it surprises people. Handlers never
extract the user ID. Services never import Clerk or Echo. Instead:

1. The Clerk middleware validates the JWT and stores the user ID on the
   Echo context (`c.Set("user_id", ...)`).
2. The `ContextEnhancer` — which runs on every request — copies that ID
   into `PropagatedValues` inside the standard `context.Context`.
3. Services read it with `propagation.UserIDFrom(ctx)`. This is the Clerk
   user ID that can be used for authorization and associating resources
   with users.

Because the user ID travels in `context.Context` rather than Echo state,
it survives the trip into background jobs too. When you enqueue work with
`job.Envelope(ctx, payload)`, the request ID, user ID, and trace IDs are
serialized into the task. When the worker picks it up,
`job.ExtractMetadata` puts them back. A job that creates a post records
the same author as the HTTP request that triggered it, with no extra code.

This is safe under load. Every request builds a fresh context and a fresh
`PropagatedValues` struct — `context.WithValue` never mutates, it wraps.
Ten thousand concurrent requests means ten thousand isolated chains with
nothing shared between them. The service, repository, and connection pool
are all stateless with respect to the request; they only ever read what
was handed to them.

## Writing Handlers

A handler is one function per operation. You describe what a valid request
looks like, what to do with it, and what status to return — `Handle` takes
care of binding, validation, logging, and serialization:

```go
func (h *PostHandler) Create(c echo.Context) error {
    return Handle(h.Handler, func(ctx context.Context, req *model.CreatePostRequest) (interface{}, error) {
        post, err := h.postService.Create(ctx, *req)
        if err != nil {
            return nil, err
        }
        return model.PostFromModel(post), nil
    }, 201, &model.CreatePostRequest{})(c)
}
```

Notice the closure receives `ctx`, not Echo's context. If you need
Echo-specific things — a path parameter, a raw JSON response, an empty
204 — you skip the wrapper and use Echo directly, the way `GetByID` and
`Delete` do. Both styles live side by side; pick whichever fits the
endpoint.

There are three wrappers for three kinds of responses: `Handle` returns a
JSON body, `HandleNoContent` returns an empty 204, and `HandleFile`
streams a download. Validation failures, panics in logging, and unexpected
errors are all handled before your code ever sees them — or after it
returns them, in the case of errors.

## What Runs Around Your Handlers

Middleware executes in a fixed order, defined in `router.go`. Each piece
does one job:

- **Rate limiting** checks a Redis-backed sliding window before anything
  expensive happens. If Redis is unreachable, requests pass through
  rather than failing — limiting must never become an outage.
- **Security headers, CORS, and request timeouts** set the baseline: XSS
  and clickjacking protection, allowed origins, and a deadline after
  which slow requests get a 504.
- **Request ID, tracing, and context enhancement** give every request an
  identity. The request ID shows up in logs, error responses, and traces,
  so you can follow one request across all three.
- **Metrics and request logging** record what happened: how long it took,
  what status went back, which route served it.
- **Compression and body logging** are opt-in. Gzip is on by default;
  request/response body logging exists for debugging and stays off in
  production (it truncates at 1 KB when enabled).

On top of the globals, the `/api/v1` group adds HTTP caching semantics
(ETags, `304 Not Modified`) and idempotency: if a client retries a POST
with the same `Idempotency-Key`, it gets the original response replayed
instead of a duplicate side effect. And any route group can require
authentication with a single line — that's how `/posts` is protected.

## When Things Go Wrong

Every error your API returns looks the same:

```json
{
  "type": "https://api.example.com/problems/validation",
  "title": "Validation failed",
  "status": 400,
  "detail": "title is required",
  "instance": "/api/v1/posts (req: 01J...)",
  "errors": [{ "field": "title", "error": "is required" }]
}
```

This is RFC 7807, and clients can rely on it: `status` matches the HTTP
code, `instance` always contains the request ID, and validation failures
list each bad field. The constructors live in `internal/errs` —
`ProblemNotFound`, `ProblemValidation`, `NewBadRequestError` — and
database errors are translated into plain language by `internal/sqlerr`,
so clients never see raw Postgres messages.

## Configuration

All settings come from the environment. Variable names start with
`HOOKRELAY_` and use dots to mirror the config structs, so
`HOOKRELAY_SERVER.PORT` fills `Config.Server.Port`. On startup the app
validates everything and refuses to boot with a clear message if
something is missing or malformed. `.env.example` documents every
variable; copy it to `.env` and adjust.

A few things worth knowing about specific areas:

**Server.** Ports, timeouts, CORS origins, and the graceful-shutdown
budgets live here. Rate limiting and idempotency each have their own
subsection and are off by default in local development — flip
`RATE_LIMIT.ENABLED` when you're ready to exercise them.

**Database.** Connection details plus pool sizing. `AUTO_MIGRATE` runs
migrations on boot, which is handy in containers but something you'll
want to think about deliberately in production. The app builds its own
connection string from these fields; `HOOKRELAY_DB_DSN` exists only for
the `tern` CLI used by `task migrations:up`.

**Auth.** Just the Clerk secret key. This is the one value that has no
usable default — the placeholder `"secret"` in the example file will boot
but reject every authenticated request. Use a test key locally and a live
key in production.

**Redis.** Address, topology mode (`single`, `cluster`, or `sentinel`),
pool sizes, timeouts, and retry behavior, plus TLS flags you'll need for
managed offerings like Upstash or ElastiCache. Anything you leave unset
falls back to sensible defaults, so local development needs almost
nothing here.

**Integrations.** Third-party keys — currently just Resend for email.

**Observability.** Log level and format, OTel tracing and metrics
endpoints (both disabled by default), and which checks the readiness
probe runs. The service name and environment are filled in automatically.

## Data, Caching, and Jobs

**Database access** goes through repositories that take either the pool
or a transaction — both satisfy the same `Querier` interface, so the same
repository code works inside and outside a transaction. When you need
atomicity across multiple writes, `database.WithTx` runs your function
inside a transaction and commits only if it returns nil. Migrations are
plain SQL files applied in order; `task migrations:new` scaffolds the
up/down pair for you.

**Redis** is wrapped in typed helpers (`Get`, `Set`, `GetOrSet`,
`Increment`, ...) that handle serialization, key namespacing, and
metrics. `GetOrSet` implements the cache-aside pattern with singleflight
deduplication, so a hundred simultaneous misses for the same key produce
one origin call instead of a hundred. Expirations get random jitter so
keys don't stampede at the same second. And if Redis goes away, a circuit
breaker trips and everything falls through to the origin — slower, but
working.

**Background jobs** run on asynq with critical, default, and low queues
plus cron scheduling. The welcome-email flow shows the whole lifecycle:
enqueue with context via `job.Envelope`, process on a worker with
`job.ExtractMetadata`, send through Resend. Add your own task types the
same way.

## Testing

Run `task test` and every package's tests execute against real
infrastructure — Postgres and Redis containers that the test helpers
create, migrate, and tear down automatically. Docker needs to be running;
there's no other setup.

The helpers in `internal/testing` do the heavy lifting. `SetupTestDB`
gives you a fresh database with migrations applied. Transaction wrappers
let each test case run inside a transaction that rolls back afterward, so
tests never leak data into each other. Middleware and handler tests use
`httptest` with a real Echo instance rather than mocks.

When you write tests, follow the existing shape: a `*_test.go` file next
to the code, table-driven cases with `testify/require`, a real database
for anything touching storage, and no dependence on `.env` or shared
state. If your test needs the database, take it from `SetupTestDB`; if it
doesn't, don't start one.

## Tenancy, projects and API keys

HookRelay is multi tenant. A Clerk user owns projects, and each project owns
its endpoints, events and API keys. There is no default project: create one
explicitly with `POST /api/v1/projects`.

Three credentials are used, strictly separated:

- Clerk JWT (`Authorization: Bearer <clerk-jwt>`): management and read routes.
- Project API key (`Authorization: Bearer hrk_...`): only `POST /api/v1/events`.
- Project header (`X-HookRelay-Project: <project-uuid>`): required on every
  project scoped Clerk route. Missing or malformed gives 400; a project you
  do not own gives 404.

Project API keys are created with `POST /api/v1/api-keys` while authenticated
as a Clerk user with a project selected. The plaintext key is returned exactly
once. Only its SHA 256 hash and a short prefix are stored.

Users are provisioned lazily on the first authenticated request. Email is read
from a custom Clerk session claim named `email`, set in the Clerk dashboard to
`{{user.primary_email_address}}`. If the claim is absent the user is still
created with a null email.

### Resetting the local database

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c "DROP TABLE IF EXISTS deliveries, endpoint_subscriptions, events, endpoints, api_keys, projects, users, schema_version CASCADE;"
tern migrate -m ./internal/database/migrations --conn-string "$DATABASE_URL"
pgx git sync --force
```

Verify `schema_version` is 9 and all eight tables exist.

## The API

Protected routes expect `Authorization: Bearer <clerk-jwt>`. The
authenticated user is the project boundary: an endpoint, event or delivery
is only visible to the user that owns it.

| Method | Path | Auth | What it does |
|---|---|---|---|
| GET | `/healthz` | — | Liveness: is the process alive? |
| GET | `/readyz` | — | Readiness: can it serve? checks DB + Redis |
| GET | `/status` | — | Legacy health details |
| POST | `/api/v1/projects` | Clerk | Create a project |
| GET | `/api/v1/projects` | Clerk | List projects (newest first) |
| GET | `/api/v1/projects/:id` | Clerk | Fetch one project |
| POST | `/api/v1/api-keys` | Clerk + project | Create a project API key (plaintext returned once) |
| GET | `/api/v1/api-keys` | Clerk + project | List active API keys |
| DELETE | `/api/v1/api-keys/:id` | Clerk + project | Revoke an API key (empty 204) |
| GET | `/api/v1/endpoints` | Clerk + project | List endpoints (`page`, `limit`) |
| POST | `/api/v1/endpoints` | Clerk + project | Register an endpoint (returns its signing secret once) |
| GET | `/api/v1/endpoints/:id` | Clerk + project | Fetch one endpoint |
| PATCH | `/api/v1/endpoints/:id` | Clerk + project | Update URL or enabled flag |
| DELETE | `/api/v1/endpoints/:id` | Clerk + project | Delete an endpoint (empty 204) |
| POST | `/api/v1/endpoints/:id/rotate-secret` | Clerk + project | Rotate the signing secret |
| GET | `/api/v1/endpoints/:id/subscriptions` | Clerk + project | List an endpoint's event subscriptions |
| PUT | `/api/v1/endpoints/:id/subscriptions` | Clerk + project | Replace an endpoint's event subscriptions |
| DELETE | `/api/v1/endpoints/:id/subscriptions/:subscription_id` | Clerk + project | Remove one subscription (empty 204) |
| POST | `/api/v1/events` | Project API key | Publish an event (requires `Idempotency-Key`) |
| GET | `/api/v1/events` | Clerk + project | List events (`page`, `limit`, `type` filter) |
| GET | `/api/v1/events/:id` | Clerk + project | Fetch one event with delivery summaries |
| GET | `/api/v1/deliveries` | Clerk + project | List deliveries (`status`, `endpoint_id`, `event_id`, `limit`, `offset`) |
| GET | `/api/v1/deliveries/:id` | Clerk + project | Fetch one delivery |
| GET | `/api/v1/deliveries/:id/attempts` | Clerk + project | Fetch delivery attempt history |
| POST | `/api/v1/deliveries/:id/replay` | Clerk + project | Replay a failed delivery (returns 202) |

### Publishing an event

```sh
curl -X POST "$HOOKRELAY_BASE_URL/api/v1/events" \
  -H "Authorization: Bearer $CLERK_JWT" \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-123-created" \
  -d '{"type":"order.created","data":{"order_id":"order_123","amount":1499}}'
```

The response is `202 Accepted`:

```json
{
  "id": "9f0a...",
  "project_id": "1111...",
  "type": "order.created",
  "created_at": "2026-11-20T10:00:00Z",
  "deliveries_created": 2
}
```

Acceptance means the event, one `pending` delivery record per matching
enabled endpoint, and one outbox message per delivery were committed in one
database transaction. It does not mean a webhook has been sent immediately:
the outbox dispatcher hands each delivery to the worker queue, and the
delivery worker performs the signed HTTP request, records the attempt, and
either marks the delivery `delivered`, schedules a retry, or marks it
`failed`. See [Delivery pipeline](#delivery-pipeline) for the full flow.

### Idempotency

`Idempotency-Key` is required and must be 1 to 255 printable ASCII
characters. It is scoped to the project, so two projects can use
the same key independently.

- The same key with the same event type and logically equal payload
  returns the original event with its original delivery count. JSON
  whitespace and object key order are ignored.
- The same key with a different type or payload returns `409 Conflict`
  and leaves the original event untouched.
- Uniqueness is enforced by a database index, so concurrent requests with
  the same key create exactly one event.

### Limits

| Value | Limit |
|---|---|
| Event type | 255 characters, matching `^[A-Za-z0-9][A-Za-z0-9._:-]*$` |
| Idempotency key | 255 printable ASCII characters |
| Event payload | 256 KiB, must be a JSON object |
| Event request body | 300 KiB |
| Subscriptions per endpoint | 100 |

### Subscriptions

`PUT /api/v1/endpoints/:id/subscriptions` replaces the full subscription
set for the endpoint, which makes retries predictable:

```json
{
  "event_types": ["order.created", "order.updated"]
}
```

Event types are trimmed, validated, deduplicated and sorted. An empty
array removes every subscription. Removing a subscription never deletes
historical events or delivery records, and disabled endpoints keep their
subscriptions but receive no new delivery records.

### Delivery records

`GET /api/v1/events/:id` returns the event payload plus a summary of each
delivery:

```json
{
  "id": "9f0a...",
  "project_id": "1111...",
  "type": "order.created",
  "payload": {"order_id": "order_123"},
  "idempotency_key": "order-123-created",
  "created_at": "2026-11-20T10:00:00Z",
  "deliveries": [
    {
      "id": "4c1b...",
      "endpoint_id": "77de...",
      "status": "pending",
      "created_at": "2026-11-20T10:00:00Z"
    }
  ]
}
```

Only `pending` is produced in this phase. Delivery attempts, retries,
signing and replay arrive in later phases.

## Adding Your Own Resource

The fastest way to learn the template is to add something. Say you want
a `comments` resource. You'll touch six files, each in the layer it
belongs to, then wire three constructors:

Start with the **model** — the struct, what create/update requests look
like, and what responses go back. Put validation next to the types: struct
tags for the simple rules (`required`, `min`), a `Validate()` method for
anything cross-field.

Then the **migration**. Run `task migrations:new name=comments`, write
the `CREATE TABLE` in the up section and the `DROP TABLE` in the down
section, and apply it with `task migrations:up`. Look at `002_posts.sql`
if you want an example of the file format.

The **repository** is pure SQL — a `Create`, a `GetByID`, a `List`, an
`Update`, a `Delete`, each taking `context.Context` first. Register it by
adding a `Comment` field to the `Repositories` struct and constructing it
in `NewRepositories` from the pool.

The **service** holds anything the database shouldn't decide: defaults,
state transitions, permission checks. It takes your repository in its
constructor. Same dance — field on `Services`, line in `NewServices`.

The **handler** is the thinnest piece: one function per endpoint calling
`Handle` with a closure that calls the service. Field on `Handlers`, line
in `NewHandlers`, and you're nearly there.

Finally, **routes**: a small `comment_routes.go` that creates the group,
attaches `RequireAuth`, and binds methods to handler functions. Register
it from `router.go`, and register the endpoint's metadata next to its
route so it appears in the generated docs — auth, validation, logging,
tracing, rate limiting, and error handling are all inherited, none
reimplemented.

## Going to Production

When you're ready to deploy, work through these:

- Swap in the real Clerk and Resend keys — the example values boot but
  don't do anything useful.
- Set `HOOKRELAY_PRIMARY__ENV` to your environment name. Anything other
  than `local` makes the app migrate on boot, which is what you want if
  nothing else runs migrations.
- Decide who runs migrations: the app (`AUTO_MIGRATE=true`, simplest in
  containers) or your pipeline (`task migrations:up` in CI, more
  control). Pick one, not both.
- Point Redis config at your real topology — mode, address, credentials,
  and TLS for managed providers.
- Turn on rate limiting and idempotency. They default off because they're
  noise locally; in production they're protection.
- Configure the OTel endpoints and sample rate, and point your log
  shipper at stdout. Alert on `/readyz`, not just the process.
- Terminate TLS in front of the app (or set `SECURITY_HSTS` if the app
  terminates it). Keep secrets in your platform's secret store, never in
  the image.
- Make sure Postgres is backed up and Redis persists (AOF or RDB). The
  compose file is for development — production infrastructure is yours
  to provision.

On shutdown the app drains in-flight HTTP requests first, then closes the
database pool, Redis, and the job server in that order. `DRAIN_TIMEOUT`
bounds the drain, `SHUTDOWN_TIMEOUT` bounds everything. Send SIGTERM and
it does the right thing.

## License

MIT — see [LICENSE](LICENSE).
