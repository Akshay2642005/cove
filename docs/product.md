# HookRelay — Product Specification

> Reliable, developer-first webhook delivery infrastructure.

**Status:** Product definition / MVP  
**Category:** Developer Infrastructure / Backend Platform  
**Primary stack:** Go, PostgreSQL, Redis, Asynq, OpenTelemetry

---

## 1. Product Overview

### What is HookRelay?

HookRelay is a reliable webhook delivery platform that enables applications to publish events and deliver them to external HTTP endpoints asynchronously.

It handles the operational complexity of webhook delivery:

- Event ingestion and persistence.
- Asynchronous delivery.
- HMAC-based request signing.
- Automatic retries with exponential backoff.
- Delivery tracking and attempt history.
- Dead-letter handling.
- Manual event replay.
- Operational observability.

HookRelay should make webhook delivery predictable, observable and recoverable.

### Problem Statement

Webhook delivery is deceptively difficult to implement reliably.

Applications that send webhooks directly from their request handlers face several problems:

- Slow customer endpoints increase request latency.
- Temporary endpoint failures result in lost events.
- Network timeouts create ambiguous delivery outcomes.
- Retrying requests can produce duplicate events.
- Developers lack visibility into failed deliveries.
- Replaying failed events often requires manual intervention.

HookRelay abstracts these concerns into a dedicated delivery infrastructure service.

### Product Vision

Provide developers with a straightforward API for publishing events while HookRelay handles reliable delivery, retries, security and observability.

---

## 2. Target Users

### Primary users

1. **Backend developers** — Applications that need to notify external systems about events.
2. **SaaS developers** — Products exposing webhook integrations to customers.
3. **Platform engineers** — Teams responsible for reliable event delivery infrastructure.
4. **Integration developers** — Developers connecting independent services.

### Example use cases

- Payment platforms notifying merchants about successful transactions.
- E-commerce platforms notifying fulfillment services about new orders.
- SaaS applications notifying integrations about account changes.
- CI/CD systems notifying external services about deployment events.
- Internal services communicating through event-driven HTTP integrations.

---

## 3. Product Principles

HookRelay should follow these principles:

1. **Durability first:** Never acknowledge an event before it is durably persisted.
2. **Asynchronous by default:** Customer endpoint latency must not block event ingestion.
3. **At-least-once delivery:** Make retries reliable while explicitly accounting for duplicates.
4. **Observable operations:** Every delivery must have a traceable lifecycle.
5. **Secure by default:** Treat destination URLs and payloads as untrusted input.
6. **Recoverability:** Temporary infrastructure failures must not silently lose accepted events.
7. **Developer experience:** Provide predictable APIs, clear errors and useful delivery diagnostics.

---

## 4. Core Product Features

### 4.1 Endpoint Management

Users can register and manage webhook destinations.

Capabilities:

- Register an endpoint.
- Update its destination URL.
- Enable or disable an endpoint.
- Generate and rotate signing secrets.
- View endpoint delivery history.
- Delete endpoints.

Each endpoint belongs to an authenticated user or project.

### 4.2 Event Ingestion

Applications publish events using an authenticated HTTP API.

Example:

`POST /v1/events`

Request:

```json
{
  "type": "order.created",
  "data": {
    "order_id": "order_123",
    "amount": 1500,
    "currency": "INR"
  }
}
```

Headers:

```http
Authorization: Bearer <api-key>
Idempotency-Key: order-123-created
Content-Type: application/json
```

Response:

```http
HTTP/1.1 202 Accepted
```

```json
{
  "id": "evt_123",
  "status": "accepted"
}
```

Requirements:

- Validate event payloads.
- Authenticate API requests.
- Support idempotency keys.
- Persist accepted events.
- Create corresponding delivery records.
- Return an event identifier.
- Avoid performing customer HTTP delivery in the ingestion request.

An event should be delivered to all eligible endpoints subscribed to its event type.

### 4.3 Asynchronous Delivery

Deliver events to customer endpoints through background workers.

Each delivery should:

1. Load the persisted event and endpoint.
2. Construct the outgoing HTTP request.
3. Generate an HMAC signature.
4. Include delivery metadata in request headers.
5. Execute the HTTP request with a bounded timeout.
6. Capture the response status and relevant metadata.
7. Persist the delivery outcome.
8. Schedule a retry when appropriate.

### 4.4 Retry Management

Implement configurable retry policies.

Initial default policy:

- Maximum attempts: 8.
- Initial delay: 5 seconds.
- Exponential backoff.
- Maximum delay: 1 hour.
- Bounded random jitter.

