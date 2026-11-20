# Phase 02T — Test Suite Plan for the Implemented System

**Status:** Planned
**Date:** 2026-11-20

## 1. Objective

Give the code that exists today a real test suite.

Right now the only behavioural coverage for HookRelay lives in one file,
`internal/service/phase02_test.go`. Every other layer that the product depends
on has no tests: repositories, handlers, router, configuration, SQL error
mapping, signing and URL security, propagation, logger, and the server.

This phase deletes that single file and replaces it with a suite that covers
each layer in the repository's own style. The suite must test behaviour that a
caller relies on, not private lines. It must also keep the total runtime
reasonable, since each database test starts a container.

This phase does **not** implement Phase 02b (projects and API keys). It tests
the system as it is, with the Clerk user as the tenancy boundary.

## 2. Current state

Measured with `go test ./... -cover` using the colima Docker environment.

| Package | Coverage | Verdict |
|---|---|---|
| `cmd/hookrelay` | 0.0 | excluded, compile check only |
| `internal/cache` | 64.2 | keep, small gaps |
| `internal/config` | 0.0 | no tests |
| `internal/database` | 10.6 | migrations only happen through the test helper |
| `internal/errs` | 45.5 | partial |
| `internal/handler` | 0.0 | no tests |
| `internal/lib/breaker` | 96.8 | sufficient |
| `internal/lib/email` | 0.0 | no tests |
| `internal/lib/job` | 33.3 | partial |
| `internal/lib/propagation` | 0.0 | no tests |
| `internal/lib/security` | 21.7 | only the sanitizer |
| `internal/lib/utils` | 0.0 | no tests |
| `internal/logger` | 0.0 | no tests |
| `internal/middleware` | 15.5 | only body logger, propagation and timeout |
| `internal/model` | 75.0 | event tests only |
| `internal/otel` | 25.0 | existing tests |
| `internal/repository` | 0.0 | no tests |
| `internal/router` | 0.0 | no tests |
| `internal/server` | 0.0 | no tests |
| `internal/service` | 56.8 | one large file, phase 02 only |
| `internal/sqlerr` | 0.0 | no tests |
| `internal/testing` | 0.0 | helpers exercised indirectly |
| `internal/validation` | 61.4 | existing tests |

The single service file has 19 test functions and five helpers, and it mixes
endpoint seeding, event ingestion, subscription management, listing, detail and
authorization in one place. It is valuable, but it is not a suite. Delete it
and redistribute its scenarios into focused files.

## 3. Decisions

1. **Framework:** the standard Go `testing` package plus `testify`, which the
   repository already uses. No new test dependency. A minimal
   `test-preferences.json` records this choice for later runs.
2. **Two test kinds:**
   - pure unit tests for logic with no I/O (models, errors, config, security,
     propagation, utils, sqlerr);
   - integration tests with real PostgreSQL through
     `testing.SetupTest(t)`, and real Redis through
     `cache.SetupTestRedis(t)` where the behaviour needs it.
3. **No mocks of the database.** The repository pattern talks to Postgres, and
   the interesting failures (unique constraints, transaction rollback, ordering)
   only appear against Postgres.
4. **Test through the public surface where possible.** Repositories and
   services are tested through their exported methods. Handlers get an Echo
   context built by a test helper, with a real service behind them.
5. **No production code changes.** If a test exposes a real defect, record it
   and report it; do not bend the test or silently change the product.
6. **Determinism:** no sleeps, no real DNS in unit tests, no dependence on
   wall clock ordering. Use `require.Eventually` for the one concurrency case.
7. **Runtime budget:** each integration test starts one container, so group
   related assertions into one test function. Target under four minutes for the
   whole suite.
8. **Docker is optional:** tests that need a container skip when Docker is not
   available, exactly as `SetupTestDB` already does.

## 4. File plan

### Deleted

- `internal/service/phase02_test.go`

Its scenarios move to the service files listed in Batch 3. No behaviour is
dropped.

### Created

Batch 1, pure logic:

- `internal/model/base_test.go`
- `internal/model/endpoint_test.go`
- `internal/model/delivery_test.go`
- `internal/errs/types_test.go`
- `internal/sqlerr/error_test.go`
- `internal/sqlerr/handler_test.go`
- `internal/config/config_test.go`
- `internal/lib/security/crypto_test.go`
- `internal/lib/security/url_test.go`
- `internal/lib/propagation/propagation_test.go`
- `internal/lib/utils/utils_test.go`
- `internal/logger/logger_test.go`
- `test-preferences.json`

Batch 2, repositories:

- `internal/repository/testhelpers_test.go`
- `internal/repository/endpoint_repository_test.go`
- `internal/repository/event_repository_test.go`
- `internal/repository/subscription_repository_test.go`
- `internal/repository/delivery_repository_test.go`

Batch 3, services:

- `internal/service/testhelpers_test.go`
- `internal/service/endpoint_service_test.go`
- `internal/service/event_service_test.go`
- `internal/service/subscription_service_test.go`
- `internal/service/services_test.go`

Batch 4, HTTP:

- `internal/handler/testhelpers_test.go`
- `internal/handler/base_test.go`
- `internal/handler/endpoint_handler_test.go`
- `internal/handler/event_handler_test.go`
- `internal/handler/subscription_handler_test.go`
- `internal/handler/health_test.go`
- `internal/router/router_test.go`

Batch 5, infrastructure:

- `internal/middleware/auth_test.go`
- `internal/middleware/context_test.go`
- `internal/middleware/global_test.go`
- `internal/middleware/request_id_test.go`
- `internal/middleware/cache_test.go`
- `internal/middleware/idempotency_test.go`
- `internal/middleware/rate_limit_test.go`
- `internal/middleware/metrics_test.go`
- `internal/middleware/tracing_test.go`
- `internal/database/migrator_test.go`
- `internal/lib/email/email_test.go`
- `internal/server/server_test.go`

Files extended in place:

- `internal/cache/cache_test.go` for the missing get, set, delete and TTL
  cases.
- `internal/lib/job/job_test.go` for payload serialization and handler
  registration.

## 5. Test inventory

Test names below are the intended names. Each file may add cases while the
batch is written.

### Batch 1, pure logic

**`model/base_test.go`**

- `TestPaginatedResponseJSONFields`
- `TestBaseEmbedsIdentifiersAndTimestamps`

**`model/endpoint_test.go`**

- `TestEndpointFromModelExcludesSecret`
- `TestEndpointWithSecretResponseJSON`
- `TestEndpointResponseFieldNames`

**`model/delivery_test.go`**

- `TestDeliveryStatusConstants`
- `TestDeliverySummaryFromModel`
- `TestSubscriptionFromModel`
- `TestSubscriptionsFromModelsReturnsEmptySlice`

Also move the subscription normalization cases out of `event_test.go` into
this file.

**`errs/types_test.go`**

- `TestUnauthorizedError`
- `TestForbiddenError`
- `TestNotFoundError`
- `TestConflictError`
- `TestBadRequestErrorCarriesFields`
- `TestValidationError`
- `TestHTTPErrorErrorReturnsDetail`

**`errs/problem_test.go`** extended:

- `TestProblemFromHTTPError`
- `TestProblemValidationIncludesFieldErrors`
- `TestProblemConflictShape`

**`sqlerr/error_test.go`**

- `TestMapCodeTable`
- `TestMapSeverityTable`
- `TestConvertPgErrorNil`
- `TestConvertPgErrorWrapped`
- `TestConvertPgErrorNonPostgres`
- `TestErrCode`

**`sqlerr/handler_test.go`**

- `TestHandleErrorUniqueViolation`
- `TestHandleErrorForeignKeyViolation`
- `TestHandleErrorNotNullViolation`
- `TestHandleErrorNoRows`
- `TestHandleErrorUnknown`
- `TestHandleErrorWrappedPostgresError`

**`config/config_test.go`**

- `TestLoadConfigFullEnvironment`
- `TestLoadConfigNestedKeys`
- `TestLoadConfigRequiresAuthSecrets`
- `TestLoadConfigRequiresResendKey`
- `TestLoadConfigRejectsInvalidRedisMode`
- `TestLoadConfigAppliesObservabilityDefaults`
- `TestLoadConfigRejectsInvalidPort`

