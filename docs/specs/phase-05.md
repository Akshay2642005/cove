# Phase 05 — Observability, Security Hardening and Signing Documentation

## 1. Objective

Complete product Milestone 5 and close the MVP.

This phase does not add new product features or endpoints. It makes the delivery pipeline observable end to end and verifies the security controls that already exist in the codebase, then documents them for operators and webhook consumers.

Specifically, this phase delivers:

- OpenTelemetry tracing across the delivery pipeline, not only at the HTTP edge.
- A real OpenTelemetry metrics SDK (meter provider) so the existing metrics instruments actually export.
- Delivery-specific metrics for attempts, outcomes, latency, retries, dead letters and outbox health.
- Consistent structured delivery and dispatcher logs with trace correlation.
- Security hardening verification and tests for SSRF, secret encryption, rate limiting and signing.
- Consumer-facing webhook signing protocol documentation and verification examples.
- MVP acceptance criteria verification.

**The existing repository architecture must remain unchanged.**

Refer to `AGENTS.md` for mandatory engineering rules.

## 2. Why this phase exists

Phases 01 through 04 implement endpoint management, event ingestion, tenancy, delivery execution, retries, dead letter and replay. The system can deliver webhooks but operators cannot yet see what it is doing: tracing stops at the HTTP middleware, metrics are no-ops because no meter provider is configured, and delivery logs are inconsistent. Security controls (SSRF validation, AES-256-GCM secret encryption, rate limiting, HMAC signing) are implemented but not uniformly tested or documented, and the signing protocol that consumers need in order to verify webhooks is not documented anywhere.

This phase closes those gaps using the existing `internal/otel`, `internal/middleware`, `internal/lib/webhook`, `internal/lib/security`, `internal/service` and documentation layers. It does not introduce a new observability stack, a new security framework or a new storage system.

## 3. Mandatory engineering instructions

Before writing code:

1. Read `AGENTS.md`.
2. Read `docs/product.md`.
3. Read `docs/specs/phase-01.md`.
4. Read `docs/specs/phase-02.md`.
5. Read `docs/specs/phase-02b.md`.
6. Read `docs/specs/phase-02t.md`.
7. Read `docs/specs/phase-03.md`.
8. Read `docs/specs/phase-04.md`.

Then inspect the actual implementations, not just the file names:

- `internal/otel/otel.go`
- `internal/middleware/metrics.go`
- `internal/middleware/tracing.go`
- `internal/middleware/rate_limit.go`
- `internal/lib/security/url.go`
- `internal/lib/security/crypto.go`
- `internal/lib/security/signing.go`
- `internal/lib/webhook/client.go`
- `internal/service/delivery_service.go`
- `internal/service/outbox_dispatcher.go`
- `internal/lib/job/delivery_tasks.go`
- `internal/lib/job/handlers.go`
- `internal/config/observability.go`
- `internal/server/server.go`
- `cmd/hookrelay/main.go`
- `internal/testing`

Mandatory rules:

- Extend the existing architecture. Do not introduce a new one.
- Reuse `database.WithTx` for transactions.
- Reuse `errs` for HTTP-facing errors.
- Reuse `propagation` for request-scoped identity.
- Reuse the existing OpenTelemetry SDK and configuration. Do not add Prometheus, Grafana or another metrics backend.
- Reuse the existing Asynq client/server. Do not add another queue or worker framework.
- Reuse `internal/testing` helpers. Do not mock the database.
- All schema changes go through tern migrations. This phase requires none.
- Do not add dependencies unless the existing stack cannot do the job.

## 4. Scope

### Included

- OpenTelemetry meter provider initialization in `internal/otel`.
- Delivery and outbox metrics instruments and recording.
- Tracing spans in the delivery pipeline and dispatcher.
- Structured, consistent delivery and dispatcher logs with trace correlation.
- SSRF hardening verification and tests.
- Secret encryption verification and documentation.
- Rate limiting verification and documentation.
- Webhook signing protocol documentation and verification examples.
- README and ARCHITECTURE updates.
- MVP acceptance criteria verification.

### Explicitly excluded