Retry transient failures, including:

- Connection failures.
- Network timeouts.
- HTTP 408.
- HTTP 429.
- HTTP 5xx.

Treat other HTTP 4xx responses as permanent failures by default, with documented exceptions where appropriate.

Retries must be persisted and recoverable. Do not rely exclusively on in-memory timers.

### 4.5 Delivery History

Every delivery must expose:

- Delivery ID.
- Event ID.
- Endpoint ID.
- Current status.
- Attempt count.
- Last response status.
- Last error.
- Creation timestamp.
- Last attempt timestamp.
- Successful delivery timestamp.

Each HTTP attempt must have its own immutable history record.

### 4.6 Manual Replay

Users should be able to replay failed deliveries.

Requirements:

- Replay an individual delivery.
- Preserve the original event payload.
- Create an auditable replay operation.
- Prevent concurrent duplicate scheduling of the same replay.
- Preserve original delivery history.
- Clearly distinguish replay attempts from normal retry attempts.

### 4.7 Observability

Provide visibility into:

- Total events received.
- Successful deliveries.
- Failed deliveries.
- Pending deliveries.
- Retry counts.
- Delivery latency.
- HTTP response distributions.
- Worker processing failures.
- Queue backlog.

Use OpenTelemetry for traces and metrics.

---

## 5. System Architecture

### 5.1 High-Level Architecture

```text
                   PRODUCER APPLICATION
                            |
                            v
                    POST /v1/events
                            |
                            v
                     API APPLICATION
                            |
                    Authentication
                            |
                     Input Validation
                            |
                            v
                    PostgreSQL Transaction
                       /           \
                      /             \
                     v               v
                  Events         Deliveries
                                      |
                                      v
                                Outbox Record
                                      |
                                      v
                               Outbox Dispatcher
                                      |
                                      v
                                 Redis / Asynq
                                      |
                                      v
                               DELIVERY WORKER
                                      |
                               Load Event Data
                                      |
                               Generate Signature
                                      |
                               HTTP Delivery
                                      |
                           +----------+----------+
                           |                     |
                           v                     v
                       HTTP 2xx             HTTP Failure
                           |                     |
                           v                     v
                       Delivered             Retry Policy
                                                 |
                                          +------+------+
                                          |             |
                                          v             v
                                      Retry Later   Dead Letter
```

### 5.2 Architectural Components

| Component | Responsibility |
|---|---|
| API server | Accept events and manage endpoints |
| Authentication | Authenticate users and API keys |
| PostgreSQL | Durable application state |
| Redis | Background job transport |
| Asynq | Task scheduling and worker execution |
| Outbox dispatcher | Reliably transfer committed work to the queue |
| Delivery worker | Execute outgoing HTTP requests |
| OpenTelemetry | Tracing and metrics |
| Notification service | Notify users about operational events |

### 5.3 Process Architecture

Support two executable entry points:

**API process**
- HTTP server.
- Authentication.
- Endpoint management.
- Event ingestion.
- Delivery inspection.
- Replay requests.

**Worker process**
- Asynq server.
- Outbox dispatcher.
- Delivery handlers.
- Retry scheduling.
- Recovery of pending work.

Both processes should reuse the same domain, service and repository packages.

For the initial MVP, a combined process may also be supported for local development.

---

## 6. Reliability Architecture

### 6.1 Transactional Outbox Pattern

A database transaction and Redis enqueue operation cannot be committed atomically.

Therefore, event ingestion must use the transactional outbox pattern.

Within a single PostgreSQL transaction:

1. Insert the event.
2. Insert delivery records.
3. Insert outbox records.
4. Commit the transaction.

A separate dispatcher reads pending outbox records and enqueues corresponding Asynq tasks.

After successful enqueueing, mark the outbox record as dispatched.

The dispatcher must tolerate duplicate enqueue operations.

Workers must independently verify the persisted delivery state before performing work.

### 6.2 Delivery Semantics

HookRelay guarantees at-least-once delivery attempts, not exactly-once delivery.

A worker can successfully deliver an event and crash before persisting the success state.

The same delivery may consequently be attempted again.

To support consumer-side deduplication, provide stable identifiers:

- Event ID.
- Delivery ID.
- Attempt number.

Consumers should deduplicate using the delivery ID.

### 6.3 Worker Recovery

The system must recover from:

- Redis outages.
- Worker crashes.
- API process restarts.
- Interrupted HTTP requests.
- Database connectivity failures.
- Duplicate queue messages.

