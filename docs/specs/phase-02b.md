# Phase 02b — Projects, Users and Project API Keys

## 1. Objective

Correct the tenancy deviation introduced by Phase 02.

Phase 02 collapsed the product's project boundary into the authenticated Clerk user. Events and endpoints were keyed by `user_id TEXT`, and event ingestion used a human Clerk session. The product requires a real tenancy chain:

```text
user -> project -> endpoint / event / api key
```

This phase introduces:

- A `users` table with an internal UUID and a Clerk `external_auth_id`.
- A `projects` table owned by a user.
- A project scoped `api_keys` table for machine to machine ingestion.
- `project_id` on endpoints and events.
- Project management routes.
- API key management routes.
- Project resolution for Clerk authenticated routes.
- Project API key authentication for event ingestion.

**This phase does not implement delivery execution or any Phase 03 feature.**

---

## 2. Why this phase exists

The product specification defines three credentials and tenancy levels:

- A user signs in with Clerk.
- A user owns projects.
- A producer publishes events with a project API key.

Phase 02 shipped user scoped ingestion with a Clerk session. That is safe for a human caller but wrong for a producer service, and it prevents one user from isolating several products or environments. This phase restores the product model without redesigning the repository.

The API prefix stays `/api/v1`, matching the existing repository convention.

---

## 3. Mandatory engineering instructions

Before writing code, read:

1. `AGENTS.md`.
2. `docs/product.md`.
3. `docs/specs/phase-01.md`.
4. `docs/specs/phase-02.md`.
5. `go.mod`.
6. The Phase 02 implementation listed in section 18.
7. Existing migrations `001` to `004`.
8. Existing model, repository, service, handler, router and middleware patterns.
9. `internal/database/tx.go`, `internal/errs`, `internal/validation`, `internal/lib/propagation`.
10. `internal/middleware/auth.go` and `internal/middleware/context.go`.
11. Existing tests and `internal/testing`.

Use the closest existing implementation as the reference. Do not introduce a new architecture, a second auth system, a new repository pattern or a new dependency.

---

## 4. Scope

### Included

- `users`, `projects` and `api_keys` schema.
- `project_id` on `endpoints` and `events`.
- Lazy user provisioning from Clerk claims.
- Project management: create, list, get.
- Project API key management: create, list, revoke.
- Project resolution middleware using `X-HookRelay-Project`.
- API key authentication middleware for `POST /api/v1/events`.
- Project scoped repositories, services and handlers for the existing resources.
- Local schema reset and replay of all migrations.
- Unit and integration tests.
- API documentation.

### Explicitly excluded

Do not implement:

- Transactional outbox.
- Outbox dispatcher.
- Asynq tasks or workers.
- Outbound HTTP delivery.
- HMAC signing.
- Delivery attempts.
- Retry or backoff scheduling.
- Dead letter handling.
- Manual replay.
- Per project rate limiting.
- Project rename or delete.
- Endpoint movement between projects.
- API key expiry, rotation endpoints, scopes or permissions.
- A user facing profile or account API.
- Organization or team tenancy.

---

## 5. Tenancy model

```text
users
  id                  UUID primary key
  external_auth_id    TEXT unique, the Clerk `sub` claim
  email               TEXT nullable
  created_at
  updated_at

projects
  id                  UUID primary key
  user_id             UUID references users(id) ON DELETE CASCADE
  name                TEXT
  created_at
  updated_at

api_keys
  id                  UUID primary key
  project_id          UUID references projects(id) ON DELETE CASCADE
  key_hash            TEXT unique
  key_prefix          TEXT
  name                TEXT
  revoked_at          TIMESTAMPTZ nullable
  created_at

endpoints
  project_id          UUID references projects(id) ON DELETE CASCADE

events
  project_id          UUID references projects(id) ON DELETE CASCADE
```

A user may own at most 20 projects. A project may have at most 10 active API keys.

A user is created on the first authenticated Clerk request. Projects are created explicitly. There is no implicit default project.

---

## 6. Migrations

Keep migrations `001` to `004` unchanged. Add:

### `005_users.sql`

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_auth_id TEXT NOT NULL,
    email TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_users_external_auth_id ON users (external_auth_id);