These use `t.Setenv` for every required variable and must not depend on the
developer's shell.

**`lib/security/crypto_test.go`**

- `TestDeriveKeyIsDeterministic`
- `TestEncryptDecryptRoundTrip`
- `TestDecryptWithWrongKeyFails`
- `TestDecryptTamperedCiphertextFails`
- `TestGenerateSecretLengthAndUniqueness`

**`lib/security/url_test.go`**

- `TestValidateDestinationURLAcceptsPublicLiteral`
- `TestValidateDestinationURLRejectsNonHTTPSchemes`
- `TestValidateDestinationURLRejectsLocalhost`
- `TestValidateDestinationURLRejectsLoopbackAndPrivate`
- `TestValidateDestinationURLRejectsLinkLocalAndMetadata`
- `TestValidateDestinationURLRejectsUserInfo`
- `TestValidateDestinationURLRejectsUnresolvableHost`

Use IP literals such as `93.184.216.34` for the accepted case, so the test
does not need DNS.

**`lib/propagation/propagation_test.go`**

- `TestWithPropagatedValuesRoundTrip`
- `TestAccessorsReturnEmptyWhenMissing`
- `TestNilValuesAreSafe`

**`lib/utils/utils_test.go`**

Cover each exported helper in the file with a table test. The exact names are
chosen after reading the file, since it is small and currently untested.

**`logger/logger_test.go`**

- `TestNewLoggerHonoursLevel`
- `TestNewLoggerJSONOutput`

### Batch 2, repositories

**`repository/testhelpers_test.go`**

- `newTestRepositories(t)` returns all four repositories over one test pool.
- `seedEndpoint(t, repos, userID, enabled)` inserts directly, with a fixed
  fake encrypted secret, so no URL validation or DNS is involved.
- `seedEvent(t, repos, userID, eventType, key)` inserts an event.
- `seedSubscription(t, repos, endpointID, eventType)`.

**`repository/endpoint_repository_test.go`**

- `TestEndpointRepositoryCreateAndGet`
- `TestEndpointRepositoryGetNotFound`
- `TestEndpointRepositoryListByUserOrdersAndPaginates`
- `TestEndpointRepositoryListReturnsEmptySlice`
- `TestEndpointRepositoryUpdate`
- `TestEndpointRepositoryDelete`
- `TestEndpointRepositoryRotateSecret`

**`repository/event_repository_test.go`**

- `TestCreateWithDeliveriesSelectsEnabledSubscribedEndpoints`
- `TestCreateWithDeliveriesSkipsUnsubscribedDisabledAndOtherUser`
- `TestCreateWithDeliveriesCreatesOneRowPerEndpoint`
- `TestCreateWithDeliveriesRollsBackOnEventInsertFailure`
- `TestGetByUserAndIdempotencyKey`
- `TestEventRepositoryListFiltersPaginatesAndOrders`
- `TestEventRepositoryListOmitsPayload`
- `TestEventRepositoryGetNotFound`

The rollback case pre-inserts an event with the same user and idempotency key,
then calls `CreateWithDeliveries` with a colliding event. The insert fails on
the unique index before any delivery is written, and the test asserts that the
event and delivery counts did not change.

**`repository/subscription_repository_test.go`**

- `TestReplaceForEndpointAddsAndRemoves`
- `TestReplaceForEndpointWithEmptyListClears`
- `TestReplaceForEndpointIsIdempotent`
- `TestListByEndpointOrdersByEventType`
- `TestDeleteByEndpointAndID`
- `TestDeleteUnknownSubscription`
- `TestDuplicateSubscriptionIsRejected`

**`repository/delivery_repository_test.go`**

- `TestListByEventIDOrdersByCreation`
- `TestCountByEventID`
- `TestDuplicateEventEndpointPairIsRejected`

### Batch 3, services

**`service/testhelpers_test.go`**

Move `setupPhase02`, `userContext`, `createEndpoint`, `subscribe`, `ingest`
and `assertStatus` here, renamed to neutral names: `setupServices`,
`userContext`, `createEndpoint`, `subscribeEndpoint`, `ingestEvent`,
`assertHTTPStatus`.

