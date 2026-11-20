# Phase 01 — Foundation & Endpoint Management

**Project:** HookRelay  
**Phase:** 01  
**Status:** Planned  
**Prerequisites:** `AGENTS.md`, `product.md`

---

## 1. Objective

Establish the foundational HookRelay application functionality by extending the existing Go backend template.

The primary deliverable is authenticated webhook endpoint management.

Users should be able to:

- Create webhook endpoints.
- List their endpoints.
- Retrieve individual endpoints.
- Update endpoint configurations.
- Enable or disable endpoints.
- Delete endpoints.
- Generate and rotate endpoint signing secrets.

This phase establishes the database models, migrations, repositories, services, handlers and dependency injection required for subsequent phases.

**The existing repository architecture must remain unchanged.**

Refer to `AGENTS.md` for mandatory engineering rules.

---

## 2. Scope

### Included

- Repository inspection.
- Existing architecture analysis.
- Endpoint data model.
- Database migration.
- Endpoint repository.
- Endpoint service.
- Endpoint HTTP handlers.
- Router registration.
- Existing authentication integration.
- Project ownership enforcement, using the existing authorization conventions.
- Endpoint signing secret generation.
- Secret encryption at rest, using an existing suitable implementation if available.
- Input validation.
- Unit and integration tests.
- Necessary documentation updates.

### Explicitly excluded

Do not implement any of the following during this phase:

- Event ingestion.
- Event publishing.
- Event subscriptions.
- Event delivery.
- Asynq delivery tasks.
- Delivery workers.
- Transactional outbox.
- Retry scheduling.
- Dead-letter handling.
- Delivery replay.
- Delivery attempts.
- Webhook HTTP execution.
- External notification systems.
- Dashboard frontend.
- Billing.
- Multi-region infrastructure.

Do not implement future-phase functionality preemptively.

---

## 3. Mandatory Repository Inspection

Before writing code, inspect the actual repository.

Read:

- `go.mod`
- `README.md`
- Existing configuration packages.
- Existing database initialization.
- Existing models.
- Existing repositories.
- Existing services.
- Existing handlers.
- Existing router registration.
- Existing authentication and middleware.
- Existing dependency injection.
- Existing error handling.
- Existing migration files.
- Existing tests.

Identify the closest existing implementation for each new component.

### Required implementation mapping

| HookRelay component | Repository reference |
|---|---|
| Endpoint model | Existing model implementation |
| Endpoint repository | Existing repository implementation |
| Endpoint service | Existing service implementation |
| Endpoint handler | Existing HTTP handler implementation |
| Authentication | Existing authentication integration |
| Router registration | Existing router setup |
| Database migration | Existing migration conventions |
| Secret generation | Existing cryptographic utilities, if available |
| Dependency injection | Existing application initialization |
| Tests | Existing testing conventions |

Do not assume that any of these components need a new package.

Do not create files until the relevant existing structure has been inspected.

### Inspection report

Before implementation, provide a concise report containing:

1. Existing application structure.
2. Relevant reference files.
3. Existing dependency injection flow.
4. Existing authentication flow.
5. Existing database and migration approach.
6. Exact files expected to change.
7. Any architectural gaps or ambiguities.

If a required pattern cannot be determined, ask before introducing a new convention.

---

## 4. Data Model

Implement the endpoint model using the repository's established model conventions.

The conceptual endpoint structure is:

| Field | Type | Description |
|---|---|---|
| id | UUID | Unique endpoint identifier |
| project_id | UUID | Owning project |
| url | TEXT | Destination URL |
| secret_encrypted | BYTEA | Encrypted signing secret |
| enabled | BOOLEAN | Endpoint activation status |
| created_at | TIMESTAMPTZ | Creation timestamp |
| updated_at | TIMESTAMPTZ | Last modification timestamp |

Use the actual project and user ownership structures already present in the repository.

Do not create a second user or project model if one already exists.

### Requirements

- Use the existing UUID conventions.
- Use existing timestamp conventions.
- Enforce project ownership with foreign keys.
- Add appropriate indexes.
- Ensure endpoint deletion follows the repository's established deletion conventions.
- Never expose encrypted secrets in API responses.
- Do not store plaintext signing secrets.

If the repository already has a suitable secret encryption mechanism, reuse it.

If no suitable mechanism exists, report the gap before selecting and introducing an implementation.

---

## 5. Endpoint Management

Implement the following operations.

### 5.1 Create Endpoint

`POST /v1/endpoints`

Example request:

```json
{
  "url": "https://example.com/webhooks",
  "enabled": true
}
```

Requirements:

- Authenticate the request.
- Resolve the owning project using existing authentication and authorization mechanisms.
- Validate the destination URL.
- Generate a cryptographically secure endpoint signing secret.
- Encrypt the secret before persistence.
- Persist the endpoint through the repository.
- Return the endpoint identifier and creation metadata.
- Reveal the generated signing secret only at creation time, if that is the established product decision.
- Never log the secret.

Example response:

```json
{
  "id": "endpoint_uuid",
  "url": "https://example.com/webhooks",
  "enabled": true,
  "secret": "whsec_generated_secret",
  "created_at": "2026-11-19T10:00:00Z"
}
```

The response is illustrative. Follow existing response conventions.

### 5.2 List Endpoints

`GET /v1/endpoints`

Requirements:

- Return only endpoints belonging to the authenticated project.
- Follow existing pagination conventions.
- Never return signing secrets.
- Follow existing response envelope conventions.

### 5.3 Retrieve Endpoint

`GET /v1/endpoints/:id`

Requirements:

- Verify endpoint ownership.
- Return endpoint configuration and metadata.
- Never return signing secrets.

### 5.4 Update Endpoint

`PATCH /v1/endpoints/:id`

Initially support:

- Updating the destination URL.
- Enabling or disabling the endpoint.

Requirements:

- Verify endpoint ownership.
- Validate updated values.
- Do not allow changes to ownership identifiers.
- Preserve the existing signing secret unless explicitly rotated.
- Follow existing partial-update conventions.

### 5.5 Delete Endpoint

`DELETE /v1/endpoints/:id`

Requirements:

- Verify endpoint ownership.
- Follow existing deletion conventions.
- Prevent unauthorized deletion.
- Return the established success response.

### 5.6 Rotate Signing Secret

`POST /v1/endpoints/:id/rotate-secret`

Requirements:

- Verify endpoint ownership.
- Generate a cryptographically secure replacement secret.
- Encrypt it before persistence.
- Replace the previous secret.
- Reveal the new secret only in the rotation response.
- Never log either secret.
- Do not expose the secret through ordinary endpoint retrieval.

---

## 6. URL Validation and Security

Endpoint URLs are untrusted user input.

Implement foundational URL validation during this phase.

Requirements:

- Accept only HTTP and HTTPS schemes.
- Require a valid hostname.
- Reject URL credentials.
- Reject malformed URLs.
- Reject localhost and loopback destinations.
- Reject private and link-local IP destinations.
- Reject cloud metadata addresses.
- Validate DNS resolution and resolved IP addresses.
- Avoid accepting URLs that resolve to prohibited destinations.

The validation implementation must be reusable by future delivery infrastructure.

However, do not build the complete outbound HTTP client or delivery execution infrastructure in this phase.

**Important:** DNS validation during endpoint creation alone is insufficient to prevent DNS rebinding. The delivery phase must repeat validation at connection time and ensure the actual connected address is permitted.

Use existing infrastructure packages and conventions wherever possible.

---

## 7. Repository Layer

Implement persistence using the existing repository pattern.

Required operations:

- Create endpoint.
- Retrieve endpoint by ID.
- List endpoints by project.
- Update endpoint.
- Delete endpoint.
- Rotate endpoint secret.

Requirements:

- Follow existing constructors and interfaces.
- Reuse the existing database dependency.
- Use context consistently.
- Handle missing records according to existing conventions.
- Enforce project scoping in queries.
- Avoid direct SQL in services and handlers.
- Use transactions where required.

Do not create a new database connection or repository framework.

---

## 8. Service Layer

Implement endpoint business logic in the existing service architecture.

Required responsibilities:

- Endpoint creation.
- Destination URL validation.
- Secret generation.
- Secret encryption.
- Endpoint ownership enforcement.
- Endpoint retrieval.
- Endpoint listing.
- Endpoint updates.
- Endpoint deletion.
- Secret rotation.

Requirements:

- Inject dependencies through the existing mechanism.
- Use the endpoint repository.
- Reuse existing authentication and authorization context.
- Follow existing error handling.
- Keep HTTP transport concerns out of the service.

Do not move business logic into HTTP handlers.

Do not create global service dependencies.

---

## 9. Handler Layer

Implement HTTP handlers using the existing handler conventions.

Required routes:

| Method | Route | Operation |
|---|---|---|
| POST | `/v1/endpoints` | Create endpoint |
| GET | `/v1/endpoints` | List endpoints |
| GET | `/v1/endpoints/:id` | Retrieve endpoint |
| PATCH | `/v1/endpoints/:id` | Update endpoint |
| DELETE | `/v1/endpoints/:id` | Delete endpoint |
| POST | `/v1/endpoints/:id/rotate-secret` | Rotate secret |

Requirements:

- Use existing request binding.
- Use existing validation patterns.
- Use existing middleware.
- Use existing response structures.
- Use existing error response helpers.
- Delegate business logic to services.
- Register routes through the existing router setup.