- New API endpoints or routes.
- New database tables or migrations.
- Dashboards, alert rules or alerting infrastructure.
- A separate worker binary.
- Multi-region delivery.
- Custom retry policies per endpoint.
- Exactly-once delivery guarantees. The system remains at-least-once.
- Replacing the existing rate limiter, SSRF validator or encryption implementation.
- Customer-facing analytics UI.
- SDKs for additional languages.

## 5. Current-state gaps

| Gap | Location |
|---|---|
| OTel tracing initialized but no spans in delivery pipeline | `internal/otel/otel.go`, `internal/service/delivery_service.go` |
| No meter provider; metrics instruments are no-ops | `internal/otel/otel.go`, `internal/middleware/metrics.go` |
| No delivery-specific metrics | `internal/service/delivery_service.go` |
| Delivery logs lack trace correlation and consistent field set | `internal/service/delivery_service.go` |
| Dispatcher logs lack counts, lag and correlation | `internal/service/outbox_dispatcher.go` |
| SSRF controls implemented but not documented or exhaustively tested | `internal/lib/security/url.go`, `internal/lib/webhook/client.go` |
| Secret encryption implemented but key management undocumented | `internal/lib/security/crypto.go`, `internal/service/endpoint_service.go` |
| Rate limiting implemented but not documented for HookRelay routes | `internal/middleware/rate_limit.go`, `internal/router/router.go` |
| Signing protocol not documented for consumers | `internal/lib/security/signing.go`, `README.md` |

## 6. Migration

None. This phase changes no database schema. All observability state is in memory or exported through OpenTelemetry, and all security controls are application-level.

If a future phase needs persisted metrics or audit data, it must add its own migration.

## 7. Data model

No changes. Existing tables, columns and indexes are sufficient.

## 8. Observability design

### 8.1 OpenTelemetry initialization

Extend `internal/otel.Init` so that, when tracing or metrics are enabled, it configures both the tracer provider and the meter provider and returns a single shutdown function that flushes both.

Requirements:

- Keep the existing signature `Init(ctx, cfg, serviceName) (func(context.Context) error, error)`.
- When `cfg.Tracing.Enabled` is true, configure the tracer provider exactly as before.
- When `cfg.Metrics.Enabled` is true, configure a meter provider with an OTLP metric exporter using `cfg.Metrics.Endpoint`, `cfg.Metrics.Insecure` and `cfg.Metrics.Interval` as the periodic collection interval.
- Set the global meter provider when metrics are enabled.
- When both are disabled, return a no-op shutdown and no error.
- Fail fast when metrics are enabled but the endpoint is empty, mirroring the tracing check.
- The shutdown function must shut down the tracer provider and meter provider without swallowing errors; combine errors if both fail.
- Do not change configuration validation semantics beyond what is required.

### 8.2 Tracing spans

Use `otel.Tracer(cfg.Observability.ServiceName)` or a constant tracer name such as `hookrelay`. Create spans with stable names and attributes. Spans must be ended even on error paths.

Required spans:

| Span name | Location | Attributes |
|---|---|---|
| `delivery.execute` | `DeliveryService.ExecuteDelivery` | `delivery.id`, `event.id`, `endpoint.id`, `project.id` |
| `delivery.claim` | claim step | `delivery.id` |
| `delivery.load_execution` | execution load step | `delivery.id` |
| `webhook.deliver` | `webhook.Client.Deliver` | `http.url` (host and path only, no query secrets), `http.method` |
| `outbox.dispatch` | `OutboxDispatcher.tick` | `outbox.claimed`, `outbox.dispatched`, `outbox.errors` |
| `job.delivery.handle` | Asynq handler `handleDeliveryTask` | `delivery.id` |

Rules:

- Extract the tracer from the global provider; do not store a tracer on structs unless already present.
- Record errors on spans using `span.RecordError` and set span status to error on failure.
- Do not put secrets, payloads or response bodies in span attributes.
- Worker spans do not need to continue an ingestion trace; a new root span per delivery is acceptable.

### 8.3 Delivery metrics

Define a small metrics helper in `internal/service` or `internal/otel` that holds the instruments. Instruments must be created lazily and only when metrics are enabled; a nil helper must be a no-op.

Required instruments:

| Name | Type | Attributes | Description |
|---|---|---|---|
| `hookrelay.delivery.attempts` | Counter (int64) | `outcome`, `status_class`, `is_replay` | Total delivery attempts finished |
| `hookrelay.delivery.duration` | Histogram (float64, seconds) | `outcome` | Duration of one delivery attempt |
| `hookrelay.delivery.retries_scheduled` | Counter (int64) | none | Retries scheduled after a retryable failure |
| `hookrelay.delivery.dead_letters` | Counter (int64) | none | Deliveries that reached terminal failure |
| `hookrelay.outbox.messages_claimed` | Counter (int64) | none | Outbox messages claimed per tick |
| `hookrelay.outbox.messages_dispatched` | Counter (int64) | none | Outbox messages dispatched per tick |
| `hookrelay.outbox.dispatch_errors` | Counter (int64) | none | Outbox dispatch errors per tick |
| `hookrelay.outbox.pending` | Gauge (int64) | none | Pending outbox messages observed at tick time |

Rules:

- `outcome` values: `delivered`, `retry_scheduled`, `failed`.
- `status_class` values: `2xx`, `4xx`, `5xx`, `none` (when no HTTP status was received).
- `is_replay` values: `true`, `false`.
- Record metrics only after the persisted outcome is committed, so metrics reflect durable state.
- Do not record metrics for duplicate or non-claimable tasks.
- Keep the helper optional so tests without a meter provider still pass.

### 8.4 Structured delivery logs

Standardize the field set emitted by `DeliveryService` and `OutboxDispatcher`. Every delivery attempt log must include:

- `delivery_id`
- `event_id`
- `endpoint_id`
- `project_id` when available
- `attempt`
- `status_code` (0 when none)
- `duration_ms`
- `outcome`
- `is_replay`
- `error` when present

Rules:

- Use `logger.Warn()` for failed outcomes and `logger.Info()` otherwise, as today.
- Never log secrets, signing keys, request payloads or full response bodies. Response body is already truncated and sanitized for persistence; logs must not include it.
- Include the trace ID when a span is active, using the OTel trace ID from context if available.
- Dispatcher logs must include `claimed`, `dispatched`, `errors` and `recovered` counts per tick and the oldest pending `available_at` when non-zero.
- Job handler logs must include `delivery_id` and task outcome.

## 9. Security design

### 9.1 SSRF protection

The existing implementation in `internal/lib/security/url.go` and `internal/lib/webhook/client.go` is the source of truth. This phase verifies and documents it rather than replacing it.

Controls that must hold and be tested:

- Only `http` and `https` schemes are accepted.
- Hostnames containing credentials are rejected.
- `localhost` and `*.localhost` are rejected.
- DNS resolution is performed at validation time and every resolved IP is checked.
- `IsProhibitedIP` rejects loopback, private, link-local unicast and multicast, multicast, unspecified and cloud metadata addresses, including IPv4 and IPv6.
- Destination validation runs again at connection time through the dialer control function, preventing DNS rebinding.
- Redirects are disabled (`CheckRedirect` returns `http.ErrUseLastResponse`).
- Connection, TLS handshake and total request timeouts are bounded by `DeliveryConfig`.
- Response bodies are limited to `MaxResponseBytes`.
- No internal service credentials are forwarded.

Required tests:

- Table-driven tests for every prohibited category, including IPv4-mapped IPv6 and the cloud metadata address.
- A DNS rebinding simulation test that makes validation resolve to a public IP and connection resolve to a prohibited IP.
- A redirect test that confirms a 302 is not followed.

### 9.2 Secret encryption

The existing AES-256-GCM implementation in `internal/lib/security/crypto.go` remains the source of truth.

Controls that must hold and be documented:

- Endpoint signing secrets are encrypted at rest with AES-256-GCM.
- The encryption key is derived from `Auth.EncryptionKey` and never stored alongside the ciphertext.
- Plaintext secrets are never returned by endpoint read APIs.
- Secret rotation generates a new secret, encrypts it and replaces the stored value; the previous secret becomes invalid immediately.
- Logs and errors never include plaintext secrets or key material.

Documentation must state that operators must provide a strong, high-entropy `Auth.EncryptionKey` and rotate it only through a documented re-encryption procedure, because changing the key invalidates stored secrets.

### 9.3 Rate limiting