Persist all information required to reconstruct pending work.

The database remains the source of truth. Redis is the task transport, not the authoritative delivery state.

### 6.4 Concurrency Control

Prevent multiple workers from concurrently executing the same delivery.

Use database-backed state transitions and appropriate row locking or atomic conditional updates.

Define explicit transitions:

```text
pending
   |
   v
processing
   |
   +------> delivered
   |
   +------> retry_scheduled
   |
   +------> failed
```

A delivery should not be marked delivered unless its successful response has been durably recorded.

---

## 7. Data Model

Use UUID identifiers and PostgreSQL.

### 7.1 users

Represents authenticated platform users.

| Column | Type |
|---|---|
| id | UUID |
| external_auth_id | TEXT |
| email | TEXT |
| created_at | TIMESTAMPTZ |
| updated_at | TIMESTAMPTZ |

### 7.2 projects

Groups endpoints and API credentials.

| Column | Type |
|---|---|
| id | UUID |
| user_id | UUID |
| name | TEXT |
| created_at | TIMESTAMPTZ |
| updated_at | TIMESTAMPTZ |

### 7.3 api_keys

Stores API key metadata.

| Column | Type |
|---|---|
| id | UUID |
| project_id | UUID |
| key_hash | TEXT |
| key_prefix | TEXT |
| name | TEXT |
| revoked_at | TIMESTAMPTZ |
| created_at | TIMESTAMPTZ |

Never store plaintext API keys.

### 7.4 endpoints

| Column | Type |
|---|---|
| id | UUID |
| project_id | UUID |
| url | TEXT |
| secret_encrypted | BYTEA |
| enabled | BOOLEAN |
| created_at | TIMESTAMPTZ |
| updated_at | TIMESTAMPTZ |

### 7.5 endpoint_subscriptions

Maps endpoints to event types.

| Column | Type |
|---|---|
| id | UUID |
| endpoint_id | UUID |
| event_type | TEXT |
| created_at | TIMESTAMPTZ |

Support wildcard subscriptions where appropriate.

### 7.6 events

| Column | Type |
|---|---|
| id | UUID |
| project_id | UUID |
| event_type | TEXT |
| payload | JSONB |
| idempotency_key | TEXT |
| created_at | TIMESTAMPTZ |

Use a unique constraint on `(project_id, idempotency_key)` when an idempotency key is supplied.

### 7.7 deliveries

| Column | Type |
|---|---|
| id | UUID |
| event_id | UUID |
| endpoint_id | UUID |
| status | TEXT |
| attempts | INTEGER |
| next_attempt_at | TIMESTAMPTZ |
| last_response_code | INTEGER |
| last_error | TEXT |
| delivered_at | TIMESTAMPTZ |
| created_at | TIMESTAMPTZ |
| updated_at | TIMESTAMPTZ |

### 7.8 delivery_attempts

| Column | Type |
|---|---|
| id | UUID |
| delivery_id | UUID |
| attempt_number | INTEGER |
| response_status | INTEGER |
| response_body | TEXT |
| duration_ms | BIGINT |
| error | TEXT |
| attempted_at | TIMESTAMPTZ |

### 7.9 outbox_messages

| Column | Type |
|---|---|
| id | UUID |
| aggregate_id | UUID |
| message_type | TEXT |
| payload | JSONB |
| status | TEXT |
| attempts | INTEGER |
| available_at | TIMESTAMPTZ |
| dispatched_at | TIMESTAMPTZ |
| created_at | TIMESTAMPTZ |

Use indexes for pending outbox records and due deliveries.

---

## 8. API Specification

Base path: `/v1`

### Endpoint Management

| Method | Route | Description |
|---|---|---|
| POST | `/endpoints` | Create endpoint |
| GET | `/endpoints` | List endpoints |
| GET | `/endpoints/:id` | Get endpoint |
| PATCH | `/endpoints/:id` | Update endpoint |
| DELETE | `/endpoints/:id` | Delete endpoint |
| POST | `/endpoints/:id/rotate-secret` | Rotate signing secret |

### Event Management

| Method | Route | Description |
|---|---|---|
| POST | `/events` | Publish event |
| GET | `/events` | List events |
| GET | `/events/:id` | Get event |

### Delivery Management

| Method | Route | Description |
|---|---|---|
| GET | `/deliveries` | List deliveries |
| GET | `/deliveries/:id` | Get delivery |
| GET | `/deliveries/:id/attempts` | Get attempt history |
| POST | `/deliveries/:id/replay` | Replay delivery |

