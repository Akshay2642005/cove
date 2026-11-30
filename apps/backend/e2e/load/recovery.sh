#!/usr/bin/env bash
set -euo pipefail

: "${BASE_URL:?BASE_URL is required}"
: "${CLERK_TOKEN:?CLERK_TOKEN is required}"
: "${PROJECT_ID:?PROJECT_ID is required}"
: "${API_KEY:?API_KEY is required}"

REPO_ROOT="${REPO_ROOT:-$(cd "$(dirname "$0")/../../.." && pwd)}"
BACKEND_DIR="$REPO_ROOT/apps/backend"
COMPOSE=(docker compose -f "$REPO_ROOT/compose.yaml" -f "$BACKEND_DIR/e2e/docker-compose.test.yml")
NETWORK="${DOCKER_NETWORK:-cove_default}"
K6_IMAGE="${K6_IMAGE:-grafana/k6:2.4.0}"
DURATION="${DURATION:-30s}"
PAUSE="${PAUSE:-10s}"

echo "Starting ingestion load for ${DURATION}"
docker run --rm --network "$NETWORK" \
  -v "$BACKEND_DIR/e2e/load:/scripts" \
  -w /scripts \
  -e "BASE_URL=$BASE_URL" \
  -e "CLERK_TOKEN=$CLERK_TOKEN" \
  -e "PROJECT_ID=$PROJECT_ID" \
  -e "API_KEY=$API_KEY" \
  -e "VUS=${VUS_INGESTION:-20}" \
  -e "DURATION=$DURATION" \
  "$K6_IMAGE" run /scripts/ingestion.js &
K6_PID=$!

sleep "$PAUSE"
echo "Stopping Redis to simulate an outage"
"${COMPOSE[@]}" stop redis || true
sleep "$PAUSE"
echo "Starting Redis again"
"${COMPOSE[@]}" start redis || true

wait "$K6_PID"
echo "Recovery scenario finished. Check outbox drain and delivery status manually or via the read scenario."