```

Down: `DROP TABLE IF EXISTS users;`

### `006_projects.sql`

```sql
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_projects_user_id ON projects (user_id);
CREATE UNIQUE INDEX uq_projects_user_id_name ON projects (user_id, lower(name));
```

Down: `DROP TABLE IF EXISTS projects;`

### `007_api_keys.sql`

```sql
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    key_hash TEXT NOT NULL,
    key_prefix TEXT NOT NULL,
    name TEXT NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_api_keys_key_hash ON api_keys (key_hash);
CREATE UNIQUE INDEX uq_api_keys_project_active_name
    ON api_keys (project_id, lower(name))
    WHERE revoked_at IS NULL;
CREATE INDEX idx_api_keys_project_id ON api_keys (project_id);
```

Down: `DROP TABLE IF EXISTS api_keys;`

### `008_endpoints_project_id.sql`

No production data exists and the local database will be reset, so no backfill is required.

```sql
ALTER TABLE endpoints
    ADD COLUMN project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE;

DROP INDEX IF EXISTS idx_endpoints_user_id;
ALTER TABLE endpoints DROP COLUMN user_id;

CREATE INDEX idx_endpoints_project_id_created_at
    ON endpoints (project_id, created_at DESC);
```

Down recreates `user_id TEXT NOT NULL` with its index and drops `project_id`. The down migration is best effort because the old user identity cannot be reconstructed from a project id. Document that.

### `009_events_project_id.sql`

```sql
ALTER TABLE events
    ADD COLUMN project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE;

DROP INDEX IF EXISTS idx_events_user_id_idempotency_key;
DROP INDEX IF EXISTS idx_events_user_id_created_at;
DROP INDEX IF EXISTS idx_events_user_id_event_type_created_at;
ALTER TABLE events DROP COLUMN user_id;