All endpoints must enforce project ownership and appropriate authentication.

Use pagination for collection endpoints.

---

## 9. Webhook Signing Protocol

Use HMAC-SHA256.

Outgoing requests should include:

```http
X-HookRelay-Event: evt_123
X-HookRelay-Delivery: dlv_456
X-HookRelay-Timestamp: 1795000000
X-HookRelay-Signature: v1=<signature>
Content-Type: application/json
```

Signing input:

```text
<timestamp>.<raw-request-body>
```

Signature:

```text
HMAC-SHA256(endpoint_secret, signing_input)
```

Requirements:

- Sign the exact bytes sent in the HTTP request.
- Include the timestamp to mitigate replay attacks.
- Use constant-time signature comparison in verification examples.
- Document a timestamp tolerance recommendation.
- Support secret rotation.
- Never expose signing secrets through ordinary endpoint responses.

---

## 10. Security Requirements

Webhook delivery introduces an SSRF risk because users control destination URLs.

Implement the following controls:

- Allow only HTTP and HTTPS.
- Reject localhost and loopback addresses.
- Reject private and link-local IP ranges.
- Block cloud metadata addresses.
- Resolve DNS and validate all resolved IP addresses.
- Prevent DNS rebinding through connection-time address validation.
- Disable redirects by default.
- Apply connection, TLS handshake and total request timeouts.
- Limit response body size.
- Limit request payload size.
- Never forward internal service credentials.
- Encrypt endpoint signing secrets at rest.
- Store only hashed API keys.
- Apply per-project rate limits.
- Avoid logging secrets or sensitive payloads.
- Enforce project ownership for every resource operation.

---

## 11. Technology Stack

| Layer | Technology |
|---|---|
| Language | Go |
| HTTP framework | Existing template framework |
| Database | PostgreSQL |
| Database access | Existing repository pattern |
| Queue | Redis |
| Job processing | Asynq |
| Authentication | Existing Clerk integration initially |
| Telemetry | OpenTelemetry |
| Logging | Zerolog |
| Containerization | Docker |
| Local infrastructure | Docker Compose |
| Testing | Go testing and integration tests |

Avoid adding Kafka, NATS or Kubernetes during the MVP. PostgreSQL, Redis and Asynq are sufficient.

---

## 12. Project Structure

Adapt the existing Go backend template instead of creating an unrelated application.

```text
cmd/
  hookrelay/
    api/
      main.go
    worker/
      main.go

internal/
  domain/
    webhook/
      event.go
      endpoint.go
      delivery.go
      status.go

  handler/
    endpoint.go
    event.go
    delivery.go

  service/
    endpoint.go
    event.go
    delivery.go
    outbox.go

  repository/
    endpoint.go
    event.go
    delivery.go
    outbox.go

  lib/
    job/
      delivery_tasks.go
      delivery_handlers.go
      outbox_dispatcher.go

  infrastructure/
    httpdelivery/
      client.go
      signing.go
      security.go

migrations/
  000001_create_projects.sql
  000002_create_api_keys.sql
  000003_create_endpoints.sql
  000004_create_events.sql
  000005_create_deliveries.sql
  000006_create_delivery_attempts.sql
  000007_create_outbox_messages.sql

tests/
  integration/
```

Follow the existing repository's conventions where they are already established. Do not introduce redundant abstraction layers merely to match this illustrative structure.

---

## 13. MVP Milestones

### Milestone 1 — Foundation

- [x] Adapt the existing Go backend template.
- [x] Establish HookRelay configuration.
- [x] Implement domain models.
- [x] Add database migrations.
- [x] Implement project and API-key authentication.
- [x] Implement endpoint CRUD.
- [x] Add integration tests.

**Deliverable:** Authenticated API with endpoint management.

### Milestone 2 — Event Ingestion

- [x] Implement event ingestion.
- [x] Implement idempotency.
- [x] Create delivery records.
- [x] Implement transactional outbox.
- [x] Implement outbox dispatcher.
- [x] Add queue integration tests.

**Deliverable:** Durable event acceptance and asynchronous dispatch.

### Milestone 3 — Delivery Engine

- [x] Implement HTTP delivery client.
- [x] Implement HMAC-SHA256 signing.
- [x] Implement response capture.
- [x] Persist delivery attempts.
- [x] Implement worker handlers.
- [x] Implement delivery state transitions.

**Deliverable:** End-to-end webhook delivery.

### Milestone 4 — Reliability

