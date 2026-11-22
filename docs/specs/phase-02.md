# Phase 02 — Event Ingestion, Subscriptions & Durable Persistence

## 1. Objective

Implement the event-ingestion foundation for HookRelay.

This phase introduces:

- Event ingestion API.
- Endpoint event subscriptions.
- Project-scoped event persistence.
- Idempotency protection.
- Durable delivery-record creation.
- Event retrieval APIs.

The goal is to accept an event, persist it reliably, determine which enabled endpoints subscribe to it, and create one pending delivery record for each matching endpoint.

**This phase does not implement actual webhook delivery.**

PostgreSQL remains the source of truth. No Redis jobs or asynchronous execution should be introduced in this phase.

---

## 2. Mandatory engineering instructions

Before writing code, read:

1. `AGENTS.md`
2. `product.md`
3. `phase-01.md`
4. `go.mod`
5. Existing database models and migrations.
6. Existing repository implementations.
7. Existing service implementations.
8. Existing HTTP handlers and router registration.
9. Existing authentication and authorization middleware.
10. Existing configuration, error handling and validation patterns.
11. Existing tests and test utilities.

Inspect the actual Phase 01 implementation rather than assuming the previously proposed schema or file structure was implemented exactly as described.

Identify:

- How projects are represented.
- How endpoints are associated with projects.
- How authenticated users and project ownership are resolved.
- Whether machine-to-machine API-key authentication already exists.
- How database transactions are implemented.
- How migrations are named and executed.
- How UUIDs, JSONB, timestamps and database errors are handled.
- How pagination is implemented.

Use the closest existing implementation as the reference.

Do not redesign the repository or introduce a new architectural pattern.

If a required capability is missing, report the gap and propose the smallest repository-consistent solution before introducing a new abstraction or dependency.

---

## 3. Scope

### Included

- Event model.
- Event persistence migration.
- Endpoint subscription model.
- Subscription persistence migration.
- Delivery model and initial delivery persistence migration.
- Event ingestion service.
- Event ingestion handler.
- Subscription management.
- Idempotency handling.
- Transactional event and delivery creation.
- Event retrieval.
- Delivery-record retrieval where needed for event inspection.
- Authentication, authorization and validation.
- Unit and integration tests.
- API documentation.

### Explicitly excluded

Do not implement any of the following:

- Transactional outbox.
- Outbox dispatcher.
- Asynq task creation or enqueueing.
- Delivery workers.
- Outbound HTTP requests.
- HMAC request signing.
- Delivery attempt execution.
- Retry scheduling or exponential backoff.
- Dead-letter handling.
- Manual delivery replay.
- Delivery dashboards.
- New notification infrastructure.

These belong to subsequent phases.

---

## 4. Event ingestion

### Endpoint

Implement:

`POST /v1/events`

The endpoint accepts an event associated with an authenticated project.

Example request:

```http
POST /v1/events
Content-Type: application/json
Authorization: Bearer <project-api-key>
Idempotency-Key: order_123_created
```

Example body:

```json
{
  "type": "order.created",
  "data": {
    "order_id": "order_123",
    "amount": 1499,
    "currency": "INR"
  }
}
```

The exact authentication header and middleware must follow the repository's existing conventions.

If project API-key authentication is not already available, inspect the existing authentication implementation and report the smallest suitable extension. Do not silently substitute user authentication for producer authentication or introduce an unrelated authentication system.

### Validation

Validate:

- Event type is present and non-empty.
- Event type follows a documented length limit.
- Event payload is valid JSON.
- Payload is a JSON object.
- Payload size is bounded.
- Idempotency key is valid and within a documented length limit.
- The authenticated principal has permission to ingest events for the resolved project.

Do not trust a project ID supplied in the request body to establish project ownership.

Use the authenticated project's identity.

The precise limits should follow existing repository conventions where possible. If no convention exists, document reasonable limits and centralize them using the repository's normal configuration or validation approach.

### Successful response

Return a response indicating that the event was accepted and persisted.

Example:

```json
{
  "id": "event_uuid",
  "type": "order.created",
  "created_at": "2026-11-20T10:00:00Z",
  "deliveries_created": 2
}
```

Use the repository's established response envelope if one exists rather than introducing a new response format.

Do not claim that the event has been delivered or queued. At this stage, it has only been persisted and associated with pending delivery records.

