# Phase 06: Failure Injection and Load Testing

Status: Accepted
Date: 2026-11-27

## Summary

Add a reliability test suite that proves Cove recovers from every failure mode listed in `docs/product.md` section 14, and a k6 load suite that reports p50, p95, and p99 latency for ingestion, reads, and the delivery pipeline. Add a development only CIDR allowlist so tests can deliver to local receivers without weakening production SSRF protections.

## Context

Phases 01 through 05 delivered the product and its observability and security work. The repository has unit tests, integration tests, and a happy path smoke script, but it does not exercise the failure modes that define a reliable webhook platform. CI does not run end to end or load tests. This phase closes that gap without adding product features, API endpoints, or schema changes.

The test harness uses the existing Testcontainers dependency, the existing Postgres and Redis setup, and the existing mock receiver pattern. The load suite uses the existing public API and the existing delivery listing endpoint to observe completion.

## Requirements

### User stories

- As an engineer, I can run one command that proves every documented failure mode is contained and recovers.
- As an engineer, I can run a load scenario and compare p50, p95, and p99 latency against agreed thresholds.
- As a reviewer, I can see failure test results and load reports in CI without running anything locally.
- As a security reviewer, I can confirm that local receiver access is development only and that production refuses the allowlist configuration.

### Acceptance criteria

- AC-1 All eight failure cases from `docs/product.md` section 14 exist as automated tests and pass against real Postgres and Redis: Redis unavailable after event persistence, worker termination during delivery, endpoint timeout, endpoint 500, endpoint 429, database failure while persisting a result, duplicate task execution, and DNS resolution change.
- AC-2 Each failure test asserts persisted state and eventual recovery, not only that an error was logged.
- AC-3 A duplicate delivery task or duplicate execute call does not send a second HTTP request and does not increase the attempt count.
- AC-4 A worker killed during an in flight delivery leaves the delivery in `processing`, and a restarted worker recovers it through the processing lease and delivers it.
- AC-5 A database failure while persisting a delivery result leaves no partial outcome. The attempt row is rolled back, the delivery remains claimable after the lease, and a later attempt succeeds.
- AC-6 The development only CIDR allowlist permits delivery to an allowlisted private or loopback address, still blocks cloud metadata and other hard blocked ranges, and is rejected at configuration load when the environment is production.
- AC-7 Four focused k6 scenarios exist: ingestion, read API, delivery pipeline, and recovery after a temporary Redis outage. Each reports p50, p95, and p99 and has explicit thresholds.
- AC-8 k6 writes a JSON summary and a Markdown report with percentiles and threshold results. CI uploads both artifacts.
- AC-9 Taskfile targets run the failure suite, each load scenario, and the recovery scenario. A repository local agent skill documents prerequisites, commands, report locations, and triage.
- AC-10 Deterministic failure tests run on every pull request. Worker termination, DNS change, and k6 run nightly or on demand, not on every pull request.
- AC-11 The existing build, vet, unit test, and integration test suite stay green, and `git diff --check` passes.

## Options considered

- **Toxiproxy for network faults.** Rejected. Stopping real containers, cancelling workers, and controlling the receiver covers the documented cases with fewer moving parts and exercises the real code paths.
- **Mock only tests.** Rejected. Mocking Postgres and Redis would miss transaction, lease, and outbox behaviour that this phase exists to prove.
- **Public tunnel for local receivers.** Rejected as the primary path. A development only CIDR allowlist keeps tests self contained. The existing public URL smoke path remains available.
- **One large k6 script.** Rejected. Separate scenarios give independent thresholds and make regressions attributable.
- **Run k6 on every pull request.** Rejected. Shared runners make thresholds noisy, and the suite is slower than the deterministic failure tests.
- **A boolean SSRF bypass.** Rejected. A boolean is too broad. A CIDR allowlist is narrow and can be validated.
- **A hostname allowlist.** Rejected. Hostnames still resolve to arbitrary addresses and weaken rebinding protection.

## Decision