CREATE UNIQUE INDEX idx_events_project_id_idempotency_key
    ON events (project_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE INDEX idx_events_project_id_created_at
    ON events (project_id, created_at DESC);

CREATE INDEX idx_events_project_id_event_type_created_at
    ON events (project_id, event_type, created_at DESC);
```

Down recreates the user scoped columns and indexes, also best effort.

`endpoint_subscriptions` and `deliveries` keep their current shape. Their parent rows now carry the project.

---

## 7. Users and Clerk claims

### 7.1 Lazy provisioning

On every successful Clerk authentication, the auth middleware ensures a `users` row exists:

```sql
INSERT INTO users (id, external_auth_id, email, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (external_auth_id) DO UPDATE
SET email = COALESCE(EXCLUDED.email, users.email)
RETURNING id, external_auth_id, email, created_at, updated_at;
```

Only update `updated_at` when the email actually changes, so a read request with no new claim does not write row churn. Keep it inside the `UserRepository.EnsureByExternalID` method, not in middleware SQL.

### 7.2 Email claim

`sub` is a Clerk default claim and cannot be repurposed to hold an email. Add a custom session claim instead:

```json
{
  "email": "{{user.primary_email_address}}"
}
```

Configure it once in the Clerk dashboard session token customization. In code, register a custom claims struct with the Clerk HTTP middleware:

```go
type customSessionClaims struct {
    Email *string `json:"email"`
}

clerkhttp.WithHeaderAuthorization(
    clerkhttp.CustomClaimsConstructor(func(context.Context) any {
        return &customSessionClaims{}
    }),
)
```

Read `sessionClaims.Custom.(*customSessionClaims)` and treat `Email` as nullable. A missing or empty claim stores `NULL`. Never fail authentication because email is absent.

Document the Clerk setup in the README.

---

## 8. Authentication and project resolution

### 8.1 Clerk routes

`RequireAuth` continues to verify the Clerk JWT. After verification it:

1. Ensures the user row exists.
2. Sets `propagation.UserID` to the internal `users.id` value, not the Clerk subject.
3. Keeps the Clerk subject available for logging only.

This changes the meaning of `propagation.UserID`. Audit every current reader. Phase 02 only used it in `EndpointService.currentUserID`, which this phase replaces with project scoping.

### 8.2 Project header

Add `RequireProject`, applied after `RequireAuth` on project scoped routes:

- Reads `X-HookRelay-Project`.
- Missing or empty returns `400` with a clear problem detail.
- Not a UUID returns `400`.
- Looks up the project by id and owner `users.id`.
- Not found or owned by another user returns `404 Not Found`.
- On success sets `propagation.ProjectID`.

Decision: cross project access returns `404`, not `403`, so a caller cannot probe for another project's existence. This intentionally differs from the Phase 02 cross user behaviour.

### 8.3 Project API keys

`RequireAPIKey` protects `POST /api/v1/events`:

1. Read `Authorization: Bearer <token>`.
2. Require the `hrk_` prefix.
3. Compute `sha256(token)` and encode as hex.
4. Look up the key by `key_hash` joining `projects`.
5. Reject when the key is missing, malformed, unknown or has `revoked_at` set, with `401`.
6. On success set `propagation.ProjectID` and `propagation.UserID` to the owning user.

The API key is the only credential accepted on ingestion. No project identifier is read from the body or query string.

Key format:

- 32 random bytes from `crypto/rand`.
- `base64.RawURLEncoding`.
- Prefix `hrk_`.
- Total length about 47 characters.
- Store only the SHA-256 hash and the first 12 characters as `key_prefix`.
- Return the plaintext exactly once, in the create response.
- Never log or return the plaintext or the hash again.

### 8.4 Middleware dependencies

The middleware needs services. Update construction explicitly:

- `middleware.NewAuthMiddleware(s *server.Server, users *service.UserService, projects *service.ProjectService)`.
- `router.NewRouter(s *server.Server, h *handler.Handlers, services *service.Services)`.
- Update `cmd/hookrelay/main.go` and any test helper that builds a router.

Keep the existing middleware package patterns. Do not access repositories from middleware.

---

## 9. Routes

### 9.1 Project routes

Clerk JWT only. No `X-HookRelay-Project` header.

| Method | Path | Result |
|---|---|---|
| POST | `/api/v1/projects` | Create a project, `201` |
| GET | `/api/v1/projects` | List the user's projects, newest first, `200` |
| GET | `/api/v1/projects/:id` | Get one owned project, `200` |

Create request:

```json
{ "name": "Production" }
```

Responses:

```json
{
  "id": "uuid",
  "name": "Production",
  "created_at": "2026-11-20T10:00:00Z",
  "updated_at": "2026-11-20T10:00:00Z"
}
```

`GET /projects` returns `{ "data": [ ... ] }`. No pagination because the cap is 20.

### 9.2 API key routes

Clerk JWT plus `X-HookRelay-Project`.

| Method | Path | Result |
|---|---|---|
| POST | `/api/v1/api-keys` | Create a key, `201`, plaintext returned once |
| GET | `/api/v1/api-keys` | List active keys, `200` |
| DELETE | `/api/v1/api-keys/:id` | Revoke a key, `204` |

Create request:

```json
{ "name": "Billing service" }
```

Create response:

```json
{
  "id": "uuid",
  "name": "Billing service",
  "key_prefix": "hrk_AbCdEfGh",
  "key": "hrk_...",
  "created_at": "2026-11-20T10:00:00Z"
}
```

List response:

```json
{
  "data": [
    {
      "id": "uuid",
      "name": "Billing service",
      "key_prefix": "hrk_AbCdEfGh",
      "created_at": "2026-11-20T10:00:00Z"
    }
  ]
}
```

Listing excludes revoked keys. Revoking an unknown or already revoked key returns `404`.

### 9.3 Existing routes

These keep their paths and gain project resolution:

| Method | Path | Credential |
|---|---|---|
| POST | `/api/v1/events` | Project API key only |
| GET | `/api/v1/events` | Clerk plus project header |
| GET | `/api/v1/events/:id` | Clerk plus project header |
| GET | `/api/v1/endpoints` | Clerk plus project header |
| POST | `/api/v1/endpoints` | Clerk plus project header |
| GET | `/api/v1/endpoints/:id` | Clerk plus project header |
| PATCH | `/api/v1/endpoints/:id` | Clerk plus project header |
| DELETE | `/api/v1/endpoints/:id` | Clerk plus project header |
| POST | `/api/v1/endpoints/:id/rotate-secret` | Clerk plus project header |
| GET | `/api/v1/endpoints/:id/subscriptions` | Clerk plus project header |
| PUT | `/api/v1/endpoints/:id/subscriptions` | Clerk plus project header |
| DELETE | `/api/v1/endpoints/:id/subscriptions/:subscription_id` | Clerk plus project header |

Endpoint and event responses include `project_id`. Signing secrets stay hidden as today.

---

## 10. Project management rules

- Name is trimmed.
- Length is 1 to 100 characters after trimming.
- Required and non blank.
- Unique per user, case insensitive.
- Duplicate name returns `409 Conflict`.
- Creating a 21st project returns `409 Conflict`.
- List returns every project the user owns, newest first.
- Get returns only an owned project, otherwise `404`.
- Rename and delete are out of scope.

Implement the cap with a transaction that takes a per user advisory lock before the count and insert, for example:

```sql
SELECT pg_advisory_xact_lock(hashtextextended($1, 0));
```

Use a stable lock key derived from the user UUID. Do not add a lock manager abstraction.

---

## 11. API key management rules

- Name is trimmed, required, 1 to 100 characters.
- Name is unique among active keys in the project, case insensitive. A duplicate returns `409`.
- Revoked keys release their name.
- An 11th active key returns `409 Conflict`.
- Apply a per project advisory lock around the active count and insert.
- Revocation sets `revoked_at = now()`. Rows are never deleted.
- `key_hash` is a SHA-256 hex digest of the full token.
- `key_prefix` is the first 12 characters of the full token.
- The plaintext token is returned only in the create response.

---

## 12. Event ingestion changes

The request body and validation rules stay as Phase 02 defines them:

- `type` required, maximum 255 characters, pattern `^[A-Za-z0-9][A-Za-z0-9._:-]*$`.
- `data` required, must be a JSON object, maximum 256 KiB.
- Request body maximum 300 KiB.
- `Idempotency-Key` required, 1 to 255 printable ASCII characters.

Tenancy changes:

- The owning project comes from the API key.
- A `user_id` supplied anywhere in the request is ignored.
- Idempotency is scoped by `(project_id, idempotency_key)`.
- The request hash stays SHA-256 over `event_type + 0x00 + canonical JSON`.
- The same idempotency key in two different projects creates two independent events.
- The response stays `202 Accepted` and adds `project_id`.

Delivery creation changes:

- Select enabled endpoints where `endpoints.project_id = event.project_id` and a matching `endpoint_subscriptions.event_type` exists.
- Insert one `pending` delivery per matching endpoint.
- Keep the existing `UNIQUE (event_id, endpoint_id)` protection.

All of this stays inside the existing single `database.WithTx` call in `EventRepository.CreateWithDeliveries`.

---

## 13. Repository and service changes

### Repositories

- `UserRepository`: `EnsureByExternalID(ctx, externalID string, email *string) (*model.User, error)`, `GetByID`.
- `ProjectRepository`: `CreateWithLimit(ctx, *model.Project, limit int) error`, `ListByUser`, `GetByID`, `GetByIDAndUser`.
- `APIKeyRepository`: `CreateWithLimit(ctx, *model.APIKey, limit int) error`, `ListActiveByProject`, `GetActiveByHash`, `Revoke(ctx, projectID, keyID) (bool, error)`.
- `EndpointRepository`: replace `ListByUser` with `ListByProject`; keep `GetByID`; `Create` writes `project_id`.
- `EventRepository`: `GetByProjectAndIdempotencyKey`, `ListByProject`; `CreateWithDeliveries` selects by project.
- `DeliveryRepository`, `SubscriptionRepository`: no shape change.
- `Repositories` struct gains `User`, `Project`, `APIKey`.

Keep raw parameterized SQL. Keep `fmt.Errorf` wrapping and the existing `Err...NotFound` sentinel style.

### Services

- `UserService`: ensures users from Clerk claims.
- `ProjectService`: create with cap, list, get owned.
- `APIKeyService`: create with cap, list, revoke, authenticate a token.
- `EndpointService`: `currentProjectID(ctx)`; all ownership checks compare `endpoint.ProjectID`. Cross project returns `404`.
- `EventService`: `authenticatedProjectID(ctx)`; ingestion and retrieval scoped by project.
- `SubscriptionService`: endpoint ownership via `EndpointService`.
- `Services` struct gains `User`, `Project`, `APIKey`.
- Replace `currentUserID` helpers with `authenticatedProjectID`, reading `propagation.ProjectIDFrom(ctx)`.

`APIKeyService.Authenticate(ctx, token string) (*model.AuthenticatedProject, error)` returns the project id and owner id, or an unauthorized error. Middleware uses it and does no hashing itself beyond calling the service.

### Handlers

- `ProjectHandler`: create, list, get.
- `APIKeyHandler`: create, list, revoke.
- Existing handlers keep their shape.

Handlers stay thin and use the existing `Handle` and `HandleNoContent` helpers.

### Propagation

Extend `internal/lib/propagation` with `ProjectID`, `WithPropagatedValues`, and `ProjectIDFrom(ctx)`. Keep the existing fields.

---

## 14. Errors

| Condition | Status |
|---|---|
| Missing or invalid JWT | 401 |
| Missing or invalid `X-HookRelay-Project` | 400 |
| Project not owned or unknown | 404 |
| Missing, malformed, unknown or revoked API key | 401 |
| Invalid project name or key name | 400 |
| Duplicate project name | 409 |
| 21st project | 409 |
| Duplicate active key name | 409 |
| 11th active key | 409 |
| Revoking an unknown or revoked key | 404 |
| Idempotency key reused with different content | 409 |

Return `*errs.HTTPError` so the existing global error handler preserves the status. Do not let unique violations fall through to `sqlerr`, which maps them to `400`.

---

## 15. Security

- Never store or log the plaintext API key.
- Never return `key_hash`.
- Do not log `Authorization` headers.
- Do not accept a project id from an ingestion request body.
- Resolve the project from the credential, then verify ownership.
- Keep the existing SSRF validation on endpoint URLs.
- Keep endpoint secrets encrypted and absent from responses.
- Use `crypto/rand` for key material.
- Use SHA-256 for key lookup. This is appropriate because keys have 256 bits of entropy.
- Keep the global rate limiter. Per project limits are deferred.

---

## 16. Local database reset

No production data exists. Reset the local schema rather than backfilling.

```sh
psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c \
  "DROP TABLE IF EXISTS deliveries, endpoint_subscriptions, events, endpoints, api_keys, projects, users, schema_version CASCADE;"

tern migrate -m ./internal/database/migrations --conn-string "$DATABASE_URL"

pgx git sync --force
```

Then verify `schema_version` is `9` and the tables are `users`, `projects`, `api_keys`, `endpoints`, `endpoint_subscriptions`, `events`, `deliveries`, `schema_version`.

Do not modify the already applied migration files `001` to `004`.

---

## 17. Testing

Follow the existing `testify` and testcontainers conventions. Integration tests use `internal/testing.SetupTest`.

### Unit tests

- Project name validation and trimming.
- API key name validation and trimming.
- Key generation: `hrk_` prefix, decoded length, hash stability, prefix length.
- Clerk custom claims extraction including a missing email.

### Integration tests

Users:

- First authenticated request creates one user.
- Repeated calls do not duplicate the user.
- Email updates when the claim changes.
- Missing email stays null.

Projects:

- Create, list and get.
- Newest first ordering.
- Duplicate name, including different case, returns 409.
- 20 project cap returns 409.
- Cross user get returns 404.
- Missing auth returns 401.

API keys:

- Create returns the plaintext once and stores only the hash and prefix.
- List hides the plaintext and the hash.
- Duplicate active name returns 409.
- Revoked name can be reused.
- 10 key cap returns 409.
- Revoke returns 204, then key is absent from the list.
- Revoked key cannot ingest and returns 401.
- Unknown and malformed keys return 401.

Tenancy:

- Project header resolution: missing 400, invalid 400, other user's project 404.
- Endpoints and events are scoped to the header project.
- The same idempotency key in two projects creates two events.
- Ingestion creates deliveries only for matching enabled endpoints in the key's project.
- Cross project endpoint and event access returns 404.
- Endpoint and event responses include `project_id`.

Regression:

- All Phase 02 tests still pass after adapting them to projects.
- No Phase 03 code appears in the diff.

Run:

```sh
gofmt -l .
go test ./... -count=1
go vet ./...
go build ./...
git diff --check
```

Report actual results. Do not claim a pass that was not executed.

---

## 18. Existing code to change

Created in Phase 02 and expected to change:

- `internal/model/event.go`, `internal/model/delivery.go`.
- `internal/repository/event_repository.go`, `subscription_repository.go`, `delivery_repository.go`, `repositories.go`.
- `internal/service/event_service.go`, `subscription_service.go`, `services.go`.
- `internal/handler/event_handler.go`, `subscription_handler.go`, `handlers.go`.
- `internal/router/event_routes.go`, `endpoint_routes.go`, `router.go`.
- `README.md`.
- `internal/service/phase02_test.go`.

Phase 01 code to change:

- `internal/model/endpoint.go`.
- `internal/repository/endpoint_repository.go`.
- `internal/service/endpoint_service.go`.
- `internal/handler/endpoint_handler.go`.
- `internal/middleware/auth.go`.
- `internal/lib/propagation/propagation.go`.
- `cmd/hookrelay/main.go`.

New code expected:

- `internal/model/user.go`, `project.go`, `api_key.go`.
- `internal/repository/user_repository.go`, `project_repository.go`, `api_key_repository.go`.
- `internal/service/user_service.go`, `project_service.go`, `api_key_service.go`.
- `internal/handler/project_handler.go`, `api_key_handler.go`.
- `internal/router/project_routes.go`, `api_key_routes.go`.
- `internal/middleware/project.go`, `api_key.go`.
- `internal/lib/security/apikey.go`.
- Migrations `005` to `009`.
- Tests for the above.

Do not create a package for every file. Follow the existing flat package layout.

---

## 19. Documentation

Update `README.md`:

- Tenancy model and the three credentials.
- `X-HookRelay-Project` header.
- Project and API key routes with examples.
- Ingestion example using a project API key.
- Clerk custom `email` claim setup.
- Local reset and migration instructions.
- A note that acceptance still means persisted events and `pending` deliveries only.

---

## 20. Definition of done

- [x] Migrations `005` to `009` exist and apply cleanly on an empty database.
- [x] `users`, `projects` and `api_keys` tables exist with the stated constraints.
- [x] `endpoints` and `events` use `project_id` and no longer use `user_id`.
- [x] Clerk auth lazily provisions users by `external_auth_id`.
- [x] Email is read from the custom `email` claim and stored as nullable.
- [x] Projects can be created, listed and fetched by their owner.
- [x] Project caps and name uniqueness return `409`.
- [x] API keys can be created, listed and revoked.
- [x] Plaintext keys are returned once and never stored.
- [x] API key ingestion works and is scoped to its project.
- [x] Clerk routes resolve the project from `X-HookRelay-Project`.
- [x] Cross project access returns `404`.
- [x] Phase 02 behaviour still works under projects.
- [x] Idempotency is scoped per project.
- [x] Local database is reset and migrated.
- [x] Tests pass, and the actual output is reported.
- [x] README is updated.
- [x] No Phase 03 feature is present.

---

## 21. Out of scope verification

Inspect the final diff and confirm it does not contain:

- An outbox table or dispatcher.
- Asynq event delivery tasks.
- New workers.
- Outbound HTTP delivery.
- HMAC signing.
- Retry scheduling.
- Dead letter processing.
- Manual replay.
- Per project rate limiting.
- Project rename or delete.
- API key scopes, expiry or a rotation endpoint.

---

## 22. Required report

Provide:

1. Patterns inspected and reused.
2. Files created and modified.
3. Migrations added and the final schema version.
4. Constraints and indexes.
5. Routes implemented.
6. Authentication and project resolution behaviour.
7. Key generation, storage and revocation behaviour.
8. Transaction boundaries and concurrency control.
9. Tests executed and actual results.
10. Local reset steps performed.
11. Known limitations.
12. Confirmation that no Phase 03 functionality was introduced.