---

## 5. Event subscriptions

Projects need to control which endpoints receive particular event types.

Implement subscription management for existing endpoints.

### Suggested API

```text
PUT    /v1/endpoints/:id/subscriptions
GET    /v1/endpoints/:id/subscriptions
DELETE /v1/endpoints/:id/subscriptions/:subscription_id
```

The exact route structure may be adjusted to match existing router conventions.

### Subscription request

Example:

```json
{
  "event_types": [
    "order.created",
    "order.updated",
    "payment.completed"
  ]
}
```

### Requirements

- A subscription belongs to an endpoint.
- An endpoint belongs to a project.
- Only authorized project owners can manage subscriptions.
- Subscriptions must reference existing endpoints.
- Duplicate subscriptions must not be created.
- Repeated requests should have predictable, documented behavior.
- Disabled endpoints must not receive new delivery records.
- Subscription changes must affect subsequent event ingestion.
- Subscription deletion must not delete historical events or delivery records.

For this phase, implement exact event-type matching.

Do not introduce wildcard matching, regular-expression subscriptions, filtering expressions or a subscription-rule engine unless the existing repository already provides an appropriate mechanism and the product specification explicitly requires it.

### Suggested data model

`endpoint_subscriptions`

| Field | Purpose |
|---|---|
| id | Subscription identifier |
| endpoint_id | Associated endpoint |
| event_type | Exact event type |
| created_at | Creation timestamp |

Add a unique constraint for:

`(endpoint_id, event_type)`

Add appropriate foreign keys and indexes according to the existing migration conventions.

Do not assume that the suggested table or field names must be used if the repository has an established naming convention.

---

## 6. Event persistence

Introduce durable event storage.

### Suggested data model

`events`

| Field | Purpose |
|---|---|
| id | Event identifier |
| project_id | Owning project |
| event_type | Event type |
| payload | Original JSON payload |
| idempotency_key | Producer-supplied idempotency key |
| created_at | Event creation timestamp |

Requirements:

- Events must belong to a project.
- Store the original payload without losing JSON data.
- Use PostgreSQL JSONB if consistent with the existing database implementation.
- Events must be immutable after ingestion in this phase.
- Enforce project-scoped idempotency using a database uniqueness constraint.
- Add indexes for project-scoped retrieval and chronological ordering.
- Apply the repository's existing foreign-key and deletion conventions.

### Idempotency

Use the `Idempotency-Key` request header.

The idempotency key must be unique within a project, not globally across all projects.

Enforce this at the database level:

`UNIQUE (project_id, idempotency_key)`

Expected behavior:

**First request**

- Persist the event.
- Create its corresponding delivery records.
- Return the newly created event.

**Repeated request with the same key and identical logical request**

- Do not create another event.
- Do not create additional delivery records.
- Return the original event identifier and an appropriate idempotent response.

**Repeated request with the same key but different request content**

- Reject the request with HTTP `409 Conflict`.
- Do not modify the original event.
- Do not create additional delivery records.

Define how request equivalence is determined. It must include at least the event type and payload, and should not depend on incidental JSON whitespace or object-key ordering.

A normalized or canonical representation can be used for comparison, provided it is implemented consistently and tested.

Handle concurrent requests correctly. Application-level lookup followed by insertion is insufficient without database-level uniqueness and appropriate transaction/error handling.

Do not introduce a separate idempotency service or storage system when the event table and its unique constraint are sufficient.

---

## 7. Delivery record creation

When an event is ingested, HookRelay must identify every enabled endpoint in the same project that subscribes to the event type.

Create one delivery record per matching endpoint.

### Suggested data model

`deliveries`

| Field | Purpose |
|---|---|
| id | Delivery identifier |
| event_id | Associated event |
| endpoint_id | Destination endpoint |
| status | Initial delivery state |
| created_at | Creation timestamp |
| updated_at | Last update timestamp |

Initial status:

`pending`

Requirements:

- Every delivery references an existing event.
- Every delivery references an existing endpoint.
- Only enabled endpoints with matching subscriptions are selected.
- Endpoint and event must belong to the same project.
- One event must not produce duplicate delivery records for the same endpoint.
- Historical delivery records must remain available if an endpoint subscription is later removed.
- Add a unique constraint for `(event_id, endpoint_id)`.
- Add indexes for querying deliveries by event and endpoint.
- Follow existing conventions for status representation and database constraints.