The existing rate limiter applies globally. This phase documents its behaviour for HookRelay rather than changing it.

Document:

- The limiter is applied to all routes, including `/api/v1`.
- Configuration keys: `Server.RateLimit.Enabled`, `Window`, `Max`, `KeyPrefix`, `ByUser`.
- Default behaviour when disabled.
- How clients are identified (IP, optionally user).
- Response status 429 and the `Rate-Limit-Reset` header.

### 9.4 Signing protocol documentation

Document the consumer-facing signing protocol in `README.md` and, if useful, a short `docs/signing.md`. The documentation must include:

- Outgoing request headers: `X-HookRelay-Event`, `X-HookRelay-Delivery`, `X-HookRelay-Timestamp`, `X-HookRelay-Signature`, `Content-Type`.
- Signature version prefix `v1=`.
- Signing input: `<timestamp>.<raw request body>` (timestamp as Unix seconds).
- Algorithm: HMAC-SHA256 with the endpoint signing secret.
- Verification steps and a recommended timestamp tolerance of 5 minutes.
- A complete verification example in at least one language (Go preferred, matching the repository).
- Secret rotation behaviour.
- The recommendation that consumers deduplicate using `X-HookRelay-Delivery`.

## 10. API surface

No new routes. No changes to existing request or response contracts.

## 11. Handler and router

No new handlers or routes. Existing handlers and router remain unchanged except for internal instrumentation calls that do not affect request handling.

## 12. Testing requirements

### Unit tests

- `internal/otel`: meter provider initialized when metrics enabled; no-op when disabled; missing endpoint fails fast.
- Metrics helper: no panic when meter provider is nil; instruments record when enabled.
- SSRF: prohibited IP categories, DNS rebinding simulation, redirect handling.
- Signing: signature format and constant-time verification.

### Integration tests

- Delivery with metrics enabled records an attempt and an outcome.
- Tracing enabled does not change delivery behaviour.
- SSRF-protected delivery to a prohibited destination fails permanently and records an attempt.

### Regression

- All existing tests continue to pass.
- `gofmt -l .` produces no output.
- `go vet ./...` passes.
- `go build ./...` passes.
- `go test ./... -count=1` passes.
- `git diff --check` passes.

## 13. Documentation

Update `README.md` with:

- Observability section: tracing, metrics, logs, how to enable, OTLP endpoint configuration.
- Security section: SSRF controls, secret encryption, rate limiting.
- Signing protocol section with verification example.

Update `ARCHITECTURE.md` with:

- Observability flow: HTTP tracing, delivery spans, metrics, structured logs.
- Security controls summary.

No new environment variables are expected beyond existing `HOOKRELAY_OBSERVABILITY__*` keys. If metric interval or endpoint keys are already present, document them; do not invent new ones.

## 14. Definition of done

- [ ] OpenTelemetry meter provider is configured when metrics are enabled.
- [ ] Delivery attempts, outcomes, latency, retries, dead letters and outbox health are exported as metrics.
- [ ] Tracing spans cover the delivery pipeline.
- [ ] Structured delivery and dispatcher logs are consistent and secret-free.
- [ ] SSRF, secret encryption and rate limiting are documented and tested.
- [ ] Signing protocol is documented with a verification example.
- [ ] MVP acceptance criteria from `product.md` section 15 are satisfied.
- [ ] Existing tests still pass.
- [ ] New tests cover the behaviours listed above.
- [ ] Documentation is updated.
- [ ] No public API behaviour regresses.

## 15. Out-of-scope verification

Confirm explicitly that this phase does not implement:

- new API endpoints
- database migrations
- dashboards or alert rules
- a separate worker binary
- multi-region delivery
- custom retry policies per endpoint
- exactly-once delivery
- SDKs
- customer-facing analytics UI

## 16. Required implementation report

Report:

1. What was implemented.
2. Which existing patterns were reused.
3. Which files were created.
4. Which files were modified.
5. Which tests were executed and their actual results.
6. Observability and security checks added.
7. Known limitations.
8. Any deviations from `product.md` or `AGENTS.md`.

## Final instruction

**Extend the existing observability, security and documentation surfaces. Do not redesign the repository.**

Observability is instrumentation of existing behaviour, not a new system. Security is verification and documentation of controls that already exist.