Do not create a second HTTP framework or router.

---

## 10. Dependency Injection

Integrate the new endpoint functionality into the existing application composition root.

Follow the actual dependency flow in the repository.

The intended conceptual dependency chain is:

```text
Application
    |
    v
Repository
    |
    v
Service
    |
    v
Handler
    |
    v
Router
```

This does not authorize introducing a new dependency injection container.

Requirements:

- Reuse the existing database instance.
- Reuse existing logger and configuration.
- Reuse existing authentication dependencies.
- Inject repositories into services.
- Inject services into handlers.
- Register handlers through the existing router.
- Preserve existing initialization and shutdown behaviour.

Do not construct dependencies inside handlers.

Do not introduce package-level mutable dependencies.

---

## 11. Testing Requirements

Follow existing repository testing conventions.

### Model and repository tests

- Endpoint creation.
- Endpoint retrieval.
- Endpoint listing.
- Endpoint update.
- Endpoint deletion.
- Project ownership isolation.
- Missing endpoint behaviour.
- Secret persistence.

### Service tests

- Valid endpoint creation.
- Invalid URL rejection.
- Secret generation.
- Secret encryption.
- Endpoint update.
- Secret rotation.
- Unauthorized ownership access.
- Missing endpoint behaviour.

### Handler tests

- Successful endpoint creation.
- Invalid request body.
- Missing authentication.
- Unauthorized resource access.
- Endpoint retrieval.
- Endpoint listing.
- Endpoint updates.
- Endpoint deletion.
- Secret rotation response.

### Security tests

- Reject unsupported schemes.
- Reject malformed URLs.
- Reject localhost.
- Reject loopback IPs.
- Reject private IPs.
- Reject link-local IPs.
- Reject metadata service destinations.
- Reject invalid DNS resolutions.
- Verify that endpoint responses never expose stored secrets.

Do not mock every layer unnecessarily.

Use the repository's existing test database and mock conventions.

---

## 12. Documentation

Update documentation only where necessary.

Document:

- Endpoint API routes.
- Authentication requirements.
- Endpoint creation request and response.
- Secret handling.
- Secret rotation.
- URL validation restrictions.
- Configuration changes, if any.

Do not document event delivery as implemented.

Do not claim that webhook events can already be delivered.

---

## 13. Definition of Done

Phase 01 is complete only when:

- [ ] Existing repository architecture has been inspected.
- [ ] Existing conventions have been followed.
- [ ] Endpoint model is implemented.
- [ ] Endpoint migration is implemented.
- [ ] Endpoint repository is implemented.
- [ ] Endpoint service is implemented.
- [ ] Endpoint handlers are implemented.
- [ ] Routes are registered.
- [ ] Existing authentication is integrated.
- [ ] Project ownership is enforced.
- [ ] Endpoint creation works.
- [ ] Endpoint listing works.
- [ ] Endpoint retrieval works.
- [ ] Endpoint updates work.
- [ ] Endpoint deletion works.
- [ ] Secret rotation works.
- [ ] Signing secrets are encrypted at rest.
- [ ] Signing secrets are never exposed through normal retrieval.
- [ ] URL validation is implemented.
- [ ] Tests are added and executed.
- [ ] Existing tests continue to pass.
- [ ] Application builds successfully.
- [ ] Documentation is updated where necessary.

---

## 14. Out-of-Scope Verification

Before marking the phase complete, verify that no unrelated infrastructure was introduced.

The following must remain unimplemented:

- Event ingestion.
- Event subscriptions.
- Delivery records.
- Delivery attempts.
- Asynq delivery tasks.
- Delivery workers.
- Transactional outbox.
- Retry engine.
- Dead-letter queue.
- Manual replay.
- Outbound webhook HTTP execution.

Existing job infrastructure must remain intact and must not be replaced or redesigned.

---

## 15. Final Implementation Report

After completing the phase, provide:

### Implementation summary

What functionality was added?

### Repository references

Which existing files and implementations were reused as references?

### Files changed

List every created and modified file.

### Architecture compliance

Explain how models, repositories, services, handlers and dependency injection follow the existing repository conventions.

### Tests

List the commands executed and their actual results.

### Security

Explain secret storage, ownership enforcement and URL validation.

### Deferred work

List features intentionally left for subsequent phases.

### Deviations

Report any deviations from `AGENTS.md` or `product.md`, including their justification.

Do not claim completion if required tests have not been executed.

---

## Final Instruction

**Implement only Phase 01.**

Extend the existing Go backend template. Do not redesign it.

The existing repository is the implementation reference. `AGENTS.md` is the engineering contract. `product.md` is the overall product specification. This document is the current phase boundary.

If implementation requires an architectural decision not established by the repository, stop and ask before proceeding.