Do not create delivery-attempt records in this phase unless the existing schema requires them. Attempt history belongs to the delivery execution phase.

### No execution yet

Creating a delivery record does not mean a delivery has been scheduled.

Do not enqueue an Asynq task.

Do not send an HTTP request.

Do not implement retries.

The records remain `pending` until the subsequent phases introduce reliable dispatch and execution.

---

## 8. Transactional consistency

This is a critical requirement.

Event creation and delivery-record creation must happen inside the same PostgreSQL transaction.

Expected flow:

```text
POST /v1/events
       |
       v
Authenticate project
       |
       v
Validate event request
       |
       v
Check idempotency
       |
       v
BEGIN TRANSACTION
       |
       v
Insert event
       |
       v
Find matching enabled endpoints
       |
       v
Insert pending delivery records
       |
       v
COMMIT
       |
       v
Return accepted event
```

If event insertion or any required delivery-record insertion fails:

- Roll back the transaction.
- Do not leave an event without its corresponding delivery records.
- Do not leave partially created delivery records.
- Return the repository's standard error response.

For an idempotency conflict caused by a concurrent request, resolve the existing event and verify request equivalence. Do not return an unrelated database error.

Use the existing repository transaction pattern. Do not introduce a custom transaction manager.

**Important:** The transactional outbox is deliberately excluded from this phase. Do not add an outbox table or dispatcher here.

---

## 9. Event retrieval

Implement:

```text
GET /v1/events
GET /v1/events/:id
```

### Event listing

Requirements:

- Scope results to the authenticated project.
- Support pagination using existing repository conventions.
- Return events in deterministic chronological order.
- Support event-type filtering if it fits the existing query conventions.
- Avoid loading every event or payload into memory for large projects.

### Event detail

Return:

- Event ID.
- Event type.
- Payload.
- Creation timestamp.
- Associated delivery summaries.

Delivery summaries should include:

- Delivery ID.
- Endpoint ID.
- Current status.
- Creation timestamp.

Do not expose endpoint signing secrets or other sensitive endpoint configuration.

A project must never retrieve events or delivery records belonging to another project by guessing UUIDs.

If the repository already has delivery retrieval endpoints, reuse their conventions rather than introducing overlapping APIs.

---

## 10. Authorization and security

Apply the existing authentication and authorization architecture.

Required protections:

- Producers can ingest events only for their authenticated project.
- Users can manage subscriptions only for endpoints belonging to projects they own or are authorized to access.
- Users can retrieve only their project's events and associated delivery records.
- Do not trust project IDs or endpoint IDs supplied by clients without verifying ownership.
- Validate all event input.
- Enforce payload size limits.
- Avoid logging full event payloads by default.
- Do not expose secrets in event responses.
- Use parameterized database queries through existing repository patterns.
- Ensure database uniqueness constraints enforce idempotency and delivery deduplication.

Do not weaken Phase 01 endpoint URL validation or secret handling.

---

## 11. Architecture boundaries

Follow the repository's existing structure.

Responsibilities should remain consistent with existing code:

| Layer | Responsibility |
|---|---|
| Models | Event, subscription and delivery data |
| Repositories | Database reads, writes and transaction operations |
| Services | Ingestion orchestration, idempotency and subscription business rules |
| Handlers | HTTP request parsing, validation and response mapping |
| Middleware | Existing authentication and project context |
| Migrations | Schema changes |

These are responsibilities, not instructions to create a new package for every item.

Reuse existing packages and interfaces wherever appropriate.

Do not introduce:

- A new ORM.
- A second database connection system.
- A custom transaction framework.
- A new job queue.
- A new dependency injection mechanism.
- A separate event bus.
- CQRS or event sourcing.
- Generic repository abstractions.
- Unnecessary interfaces or wrapper layers.
- Package-level mutable globals.

If the existing repository already has a suitable abstraction, extend it instead of creating a competing one.

---

## 12. Testing requirements

Follow the repository's current testing conventions and test infrastructure.

### Event ingestion tests

- Valid event ingestion.
- Missing event type.
- Invalid JSON payload.
- Non-object payload.
- Oversized payload.
- Missing or invalid idempotency key.
- Unauthorized project.
- Event persistence failure.
- Delivery-record insertion failure.
- Transaction rollback.