**`service/event_service_test.go`**

Move these unchanged in behaviour:

- `TestIngestCreatesPendingDeliveriesForMatchingEndpoints`
- `TestIngestCreatesOneDeliveryPerMatchingEndpoint`
- `TestIngestWithoutMatchingEndpointsStillPersistsEvent`
- `TestIngestIsIdempotentForSameLogicalRequest`
- `TestIngestRejectsSameKeyWithDifferentRequest`
- `TestIngestRequiresIdempotencyKey`
- `TestIngestRequiresAuthenticatedUser`
- `TestConcurrentIngestWithSameKeyCreatesOneEvent`
- `TestEventListingIsProjectScopedFilteredAndPaginated`
- `TestEventDetailIncludesDeliverySummaries`
- `TestEventDetailRejectsCrossUserAccess`
- `TestEventDetailReturnsNotFoundForUnknownEvent`
- `TestEventPayloadIsStoredCanonically`
- `TestIngestRejectsInvalidPayload`

**`service/subscription_service_test.go`**

- `TestSubscriptionManagement`
- `TestSubscriptionsRejectCrossUserAccess`
- `TestSubscriptionsRejectUnknownEndpoint`
- `TestSubscriptionChangeDoesNotDeleteHistory`
- `TestSubscriptionReplaceIsIdempotentForDuplicates`

**`service/endpoint_service_test.go`**

- `TestCreateEndpointEncryptsSecretAndDefaultsEnabled`
- `TestCreateEndpointRejectsInvalidURL`
- `TestListEndpointsDefaultsAndCapsLimit`
- `TestGetEndpointRejectsOtherUser`
- `TestGetEndpointNotFound`
- `TestUpdateEndpointValidatesURLAndOwnership`
- `TestDeleteEndpointOwnership`
- `TestRotateSecretChangesSecret`
- `TestEndpointServiceRequiresAuthenticatedUser`

Secret assertions decrypt with `security.DeriveKey` and the same key the test
server config uses.

**`service/services_test.go`**

- `TestNewServicesWiresEveryService`

### Batch 4, HTTP

**`handler/testhelpers_test.go`**

- `newTestAPI(t)` builds real repositories and services over one test database.
- `newJSONContext(t, method, path, body, userID)` returns an Echo context with
  the propagated user values that the auth middleware normally sets.
- `decodeProblem(t, response)` and `decodeJSON(t, response, target)`.
- `performRequest` runs a handler and returns the recorder.

**`handler/base_test.go`**

- `TestHandleBindsValidatesAndWritesJSON`
- `TestHandleReturnsValidationProblem`
- `TestHandlePassesServiceError`
- `TestHandleNoContentStatus`
- `TestLimitRequestBodyRejectsOversizedBody`
- `TestLimitRequestBodyRestoresReadableBody`

**`handler/endpoint_handler_test.go`**

- `TestListEndpointsDefaults`
- `TestGetEndpointInvalidID`
- `TestGetEndpointNotFound`
- `TestCreateEndpointReturnsSecret`
- `TestUpdateEndpoint`
- `TestDeleteEndpointReturnsNoContent`
- `TestRotateSecret`

**`handler/event_handler_test.go`**

- `TestCreateEventRequiresIdempotencyKey`
- `TestCreateEventRejectsOversizedBody`
- `TestCreateEventReturnsAccepted`
- `TestListEventsPaginatesAndFilters`
- `TestGetEventInvalidID`
- `TestGetEventNotFound`
- `TestGetEventRejectsCrossUser`

**`handler/subscription_handler_test.go`**

- `TestListSubscriptions`
- `TestReplaceSubscriptionsNormalizes`
- `TestDeleteSubscriptionReturnsNoContent`
- `TestSubscriptionInvalidEndpointID`

**`handler/health_test.go`**

- `TestHealthzReportsOK`
- `TestReadyzReportsOK`
- `TestReadyzReportsUnavailableWhenPoolClosed`

**`router/router_test.go`**