Build a Go failure injection suite under `e2e/failure` that uses Testcontainers for Postgres and Redis, a controllable `httptest` receiver, database triggers, duplicate task enqueueing, and one process level worker kill test. Build four focused k6 scenarios under `e2e/load` running the pinned `grafana/k6:2.4.0` image. Add a development only `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` setting that is rejected in production. Split CI into a pull request job for deterministic failure tests and a nightly job for worker termination, DNS change, and load testing.

## Rationale

Real dependencies are required to test transactional outbox behaviour, claim rules, and lease recovery. Direct fault injection is deterministic and readable. Focused k6 scenarios keep thresholds meaningful. A CIDR allowlist is the narrowest exception that lets containers reach a local receiver while production remains strict.

## Feature design

### Data model

No schema changes. The suite reads and writes the existing `events`, `deliveries`, `delivery_attempts`, `outbox_messages`, `endpoints`, `endpoint_subscriptions`, `projects`, and `api_keys` tables. The database failure test creates a temporary trigger on `delivery_attempts` for one delivery and drops it during cleanup. Test rows are isolated by a unique project name and are removed in `t.Cleanup`.

### State transitions under test

- Pending to processing to delivered on success.
- Pending to processing to retry scheduled on timeout, 429, 500, and retryable transport errors.
- Processing to retry scheduled or failed through stale recovery after a crash.
- Processing remains processing when result persistence fails, then recovers through the lease.
- Delivered remains delivered when a duplicate task is handled, with no new attempt row.

### Configuration

Add `AllowedPrivateCIDRs []string` to `config.DeliveryConfig` with koanf tag `allowed_private_cidrs` and environment variable `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS`. The default is empty.

At configuration load, parse each entry with `net.ParseCIDR`. An invalid entry is a configuration error. After parsing, if `Primary.Env == "production"` and the list is non empty, return a validation error. The setting is development and test only.

The failure harness sets a narrow allowlist such as `127.0.0.1/32` for `httptest` receivers. The Compose test override uses a dedicated network with a narrow subnet such as `172.30.0.0/24` and a static receiver address such as `172.30.0.10`.

### SSRF policy

Add a policy aware destination validator and connection control in `internal/lib/security`. Keep `ValidateDestinationURL` and `IsProhibitedIP` as strict wrappers with an empty policy so existing callers do not change behaviour.

The policy evaluation order is:

1. Reject anything that is not HTTP or HTTPS, has no host, or contains user information.
2. Reject `localhost` and `*.localhost` by name.
3. Reject unresolved hosts.
4. Unwrap IPv4 mapped IPv6 addresses before classification.
5. Always reject multicast, unspecified, and link local addresses regardless of the allowlist. This covers `169.254.169.254`, `169.254.170.2`, and IPv6 link local metadata paths.
6. Always reject a small explicit metadata deny list regardless of the allowlist: `169.254.169.254`, `169.254.170.2`, `100.100.100.200`, and `fd00:ec2::254`.
7. If the address belongs to an allowlisted CIDR, permit it.
8. Otherwise reject loopback, private, and link local addresses as today.

The same policy must run at validation time and at connection time so DNS rebinding remains blocked. The webhook client receives the policy and builds its dial control from it. The endpoint service receives the policy and uses the policy aware validator on create and update.

The existing SSRF tests are extended to cover table driven prohibited categories, IPv4 mapped IPv6, metadata IPv4 and IPv6, the allowlist permitting loopback, the allowlist not permitting metadata, and a rebinding simulation where validation resolves a public address but the connection control sees a prohibited address.

### Failure test harness

Location: `e2e/failure`. Package name `failure_test`. Build tags separate the pull request suite from the nightly suite.

Harness responsibilities:

- Start Postgres 16 and Redis 8 containers with random host ports. Skip with a clear message when Docker is unavailable.
- Apply migrations using the existing database helpers.
- Build repositories, the endpoint service with the test policy, the webhook client with the test policy, the delivery service, the outbox dispatcher, and the job service.
- Provide a controllable receiver with status code, response delay, optional blocking, request count, and captured headers and body.
- Seed a user, project, endpoint, subscription, and API key directly through repositories so tests do not depend on Clerk.
- Use shortened delivery settings: timeout around one second, initial backoff around ten milliseconds, maximum backoff around one hundred milliseconds, three maximum attempts, dispatcher interval around fifty milliseconds, and a processing lease around one second.
- Clean containers, triggers, and rows in `t.Cleanup`.