### Subscription tests

- Create subscriptions.
- List subscriptions.
- Delete subscriptions.
- Duplicate subscription handling.
- Invalid endpoint.
- Cross-project endpoint access.
- Subscription to multiple event types.
- Disabled endpoint behavior.

### Idempotency tests

- First request creates an event.
- Same key and same logical request returns the original event.
- Same key with a different event type returns conflict.
- Same key with a different payload returns conflict.
- Concurrent requests with the same key do not create duplicate events.
- Repeated requests do not create duplicate delivery records.

### Delivery-record tests

- Matching enabled endpoint receives a pending delivery record.
- Non-matching endpoint receives no delivery record.
- Disabled endpoint receives no new delivery record.
- Endpoint from another project receives no delivery record.
- Multiple matching endpoints each receive one delivery record.
- Duplicate records are prevented by database constraints.
- Event and delivery records are committed atomically.

### Retrieval tests

- Project-scoped event listing.
- Event detail retrieval.
- Pagination.
- Event-type filtering.
- Delivery summaries.
- Cross-project access rejection.

Run all relevant checks using the repository's existing commands, including:

```bash
go test ./...
go vet ./...
go build ./...
git diff --check
```

If the repository uses additional integration tests, race tests, linting or CI checks, run the relevant ones too.

Do not report tests as passing unless they were actually executed.

---

## 13. Documentation

Update the existing API documentation or README according to repository conventions.

Document:

- Event ingestion endpoint.
- Authentication requirements.
- Request and response examples.
- Idempotency-Key behavior.
- Payload limits.
- Subscription management.
- Event retrieval.
- Delivery-record semantics.

Clearly explain that event acceptance means the event and matching pending delivery records were persisted. It does not mean webhook execution has started or succeeded.

Do not create a separate documentation system if the repository already has one.

---

## 14. Definition of done

Phase 02 is complete only when:

- [x] Event schema and migrations are implemented.
- [x] Subscription schema and migrations are implemented.
- [x] Delivery schema and migrations are implemented.
- [x] Event ingestion is authenticated and project-scoped.
- [x] Event payload validation is implemented.
- [x] Endpoint subscriptions can be managed.
- [x] Only matching enabled endpoints are selected.
- [x] Events are durably persisted.
- [x] Idempotency is enforced at the database level.
- [x] Repeated requests do not create duplicate events or deliveries.
- [x] Conflicting idempotency requests return HTTP 409.
- [x] Event and delivery creation are transactionally consistent.
- [x] Event listing and detail retrieval work.
- [x] Cross-project access is prevented.
- [x] Tests cover normal, failure and concurrency scenarios.
- [x] Documentation is updated.
- [x] Existing tests and build checks pass.
- [x] Phase 03 infrastructure has not been implemented prematurely.

---

## 15. Out-of-scope verification

Before completing the phase, inspect the diff and confirm that it does not contain:

- An outbox table.
- An outbox polling or dispatch loop.
- Asynq event-delivery task definitions.
- New delivery workers.
- Outbound HTTP execution.
- HMAC signing implementation.
- Retry scheduling.
- Dead-letter processing.
- Manual replay implementation.

Do not implement future phases simply because the current design anticipates them.

---

## 16. Required implementation report

When finished, provide a concise but technically complete report containing:

1. Repository patterns inspected and reused.
2. Files created and modified.
3. Migrations added.
4. Database constraints and indexes.
5. API routes implemented.
6. Authentication and authorization behavior.
7. Idempotency implementation and concurrency handling.
8. Transaction boundaries.
9. Tests executed and their actual results.
10. Known limitations or unresolved issues.
11. Confirmation that no Phase 03 functionality was introduced.

If an important architectural decision could not be made safely from the existing repository, explain it rather than silently inventing a solution.

---

## Final instruction

Implement **Phase 02 only**.

`AGENTS.md` is the engineering contract.

`product.md` defines the overall product.

`phase-01.md` defines the completed foundation and endpoint-management scope.

This document defines the current implementation boundary.

Extend the existing repository. Preserve its architecture and conventions. Do not redesign it.

**Persist events and their pending delivery records reliably. Do not dispatch or execute deliveries yet.**
