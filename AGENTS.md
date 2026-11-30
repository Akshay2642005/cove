# AGENTS.md — Cove Engineering Rules

This document defines the mandatory engineering rules for implementing Cove in this repository.

All AI coding agents, automated coding tools and human contributors must follow these instructions.

**The existing repository is the source of truth.** The Cove product specification defines what to build. The existing codebase defines how to build it.

Do not replace established repository conventions with a new architecture, personal preferences, or generic boilerplate patterns.

---

# 0. Repository Layout

Cove is a monorepo with Bun workspaces and Turbo.

```
apps/backend/     Go API (module name stays `backend`); owns e2e/, mocks/, templates/
apps/site/        Marketing site (Next.js static export)
apps/dashboard/   Admin dashboard (Next.js + Clerk)
packages/ui/      Shared shadcn primitives and cn helper (@cove/ui)
packages/api-client/  Typed Cove API client (@cove/api-client)
docs/             Product and phase specifications
compose.yaml      Local infrastructure and API container
```

Run Go commands from `apps/backend` (or through the root `Taskfile.yml`, which
delegates with `dir: apps/backend`). Run web commands from the repository root
with Bun and Turbo. `go.mod` lives in `apps/backend/go.mod`; its module name is
`backend`, so internal imports stay `backend/internal/...`.

Do not add a second Go module or move `docs/` into a workspace.

---

# 1. Primary Objective

Implement Cove incrementally using the existing Go backend template.

The implementation must reuse the repository's established:

- Application structure.
- Models and data representations.
- Repository layer.
- Service layer.
- HTTP handler layer.
- Dependency injection and initialization.
- Configuration management.
- Database and migration infrastructure.
- Background job infrastructure.
- Logging and error handling.
- Authentication and authorization.
- Testing conventions.

Do not introduce a parallel architecture.

Do not restructure the application simply because another architecture appears more attractive.

Do not create abstractions without a demonstrated requirement.

---

# 2. Repository-First Development

Before implementing any feature, inspect the existing repository.

Never assume that a package, type, function, interface, configuration field, helper or dependency exists.

## 2.1 Mandatory inspection

Inspect the following before writing implementation code:

1. `go.mod` and `go.sum`.
2. Repository directory structure.
3. Existing README and documentation.
4. Existing configuration definitions and loading.
5. Existing database initialization.
6. Existing models.
7. Existing repositories.
8. Existing services.
9. Existing HTTP handlers.
10. Existing dependency injection and application initialization.
11. Existing job infrastructure.
12. Existing middleware and authentication.
13. Existing error handling and logging.
14. Existing tests and test utilities.
15. Existing migrations.

Use actual implementations as references, not just filenames.

## 2.2 Reference implementation rule

When implementing a new component, locate the closest existing component that performs a similar responsibility.

For example:

| New implementation | Existing reference |
|---|---|
| Endpoint model | Existing database models |
| Endpoint repository | Existing repository implementations |
| Endpoint service | Existing service implementations |
| Endpoint handler | Existing HTTP handlers |
| Delivery job | Existing Asynq task definitions |
| Delivery handler | Existing job handlers |
| Database migration | Existing migration conventions |
| Configuration | Existing config structures |
| Dependency injection | Existing application initialization |
| Integration test | Existing integration tests |

Follow the same patterns for:

- Naming.
- File organization.
- Constructors.
- Method receivers.
- Interfaces.
- Context propagation.
- Error wrapping.
- Logging.
- Database operations.
- Testing.
- Formatting.

If an established pattern is unclear, inspect additional examples before deciding.

If the repository does not establish a convention, explain the ambiguity and ask before introducing a new architectural convention.

---

# 3. Mandatory Layered Architecture

Cove must follow the existing repository's layered architecture.

The intended responsibility boundaries are:

```text
HTTP Request
     |
     v
  Handler
     |
     v
  Service
     |
     v
 Repository
     |
     v
 Database
```

Background processing follows the existing job architecture:

```text
Service
   |
   v
Job Constructor
   |
   v
Asynq Client / Enqueue
   |
   v
Redis
   |
   v
Asynq Server
   |
   v
Registered Job Handler
   |
   v
Service / Repository
```

These diagrams describe responsibilities, not permission to introduce new package structures. Use the repository's actual package organization.

## 3.1 Models

Models must follow the existing model conventions.

Requirements:

- Reuse existing model packages.
- Follow existing struct naming.
- Follow existing database tags and JSON tags.
- Follow existing UUID conventions.
- Follow existing timestamp conventions.
- Follow existing relationship and foreign-key conventions.
- Follow existing validation conventions.
- Follow existing database serialization patterns.

Do not introduce a separate `domain` package, DTO framework, entity framework or model abstraction unless the repository already uses it or the project explicitly approves the change.

Do not place HTTP-specific logic in database models.

Do not put database queries inside models.

## 3.2 Repositories

Repositories own data access.

Requirements:

- Follow existing repository interfaces and implementations.
- Follow existing constructor patterns.
- Receive database dependencies through the established injection mechanism.
- Accept `context.Context` where consistent with existing conventions.
- Follow existing query execution and transaction patterns.
- Return errors using existing conventions.
- Keep SQL and persistence logic inside the repository layer.

Repositories must not:

- Handle HTTP requests.
- Know about HTTP status codes.
- Enqueue Asynq jobs directly unless the existing architecture explicitly assigns that responsibility to repositories.
- Contain business workflow orchestration.
- Initialize database connections independently.
- Create their own global database clients.

If the repository already uses interfaces, preserve that pattern. Do not create redundant interfaces around every function.

## 3.3 Services

Services own business logic and orchestration.

Requirements:

- Follow existing service structures.
- Follow existing constructor signatures and dependency injection.
- Receive repositories and required dependencies through the existing service initialization mechanism.
- Reuse existing shared service dependencies.
- Return errors using established conventions.
- Keep HTTP-specific concerns out of services.

Examples of Cove service responsibilities:

- Endpoint registration.
- Event creation.
- Idempotency enforcement.
- Delivery creation.
- Replay authorization and orchestration.
- Retry policy decisions.
- Delivery state transitions.
- Outbox coordination.

Services must not:

- Execute HTTP handler logic.
- Access global database clients.
- Construct infrastructure dependencies independently.
- Bypass repositories with direct SQL.
- Duplicate business logic in handlers.
- Introduce a separate dependency container.

A service should receive the dependencies it needs through the repository's existing injection mechanism.

## 3.4 HTTP Handlers

Handlers own HTTP transport concerns.

Requirements:

- Follow existing handler naming.
- Follow existing constructor and dependency injection conventions.
- Follow existing request and response structures.
- Follow existing validation and error response patterns.
- Follow existing authentication middleware.
- Call services to perform business operations.
- Use existing router registration conventions.

Handlers must not:

- Contain business logic.
- Execute SQL directly.
- Access Redis directly.
- Enqueue background jobs directly unless that is an established repository convention.
- Initialize service dependencies.
- Duplicate service validation.
- Implement delivery retry logic.

Keep handlers thin.

## 3.5 Background Jobs

Background jobs must use the repository's existing Asynq implementation.

Do not introduce another queue, worker framework or job abstraction.

Follow the existing job package structure and conventions.

Requirements:

- Task type definitions must follow existing naming.
- Payloads must follow existing serialization conventions.
- Task constructors must follow existing constructor patterns.
- Enqueueing must use the existing job service or client abstraction.
- Handler registration must happen through the existing job server initialization.
- Job handlers must follow existing handler signatures.
- Dependencies must be injected through the existing initialization path.
- Context and metadata propagation must follow existing utilities.
- Errors must be returned correctly so retry behaviour works.
- Logging must use the existing logger.
- Shutdown must follow existing lifecycle management.

Do not introduce package-level mutable dependencies.