Deterministic tests for every pull request:

1. **Redis unavailable after event persistence.** Stop Redis, ingest an event through the API key route, assert the event, delivery, and outbox rows exist, start the dispatcher and observe enqueue failure, restart Redis, and assert the outbox drains and the delivery is delivered exactly once.
2. **Endpoint timeout.** Receiver delays longer than the configured timeout. Assert one attempt with an error, status `retry_scheduled`, and a future `next_attempt_at`.
3. **Endpoint 500.** Receiver returns 500. Assert the attempt records 500 and the delivery is `retry_scheduled`.
4. **Endpoint 429.** Receiver returns 429. Assert the attempt records 429 and the delivery is `retry_scheduled`.
5. **Database failure while persisting a result.** Create a trigger that raises on `delivery_attempts` insert for the target delivery. Run the delivery. Assert an error, status `processing`, attempts incremented, and no attempt row. Drop the trigger, expire the lease, run stale recovery, and assert eventual delivery.
6. **Duplicate task execution.** Enqueue the same Asynq delivery task twice and run the worker, or call execute twice. Assert the receiver saw exactly one request, attempts is one, and the status is `delivered`.

Nightly tests:

7. **Worker termination during delivery.** Build `cmd/cove`, start it against the containers with a short processing lease, seed an outbox message and delivery, and block the receiver on the first request. Send SIGKILL to the server. Assert the delivery remains `processing`. Restart the server, allow the receiver to respond, and assert stale recovery requeues the delivery, the second attempt succeeds, and the final status is `delivered` with at least two attempts.
8. **DNS resolution change.** Use an injected resolver that returns a public address at validation time and a connection control that sees a prohibited address. Assert the client returns the destination rejected sentinel, the destination is never reached, and the delivery fails permanently with an attempt recorded.

### k6 load suite

Location: `e2e/load`. Runtime: `grafana/k6:2.4.0`, invoked through Docker so no local k6 install is required.

Shared files:

- `config.js` reads `BASE_URL`, `CLERK_TOKEN`, `PROJECT_ID`, `API_KEY`, `RECEIVER_URL`, `VUS`, and `DURATION` from the environment and centralises headers.
- `setup.js` creates a project, endpoint, subscription, and API key when IDs are not supplied. It uses the Clerk token for authenticated routes and the project header for project scoped routes.
- `summary.js` implements `handleSummary` and writes a JSON document and a Markdown report with p50, p95, p99, error rate, and threshold status.

Scenarios:

1. **Ingestion.** Twenty constant VUs for five minutes. Each iteration posts a unique `order.created` event with a unique idempotency key. Thresholds: p95 under 500ms, p99 under 1s, error rate under 1 percent.
2. **Read API.** Ten constant VUs for five minutes against delivery and event list endpoints. Thresholds: p95 under 300ms, p99 under 750ms, error rate under 1 percent.
3. **Delivery pipeline.** Ingest events at a controlled rate, then poll `GET /api/v1/deliveries?event_id=...` until the delivery is delivered or failed. Record end to end latency from ingest to delivered. Thresholds: p95 under 5s, p99 under 15s, failed delivery rate under 1 percent.
4. **Recovery after temporary outage.** Run ingestion with a steady rate, stop Redis for a short window, start Redis again, and assert the outbox drains with no event loss and delivery resumes. This scenario is nightly only.

The first baseline calibrates the thresholds. The provisional ceilings above are replaced in the spec implementation report after the first run on the target environment, and any change is documented with the observed numbers.

### API surface

No new product endpoints. The suite uses the existing APIs:

- `POST /api/v1/events` with `Authorization: Bearer <api key>` and `Idempotency-Key`.
- `GET /api/v1/events` and `GET /api/v1/deliveries` with `Authorization: Bearer <clerk token>` and `X-Cove-Project`.
- Existing project, endpoint, subscription, and API key routes for setup.

