#!/usr/bin/env bash
# Fully automated Cove load test runner.
#
# Starts the complete local stack (Postgres, Redis, Cove, and the mock
# receiver), waits for health, creates the project, endpoint, subscription,
# and API key, runs every k6 scenario, and tears the stack down again.
#
# Usage:
#   ./e2e/run-load-tests.sh
#
# Useful overrides:
#   KEEP_STACK=true            leave the stack running after the tests
#   RUN_RECOVERY=false         skip the Redis outage recovery scenario
#   VUS_INGESTION=20          ingestion virtual users
#   VUS_READ=10               read API virtual users
#   VUS_DELIVERY=5            delivery pipeline virtual users
#   DURATION=5m               scenario duration
set -euo pipefail

BACKEND_DIR="$(cd "$(dirname "$0")/.." && pwd)"
REPO_ROOT="$(cd "$BACKEND_DIR/../.." && pwd)"
LOAD_DIR="$BACKEND_DIR/e2e/load"
REPORT_DIR="$LOAD_DIR/reports"
COMPOSE=(docker compose -f "$REPO_ROOT/compose.yaml" -f "$BACKEND_DIR/e2e/docker-compose.test.yml")
NETWORK="${DOCKER_NETWORK:-cove_default}"
K6_IMAGE="${K6_IMAGE:-grafana/k6:2.4.0}"
VUS_INGESTION="${VUS_INGESTION:-20}"
VUS_READ="${VUS_READ:-10}"
VUS_DELIVERY="${VUS_DELIVERY:-5}"
DURATION="${DURATION:-5m}"
RUN_RECOVERY="${RUN_RECOVERY:-true}"
KEEP_STACK="${KEEP_STACK:-false}"
K6_BASE_URL="${K6_BASE_URL:-http://server:8080}"
HOST_BASE_URL="${HOST_BASE_URL:-http://localhost:8080}"

STARTED_STACK=0
cleanup() {
  if [[ "$STARTED_STACK" == "1" && "$KEEP_STACK" != "true" ]]; then
    echo "Tearing down the test stack"
    "${COMPOSE[@]}" down -v >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

# Load local configuration, including the Clerk secret key.
if [[ -f "$BACKEND_DIR/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$BACKEND_DIR/.env"
  set +a
fi

export COVE_PRIMARY__ENV="${COVE_PRIMARY__ENV:-local}"
export COVE_DATABASE__HOST=postgres
export COVE_DATABASE__USER=postgres
export COVE_DATABASE__PASSWORD=postgres
export COVE_DATABASE__NAME=cove
export COVE_DATABASE__AUTO_MIGRATE=true
export COVE_REDIS__ADDRESS=redis:6379
export COVE_REDIS__PASSWORD="${COVE_REDIS__PASSWORD:-}"
export COVE_SERVER__PORT=8080
export COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS="${COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS:-172.16.0.0/12}"

mkdir -p "$REPORT_DIR"

echo "Starting the complete Cove test stack"
"${COMPOSE[@]}" up -d --build
STARTED_STACK=1

echo "Waiting for Cove to become healthy"
for attempt in $(seq 1 120); do
  if curl -fsS "$HOST_BASE_URL/healthz" >/dev/null 2>&1; then
    echo "Cove is healthy"
    break
  fi
  if [[ "$attempt" == "120" ]]; then
    echo "Cove did not become healthy in time" >&2
    "${COMPOSE[@]}" logs server >&2 || true
    exit 1
  fi
  sleep 1
done

echo "Waiting for the mock receiver"
for attempt in $(seq 1 60); do
  if curl -fsS "http://localhost:9090/" >/dev/null 2>&1; then
    echo "Receiver is ready"
    break
  fi
  if [[ "$attempt" == "60" ]]; then
    echo "Mock receiver did not become ready in time" >&2
    exit 1
  fi
  sleep 1
done

echo "Minting a Clerk test token"
TOKEN="$("$BACKEND_DIR/e2e/get-clerk-token.sh")"

echo "Creating load test project"
PROJECT_RESPONSE="$(curl -fsS -X POST "$HOST_BASE_URL/api/v1/projects" \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"name":"load-test-'"$(date +%s)"'"}')"
PROJECT_ID="$(printf '%s' "$PROJECT_RESPONSE" | jq -r '.id')"

echo "Creating webhook endpoint"
ENDPOINT_RESPONSE="$(curl -fsS -X POST "$HOST_BASE_URL/api/v1/endpoints" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Cove-Project: $PROJECT_ID" \
  -H 'Content-Type: application/json' \
  -d '{"url":"http://receiver:9090/?status=200"}')"
ENDPOINT_ID="$(printf '%s' "$ENDPOINT_RESPONSE" | jq -r '.id')"

echo "Subscribing endpoint to order.created"
curl -fsS -X PUT "$HOST_BASE_URL/api/v1/endpoints/$ENDPOINT_ID/subscriptions" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Cove-Project: $PROJECT_ID" \
  -H 'Content-Type: application/json' \
  -d '{"event_types":["order.created"]}' >/dev/null

echo "Creating project API key"
API_KEY_RESPONSE="$(curl -fsS -X POST "$HOST_BASE_URL/api/v1/api-keys" \
  -H "Authorization: Bearer $TOKEN" \
  -H "X-Cove-Project: $PROJECT_ID" \
  -H 'Content-Type: application/json' \
  -d '{"name":"load-test-key"}')"
API_KEY="$(printf '%s' "$API_KEY_RESPONSE" | jq -r '.key')"

export CLERK_TOKEN="$TOKEN"
export PROJECT_ID
export API_KEY

run_k6() {
  local script="$1"
  local vus="$2"
  local duration="$3"
  docker run --rm --network "$NETWORK" \
    -v "$LOAD_DIR:/scripts" \
    -w /scripts \
    -e "BASE_URL=$K6_BASE_URL" \
    -e "CLERK_TOKEN=$CLERK_TOKEN" \
    -e "PROJECT_ID=$PROJECT_ID" \
    -e "API_KEY=$API_KEY" \
    -e "VUS=$vus" \
    -e "DURATION=$duration" \
    "$K6_IMAGE" run "/scripts/$script"
}

echo "Running ingestion scenario"
run_k6 ingestion.js "$VUS_INGESTION" "$DURATION"

echo "Running read API scenario"
run_k6 read.js "$VUS_READ" "$DURATION"

echo "Running delivery pipeline scenario"
run_k6 delivery.js "$VUS_DELIVERY" "$DURATION"

if [[ "$RUN_RECOVERY" == "true" ]]; then
  echo "Running recovery scenario"
  REPO_ROOT="$REPO_ROOT" \
  BASE_URL="$K6_BASE_URL" \
  DOCKER_NETWORK="$NETWORK" \
  CLERK_TOKEN="$CLERK_TOKEN" \
  PROJECT_ID="$PROJECT_ID" \
  API_KEY="$API_KEY" \
  DURATION="$DURATION" \
  bash "$LOAD_DIR/recovery.sh"
fi

echo "Load test run complete. Reports are in $REPORT_DIR"