Do not initialize separate Redis clients inside individual handlers.

Do not instantiate repositories independently inside job handlers.

Do not bypass the service layer from job handlers when the operation belongs to a service.

### Job execution rules

The task constructor, enqueue operation and task handler are separate responsibilities.

Do not assume constructing a task automatically enqueues it.

Do not assume registering a handler schedules a task.

Inspect the actual Asynq APIs and the repository's existing job implementation before changing worker lifecycle behaviour.

Do not introduce unnecessary goroutines around non-blocking APIs.

Preserve the existing job shutdown and dependency lifecycle.

---

# 4. Dependency Injection Is Mandatory

Dependency injection must remain consistent with the existing application.

The existing composition root is responsible for constructing and connecting application dependencies.

Follow its current initialization sequence.

For example, if the repository uses:

```text
Server
  |
  +-- Database
  |
  +-- Cache
  |
  +-- JobService
  |
  +-- Services
  |
  +-- Handlers
  |
  +-- Router
```

preserve that relationship.

The diagram is illustrative. Inspect the actual implementation before making changes.

## 4.1 Rules

- Reuse existing constructors.
- Reuse existing dependency structures.
- Pass dependencies explicitly.
- Preserve existing initialization ownership.
- Keep lifecycle management in the established application layer.
- Reuse initialized clients and connections.
- Ensure workers receive the dependencies they require.
- Avoid circular dependencies.

## 4.2 Forbidden patterns

Do not introduce:

```go
var globalDB *sql.DB
var globalRedis *redis.Client
var globalService *SomeService
```

Do not introduce hidden initialization:

```go
func SomeHandler() {
    db, _ := sql.Open("postgres", os.Getenv("DATABASE_URL"))
}
```

Do not create independent infrastructure clients inside constructors when an initialized dependency is already available.

Do not use service locators or global registries to avoid explicit dependency injection.

Do not add a second application container alongside the existing one.

---

# 5. Do Not Invent Architecture

This is a strict requirement.

The implementation must extend the existing codebase, not replace it.

Do not independently introduce:

- A new clean architecture structure.
- Hexagonal architecture abstractions.
- A new domain-driven design framework.
- CQRS infrastructure.
- Event sourcing.
- A generic workflow engine.
- A custom dependency injection container.
- A new repository framework.
- A new ORM.
- A second database connection manager.
- A second logging system.
- A second configuration system.
- A second job-processing system.
- A new HTTP framework.
- A new error-handling framework.

These technologies and patterns are not automatically prohibited forever. They require an explicit, demonstrated need and approval before implementation.

## 5.1 No speculative abstractions

Do not create interfaces, wrappers, factories, managers, providers or registries simply because they might be useful later.

An abstraction must solve an actual requirement in the current phase.

Prefer the simplest implementation consistent with existing code.

## 5.2 No unnecessary dependencies

Before adding a dependency:

1. Check whether the repository already has a suitable implementation.
2. Check whether the Go standard library is sufficient.
3. Check whether an existing dependency provides the capability.
4. Explain why a new dependency is required.
5. Obtain approval if it changes the established technology stack.

Do not upgrade unrelated dependencies.

Do not replace existing libraries without explicit justification.

---

# 6. Preserve Existing Repository Conventions

The repository's source code takes precedence over generic style guides.

Follow:

- Existing Go formatting.
- Existing naming conventions.
- Existing package naming.
- Existing import grouping.
- Existing error handling.
- Existing logging.
- Existing configuration patterns.
- Existing database access patterns.
- Existing testing patterns.
- Existing comments and documentation style.

Use `gofmt` and existing linting tools.

Do not reformat unrelated files.

Do not rename existing packages, types or functions merely to make them conform to a preferred naming convention.

Do not change public interfaces without a concrete requirement.

Do not introduce unnecessary backwards-incompatible changes.

---

# 7. Database and Migration Rules

Use the existing database infrastructure.

Requirements:

- Follow existing migration naming.
- Follow existing migration tooling.
- Follow existing SQL conventions.
- Follow existing UUID and timestamp conventions.
- Use database transactions for operations requiring atomicity.
- Add indexes for demonstrated query patterns.
- Add foreign keys and constraints where appropriate.
- Handle uniqueness and idempotency at the database level where required.
- Preserve existing migration history.

Do not:

- Introduce another ORM.
- Create tables through runtime initialization.
- Modify historical migrations unnecessarily.
- Execute raw SQL from handlers.
- Bypass repositories for convenience.
- Assume migrations have run successfully without verification.

All schema changes must be represented in the established migration system.

---

# 8. Asynq and Delivery Reliability

Cove must reuse the existing Asynq client and server infrastructure.

Do not replace it with a custom worker pool.

The following requirements apply to delivery processing.

## 8.1 Task design

A delivery task should carry the minimum information needed to identify and process a persisted delivery.

Prefer stable database identifiers over duplicating entire mutable domain objects in Redis payloads.

Follow existing task payload conventions.

## 8.2 Idempotency

Assume that tasks can execute more than once.

Workers must inspect persisted state before executing a delivery.

Duplicate task execution must not corrupt delivery state or create unintended concurrent HTTP requests.

## 8.3 Transactional outbox

Use the transactional outbox pattern for durable database-to-queue handoff.

The database is the source of truth.

Redis is the task transport.

A committed event must remain recoverable if Redis is unavailable.

Do not claim that PostgreSQL and Redis participate in a single atomic transaction.

## 8.4 Retry handling

Retry policy decisions must follow the product specification and be persisted.

Do not rely exclusively on in-memory retry timers.

Distinguish:

- Queue-level task retry.
- Delivery-level HTTP retry.
- Manual replay.

These are related but separate concepts.

Do not accidentally create two independent retry mechanisms that conflict with one another.

## 8.5 Worker lifecycle

Preserve existing worker startup and shutdown patterns.

Understand the actual behaviour of the Asynq APIs used by the repository.

Do not silently swallow startup errors.

Do not close database or Redis dependencies while active workers still depend on them.

---

# 9. Security Requirements

Security must be implemented within the existing middleware, configuration, service and infrastructure patterns.

For Cove:

- Enforce project ownership.
- Authenticate event ingestion.
- Store API keys as hashes.
- Protect signing secrets.
- Validate destination URLs.
- Prevent SSRF.
- Validate DNS resolution and connection destinations.
- Disable redirects by default.
- Apply bounded HTTP timeouts.
- Limit request and response sizes.
- Avoid logging secrets.
- Use constant-time signature verification where applicable.
- Prevent unauthorized delivery replay.

Do not implement security checks only in handlers if they are business or infrastructure invariants that must also apply to background jobs.

Never trust client-provided identifiers without checking ownership.

---

# 10. Phase-Based Implementation Rules

Cove is developed in explicitly defined phases.

Only implement the phase requested by the user.

The `product.md` file defines the overall product scope.

The current phase defines the permitted implementation scope.

## 10.1 Before implementing a phase

The agent must:

1. Read `AGENTS.md`.
2. Read `product.md`.
3. Inspect the relevant existing source files.
4. Identify reusable implementations.
5. Identify the exact files that need modification or creation.
6. Explain the implementation plan.
7. Identify dependencies and integration points.
8. Identify tests required for the phase.

Do not begin unrelated future-phase implementation.

## 10.2 During implementation

- Work incrementally.
- Reuse existing implementations.
- Keep changes focused.
- Preserve architecture.
- Avoid speculative features.
- Avoid unrelated refactoring.
- Avoid placeholder implementations.
- Do not silently skip error handling.
- Do not create duplicate functionality.
- Do not leave broken intermediate code.

## 10.3 After implementation

Verify:

- Formatting.
- Compilation.
- Relevant unit tests.
- Relevant integration tests.
- Database migrations.
- Dependency injection.
- Router registration.
- Job registration.
- Error propagation.
- Resource lifecycle.