- `TestAllRoutesAreRegistered`
- `TestProtectedRoutesRequireAuthentication`
- `TestHealthRoutesArePublic`
- `TestUnknownRouteReturnsNotFound`
- `TestWrongMethodReturnsMethodNotAllowed`
- `TestAPIPrefixIsAPIV1`

Route assertions read `router.Routes()`, so a route accidentally removed from
registration fails the test.

### Batch 5, infrastructure

**`middleware/auth_test.go`**

- `TestRequireAuthWithoutHeaderReturns401`
- `TestRequireAuthWithMalformedHeaderReturns401`
- `TestRequireAuthErrorIsProblemJSON`

Live Clerk verification needs a real issuer and keys. Record that as a
documented gap and test only the failure surface and context wiring.

**`middleware/context_test.go`**

- `TestEnhanceContextSetsRequestIDLoggerAndUser`
- `TestGetLoggerFallsBackToDefault`

**`middleware/global_test.go`**

- `TestGlobalErrorHandlerWritesProblemForHTTPError`
- `TestGlobalErrorHandlerMapsEchoError`
- `TestGlobalErrorHandlerWrapsUnknownAs500`
- `TestGlobalErrorHandlerIncludesRequestID`

**`middleware/request_id_test.go`**

- `TestRequestIDGeneratesWhenMissing`
- `TestRequestIDPreservesIncoming`
- `TestGetRequestID`

**`middleware/cache_test.go`**

- `TestCacheControlHeadersForRead`
- `TestCacheControlHeadersForMutation`

**`middleware/idempotency_test.go`**

- `TestIdempotencyDisabledPassesThrough`
- `TestIdempotencyKeyHashIsStable`
- `TestIdempotencyRetryAfterFormatting`

**`middleware/rate_limit_test.go`** (needs Redis test container)

- `TestRateLimitDisabledPassesThrough`
- `TestRateLimitByUserReturns429`
- `TestRateLimitByIPReturns429`
- `TestRateLimitSetsRetryAfter`

**`middleware/metrics_test.go`**

- `TestInstrumentCallsNext`
- `TestInstrumentRecordsStatus`

**`middleware/tracing_test.go`**

- `TestTracingCallsNext`
- `TestTracingPropagatesTraceID`

**`database/migrator_test.go`**

- `TestMigrateAppliesAllMigrations`
- `TestMigrateIsIdempotent`

Asserts `schema_version` is 4 and the four application tables exist.

**`lib/email/email_test.go`**

- `TestPreviewDataForKnownTemplate`
- `TestTemplateConstants`
- `TestSendEmailMissingTemplateFailsBeforeNetwork`

**`server/server_test.go`**

- `TestNewFailsWithInvalidDatabase`
- `TestSetupHTTPServer`
- `TestShutdownWithoutStart`

## 6. Critical behaviour matrix

These behaviours must be asserted by name before the phase closes.

| Behaviour | Test |
|---|---|
| Event and deliveries commit in one transaction | `TestCreateWithDeliveriesRollsBackOnEventInsertFailure` |
| Only enabled, subscribed, same user endpoints receive deliveries | `TestCreateWithDeliveriesSelectsEnabledSubscribedEndpoints` |
| Idempotency is scoped per user and canonical | `TestIngestIsIdempotentForSameLogicalRequest` |
| Same key with different content returns 409 | `TestIngestRejectsSameKeyWithDifferentRequest` |
| Concurrent same key creates one event | `TestConcurrentIngestWithSameKeyCreatesOneEvent` |
| Duplicate delivery rows are impossible | `TestDuplicateEventEndpointPairIsRejected` |
| Cross user access is rejected for events | `TestEventDetailRejectsCrossUserAccess` |
| Cross user access is rejected for endpoints | `TestGetEndpointRejectsOtherUser` |
| Cross user access is rejected for subscriptions | `TestSubscriptionsRejectCrossUserAccess` |
| Payload size and shape are validated | `TestIngestRejectsInvalidPayload`, `TestCreateEventRejectsOversizedBody` |
| Protected routes require authentication | `TestProtectedRoutesRequireAuthentication` |
| Unknown errors become problem JSON, not raw errors | `TestGlobalErrorHandlerWrapsUnknownAs500` |
| Unique violation maps to a client error, conflict maps to 409 | `TestHandleErrorUniqueViolation`, `TestIngestRejectsSameKeyWithDifferentRequest` |
| Signing secrets never appear in endpoint responses | `TestEndpointFromModelExcludesSecret` |
| Secrets round trip and reject wrong keys | `TestEncryptDecryptRoundTrip`, `TestDecryptWithWrongKeyFails` |
| SSRF guard rejects local and private destinations | `TestValidateDestinationURLRejectsLoopbackAndPrivate` |
| Migrations apply from an empty database | `TestMigrateAppliesAllMigrations` |

