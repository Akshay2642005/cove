---
bug_id: BUG-2026-12-06T144331Z
status: fixed
severity: medium
priority: P1
scope: backend-cache
summary: Overview status counts remain stale after deliveries change
---

# BUG-2026-12-06T144331Z: Overview counts remain stale after deliveries change

## Problem

The Deliveries page shows status-tab counts that lag behind its own delivery rows. Reproduce by opening Deliveries for project `0e015e9f-759b-48dc-a8f1-1d462bc6a678`, with recent failed deliveries present, and compare the tabs against the list filtered to failed deliveries. The list showed four failed rows while the overview-backed summary reported one failed and three deliveries total; the database had four failed and two delivered deliveries in the seven-day window.

Expected: each overview poll reflects the current aggregate response, subject only to the existing overview service cache window.

Actual: overview polling can repeatedly return an older HTTP response from Redis while the delivery-list route returns current records.

## Root Cause Analysis

### Reproduce

- Environment: local Cove Compose stack, dashboard and backend containers, Postgres and Redis.
- The Deliveries page polls the overview endpoint every 15 seconds and separately loads deliveries.
- Redis held a successful bare overview response showing 3 deliveries (2 delivered, 1 failed), with a range ending at `2026-12-05T12:19:20.816568554Z` and about 122 seconds remaining on its TTL.
- The database contained 6 deliveries in the same project and seven-day window (4 failed, 2 delivered), including three deliveries created after the cached range end.

### Isolate

- The overview response is served through the shared HTTP response cache before the route handler runs.
- The cache middleware defaults to a five-minute TTL and caches successful GET responses by route and query.
- Successful writes invalidate only their own route and parent collection. They do not invalidate the overview route, and asynchronous delivery state changes do not pass through the HTTP write invalidation at all.
- The Deliveries page reads status counts only from the overview response, while its list request is uncached or independently refreshed.
- The fixed-range overview key seen during investigation belongs to the Overview page; it is not the bare overview request from the Deliveries page.

### Hypothesize and Verify

The shared HTTP cache serves a stale overview snapshot for the remainder of its five-minute TTL. This was verified by comparing the live Redis response body and remaining TTL against database aggregates and confirming the middleware returns successful cache hits before invoking the next handler. The route has no write-path invalidation for delivery/event mutations.

Security impact: NONE — no security exploit path identified. The defect exposes stale aggregate counts only within the already authenticated and project-scoped response.

Risk level: Low.

## TDD Fix Plan

1. **RED**: Add a middleware-level HTTP behavior test that seeds a stale cached overview response, requests the overview path with the cache middleware configured to skip it, and asserts the live handler response is returned. Confirm the test fails against the current default configuration.
   **GREEN**: Configure the existing shared cache middleware to skip the overview route using its existing skip-path option. This prevents both cache reads and writes for overview while preserving the overview service's existing cache-aside behavior.
   **verify**: `DOCKER_HOST=unix://$HOME/.docker/run/docker.sock go test -count=1 ./internal/middleware/...` (from `apps/backend`).

2. **RED/GREEN regression boundary**: Verify a non-skipped GET still uses the shared response cache, preventing the overview fix from disabling caching for unrelated API routes.
   **verify**: same focused middleware test command.

3. **REFACTOR**: Keep the skip narrowly scoped to the overview route; do not broaden cache policy or introduce a WebSocket/push subsystem.

## Acceptance Criteria

- [x] Overview requests do not read stale HTTP response-cache entries.
- [x] Non-overview API GET responses retain existing HTTP caching behavior.
- [x] The Deliveries page's 15-second overview polling receives fresh aggregate responses.
- [x] Existing backend tests pass.
- [x] No WebSocket infrastructure or unrelated cache-policy changes are introduced.

## Resolution

**Fixed:** 2026-12-06
**Root cause confirmed:** The shared HTTP response cache served successful `/api/v1/overview` responses for five minutes, and event/delivery writes or asynchronous delivery transitions did not invalidate that route's cache key.
**Fix applied:** Configured the existing cache middleware to skip `/api/v1/overview`, bypassing both HTTP cache reads and writes while leaving existing service-level caching and other API route caching intact.
**Hardening added:** A Redis-backed middleware regression test seeds a stale overview response and verifies the live handler result is returned, while a non-overview GET continues to use the cache. A backend source sweep found no sibling aggregate-cache routes.
**Evidence:** The focused Redis-backed middleware test and full `go test -count=1 ./...` backend suite passed. Root `bun run typecheck`, `bun run lint`, and `bun run build` passed.
**Commit:** `48e2d3e fix(overview): bypass stale HTTP response cache` (preceded by RED test commit `6412661`).

The generalize-fix sweep is recorded in `specs/verifications/generalize-sweep-BUG-2026-12-06T144331Z-overview-counts-stale.json`; the repository does not include `scripts/verify-generalize-sweep.sh`, so its automated verifier could not be run.