Report:

1. What was implemented.
2. Which existing patterns were reused.
3. Which files were created.
4. Which files were modified.
5. Which tests were executed.
6. Whether tests passed.
7. Known limitations.
8. Any deviations from `product.md` or `AGENTS.md`.

Do not claim that tests passed unless they were actually executed.

---

# 11. File and Code Modification Rules

Before creating a file, check whether an existing file already owns that responsibility.

Before modifying a file, understand its callers and dependencies.

Do not:

- Duplicate existing types.
- Create alternative implementations of existing services.
- Move packages without explicit approval.
- Rename existing files without necessity.
- Delete existing functionality to simplify implementation.
- Rewrite working code unrelated to the current phase.
- Add unused dependencies.
- Add placeholder interfaces.
- Leave TODO-only implementations.
- Generate large amounts of boilerplate without functional behaviour.

If a required feature can be added to an existing package cleanly, prefer that over creating a new package.

If the existing structure genuinely cannot accommodate a requirement, explain why before changing it.

---

# 12. Testing Rules

Tests must follow the repository's existing testing conventions.

Prefer testing behaviour rather than implementation details.

Use:

- Existing test helpers.
- Existing fixtures.
- Existing mocks.
- Existing integration test infrastructure.
- Existing test database configuration.

Do not introduce a new testing framework without approval.

For Cove, test at minimum:

- Event creation.
- Idempotency.
- Endpoint ownership.
- Delivery state transitions.
- Job payload serialization.
- Job enqueueing.
- Worker handler behaviour.
- HTTP delivery success.
- HTTP delivery failure.
- Retry behaviour.
- Outbox recovery.
- Duplicate task execution.
- Replay authorization.
- SSRF protections.

Never weaken or delete existing tests to make an implementation pass.

---

# 13. Documentation Rules

Read and update the relevant existing documentation.

Keep `product.md` as the product-level specification.

Keep `AGENTS.md` as the engineering and repository instruction contract.

Do not duplicate the entire product specification into source comments.

Update README documentation only when the implemented phase changes setup, configuration, commands or externally visible functionality.

Document configuration variables and their purpose.

Do not invent environment variables, API routes or configuration fields that are not implemented.

---

# 14. Conflict Resolution

When instructions conflict, use this priority:

1. Explicit instructions in the current user request.
2. Existing working repository architecture and established conventions.
3. This `AGENTS.md`.
4. `product.md`.
5. General Go best practices.

If an explicit requirement conflicts with an existing architecture, explain the conflict and ask before making a structural change.

Do not silently choose a new architecture.

Do not interpret missing information as permission to invent an implementation.

---

# 15. Mandatory Agent Behaviour

Before every implementation phase, the agent must establish:

- What already exists?
- Which existing implementation is the reference?
- Which existing dependencies are injected?
- Which existing layers are involved?
- Which files need to change?
- Which tests verify the change?
- What is explicitly outside the phase scope?

If any of these questions cannot be answered from the repository, inspect further.

If the answer remains unclear, ask.

**The agent must not substitute assumptions for repository inspection.**

---

# 16. Definition of Done

A phase is complete only when:

- The requested functionality works.
- Existing architecture is preserved.
- Existing dependency injection is used.
- Models follow repository conventions.
- Repositories own persistence.
- Services own business logic.
- Handlers own HTTP concerns.
- Jobs use existing Asynq infrastructure.
- No unnecessary dependencies or abstractions were introduced.
- Database changes use existing migrations.
- Relevant tests pass.
- Existing functionality remains intact.
- Documentation is updated where necessary.

---

# Final Rule

**Extend the repository. Do not redesign the repository.**

Cove is a new product built on top of the existing Go backend template.

The objective is to implement the product using the codebase's established models, repositories, services, handlers, jobs and dependency injection.

Do not create a parallel implementation of infrastructure that the repository already provides.

When in doubt, inspect the existing code before writing new code.