The only new external configuration is `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS`, which is rejected in production.

### Security model

The allowlist is denied by default and empty by default. It is rejected in production at configuration load. It never permits metadata, multicast, unspecified, or link local addresses. It never disables scheme, host, user information, or DNS resolution checks. It applies at validation time and at connection time. Tests never log endpoint secrets, request bodies, or signing secrets.

### Critical test scenarios mapped to acceptance criteria

| Scenario | AC |
|---|---|
| Redis down after event persistence, then recovery | AC-1, AC-2 |
| Worker kill, lease recovery, second attempt delivered | AC-1, AC-2, AC-4 |
| Timeout, 500, and 429 produce retry scheduled with persisted attempt | AC-1, AC-2 |
| Database failure rolls back the result and recovers | AC-1, AC-2, AC-5 |
| Duplicate task sends once and does not add an attempt | AC-1, AC-2, AC-3 |
| DNS rebinding is rejected at connection time | AC-1, AC-6 |
| Allowlist permits local receiver, blocks metadata, production rejects | AC-6 |
| Four k6 scenarios with percentiles and thresholds | AC-7 |
| JSON and Markdown reports uploaded | AC-8 |
| Taskfile targets and agent skill | AC-9 |
| Pull request and nightly CI split | AC-10 |
| Existing suite and diff check | AC-11 |

## Build plan

✓ 1. Add `DeliveryConfig.AllowedPrivateCIDRs`, parsing, defaults, documentation, and the production guard. Tag AC-6.
✓ 2. Add the policy aware SSRF validator and connection control, keep strict wrappers, and extend the security and webhook tests with prohibited categories, metadata, mapped IPv6, allowlist behaviour, and rebinding. Tag AC-1, AC-6.
✓ 3. Wire the policy into the endpoint service and webhook client composition in `internal/service/services.go`, preserving existing constructors for tests. Tag AC-6.
✓ 4. Add the Compose test network and static receiver address, and set the allowlist for the test stack. Tag AC-1, AC-6, AC-8.
✓ 5. Build the failure harness with containers, receiver, seeding, shortened settings, and cleanup. Tag AC-1, AC-2.
✓ 6. Add the deterministic failure tests for Redis down, timeout, 500, 429, database failure, and duplicate task. Tag AC-1 through AC-5.
✓ 7. Add the nightly worker termination process test and the DNS change test. Tag AC-1, AC-4.
✓ 8. Add the k6 shared config, setup, and summary helpers plus the ingestion and read scenarios. Tag AC-7, AC-8.
✓ 9. Add the delivery and recovery scenarios with polling and outage handling. Tag AC-7, AC-8.
✓ 10. Add Taskfile targets for failure, load, recovery, and Compose test lifecycle, and add the repository local agent skill. Tag AC-9.
✓ 11. Add the pull request failure job, the nightly workflow, and artifact uploads. Tag AC-10.
✓ 12. Update `README.md` and add the phase implementation report, then run gofmt, go vet, go build, the full test suite, and `git diff --check`. Tag AC-11.

## Consequences

### Positive

- Every documented failure mode has an automated proof, not a claim.
- Load regressions become visible through percentile thresholds.
- The harness runs the real database, queue, worker, and HTTP client paths.
- CI reports enough evidence for a release decision.

### Negative and tradeoffs

- The suite depends on Docker and adds CI time.
- The nightly suite and k6 reports can be noisy on shared runners.
- The development allowlist is a small security surface. It is mitigated by default empty, narrow CIDRs, hard blocked metadata, and a production guard.
- Provisional thresholds need calibration from the first baseline.

### Neutral

- No schema changes and no new product endpoints.
- The public URL smoke path remains supported.

## Follow-up

- Calibrate thresholds after the first baseline and record the observed numbers in the implementation report.
- Consider per endpoint retry policies and Retry-After handling in a later phase.
- Consider synthetic monitoring that runs the smoke path on a schedule against a deployed environment.

## References

None.