- [x] Implement exponential backoff.
- [x] Implement retry scheduling.
- [x] Implement dead-letter handling.
- [x] Implement manual replay.
- [x] Implement worker recovery.
- [x] Add concurrency control.
- [x] Test Redis and worker failures.

**Deliverable:** Recoverable, at-least-once delivery system.

### Milestone 5 — Observability and Security

- [ ] Add OpenTelemetry instrumentation.
- [ ] Add delivery metrics.
- [ ] Add structured delivery logs.
- [ ] Implement SSRF protections.
- [ ] Encrypt endpoint secrets.
- [ ] Add rate limiting.
- [ ] Document the signing protocol.

**Deliverable:** Secure and observable MVP.

---

## 14. Testing Strategy

### Unit tests

- HMAC signature generation.
- Retry delay calculation.
- Event validation.
- Idempotency handling.
- Delivery state transitions.
- Endpoint URL validation.

### Integration tests

- Event ingestion and persistence.
- Transactional outbox dispatch.
- Redis enqueue and worker execution.
- Successful delivery.
- Failed delivery and retry.
- Dead-letter transition.
- Manual replay.
- Duplicate queue message handling.

### Failure-injection tests

Simulate:

- Redis becoming unavailable after event persistence.
- Worker process termination during delivery.
- Customer endpoint timeout.
- Customer endpoint returning HTTP 500.
- Customer endpoint returning HTTP 429.
- Database failure during result persistence.
- Duplicate task execution.
- DNS resolution changes.

### Load testing

Use k6 to measure:

- Event ingestion throughput.
- API latency under concurrent requests.
- Queue processing throughput.
- Delivery latency.
- Worker concurrency behaviour.
- Recovery after a temporary outage.

Measure p50, p95 and p99 latency rather than reporting only average response times.

---

## 15. MVP Acceptance Criteria

The MVP is considered complete when:

1. An authenticated application can register webhook endpoints.
2. An application can publish events through the API.
3. Accepted events and delivery records are durably persisted.
4. The outbox dispatcher recovers pending work.
5. Workers asynchronously deliver events.
6. Outgoing requests contain verifiable HMAC signatures.
7. Transient failures are retried.
8. Every delivery attempt is recorded.
9. Failed deliveries can be manually replayed.
10. Duplicate tasks do not corrupt delivery state.
11. Redis and worker outages do not silently lose accepted events.
12. SSRF protections prevent access to prohibited network destinations.
13. Delivery activity is observable through logs and telemetry.

---

## 16. Explicitly Out of Scope for MVP

Avoid expanding the initial project into a complete event streaming platform.

The following are future possibilities:

- Multi-region delivery infrastructure.
- Kafka or NATS integration.
- Customer-facing analytics dashboards.
- Billing and subscription management.
- Advanced endpoint routing rules.
- Event transformation pipelines.
- Multi-tenant organization management.
- Custom retry policies per endpoint.
- SDKs for multiple programming languages.
- WebSocket-based real-time dashboard updates.

---

## 17. Future Product Direction

After the MVP, HookRelay can evolve into a broader event delivery platform.

Potential additions:

- **Event routing:** Route events based on event types and custom conditions.
- **Event transformations:** Transform payloads before delivery.
- **Replay windows:** Replay historical events within configurable time ranges.
- **Endpoint health:** Track destination availability and failure rates.
- **Developer SDKs:** Publish events from Go, TypeScript, Python and Rust.
- **Dashboard:** Inspect events, deliveries, attempts and operational metrics.
- **Multi-region delivery:** Improve delivery resilience and geographic performance.

---

## 18. Product Success Metrics

Track technical reliability and developer experience.

| Metric | Purpose |
|---|---|
| Event acceptance latency | API responsiveness |
| Delivery success rate | Delivery reliability |
| Delivery latency | End-to-end performance |
| Retry rate | Destination and network reliability |
| Dead-letter rate | Persistent delivery failures |
| Queue backlog | Worker capacity |
| Duplicate delivery rate | Delivery semantics and consumer experience |
| Outbox processing lag | Database-to-queue health |

Do not define arbitrary reliability guarantees before collecting operational data.

---

## Final Product Definition

**HookRelay is a reliable webhook delivery platform that provides durable event ingestion, asynchronous HTTP delivery, cryptographic request signing, automatic retries, delivery history and recovery mechanisms.**

Its core engineering differentiator is the combination of transactional persistence, asynchronous job processing, at-least-once delivery semantics and complete observability.

The initial goal is not to build a massive distributed platform. It is to build a small, production-minded system that handles failures correctly and makes webhook delivery easy for developers.