## 7. Test data and determinism

- Every test that needs a user uses its own identifier, for example
  `user_events_<uuid>`, because containers are not shared and truncation is not
  used.
- Endpoints are seeded through the repository with
  `SecretEncrypted: []byte("encrypted-secret")` and
  `URL: https://example.com/webhook`, so URL validation and DNS never run in
  tests that are about something else.
- Idempotency keys are unique per test unless the test is about collisions.
- No `time.Sleep`. The concurrent ingestion test uses a start channel and
  wait group inside one function, with errors collected on a channel.
- No test depends on the current time except where it asserts ordering with
  distinct timestamps created by the repository.
- Tests that need Docker call the existing helpers, which skip cleanly when
  Docker is unavailable.

## 8. Execution batches and gates

Each batch ends with formatting, vet and a focused test run before the next
batch starts.

```sh
export DOCKER_HOST="unix://$HOME/.colima/default/docker.sock"
export TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock

gofmt -w internal
go vet ./...
go test ./internal/model/... ./internal/errs/... ./internal/sqlerr/... \
  ./internal/config/... ./internal/lib/... ./internal/logger/... -count=1
```

Batch 2:

```sh
go test ./internal/repository/... -count=1
```

Batch 3:

```sh
go test ./internal/service/... -count=1
```

Batch 4:

```sh
go test ./internal/handler/... ./internal/router/... -count=1
```

Batch 5:

```sh
go test ./internal/middleware/... ./internal/database/... \
  ./internal/server/... ./internal/cache/... ./internal/lib/job/... -count=1
```

Final gate:

```sh
go test ./... -count=1
go test ./internal/service/... ./internal/handler/... ./internal/repository/... -race -count=1
go vet ./...
gofmt -l .
git diff --check
```

The race run is limited to the three packages that use concurrency or shared
database state, because a full race run would double an already slow suite.

## 9. Exclusions and known limits

- **Live Clerk verification.** A valid session token needs a real Clerk
  instance, issuer and JWKS. The suite tests the missing and malformed token
  paths, and the context wiring. End to end sign in stays manual.
- **Live Resend delivery.** Sending a real email is an external side effect.
  The suite tests template selection, preview data and the early failure when
  the template is missing.
- **Phase 02b.** Projects and API keys are planned but not built. They get
  their own suite when implemented.
- **`cmd/hookrelay`.** It is wiring only. `go build ./...` covers it.
- **Load testing.** The product mentions k6. That is a separate exercise, not
  part of this suite.
- **OTel exporter behaviour.** Existing tests stay. No exporter integration.

## 10. Definition of done

- `internal/service/phase02_test.go` is deleted and its scenarios live in the
  focused files above.
- Every file listed in section 4 that is marked created exists and contains
  tests.
- Every row in the critical behaviour matrix passes.
- `go test ./...` passes with Docker available, and skips the container tests
  cleanly without it.
- The three concurrency sensitive packages pass with `-race`.
- `go vet ./...`, `gofmt -l .` and `git diff --check` are clean.
- No production behaviour was changed to make a test pass. Any defect found is
  reported with its failing test.
- `test-preferences.json` records Go, testify and the run command.
- A report gives before and after coverage per package, the tests executed,
  any skips, and any bugs found.

## 11. Report format

When the suite is complete, report:

1. Files deleted, created and extended.
2. Before and after coverage per package, from actual runs.
3. The exact commands run and their results.
4. Any test that exposed a real defect, with the failing expectation.
5. Any behaviour that could not be automated, and why.
6. Confirmation that no Phase 02b code or Phase 03 delivery code was added.
