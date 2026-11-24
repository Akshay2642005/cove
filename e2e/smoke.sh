#!/usr/bin/env bash
# End-to-end smoke test for Cove delivery.
#
# Prerequisites:
#   - Cove running on http://localhost:8080 (task run, or docker compose up)
#   - Mock receiver running on http://localhost:9090 (go run ./mocks/receiver)
#   - A Clerk session token in CLERK_TOKEN (obtain from the frontend or Clerk dashboard)
#   - jq installed
#
# Usage:
#   CLERK_TOKEN=... ./e2e/smoke.sh
set -euo pipefail

BASE="${BASE_URL:-http://localhost:8080}"
RECEIVER="${RECEIVER_URL:-http://localhost:9090}"
CLERK_TOKEN="${CLERK_TOKEN:-}"

if [[ -z "$CLERK_TOKEN" ]]; then
  echo "ERROR: set CLERK_TOKEN to a valid Clerk session JWT." >&2
  echo "       (Create a user in Clerk, sign in via the frontend, copy the session token.)" >&2
  exit 1
fi

auth() { echo "Authorization: Bearer $CLERK_TOKEN"; }

echo "==> healthz"
curl -fsS "$BASE/healthz" && echo

echo "==> create project"
PROJECT=$(curl -fsS -X POST "$BASE/api/v1/projects" \
  -H "$(auth)" -H "Content-Type: application/json" \
  -d '{"name":"smoke-project"}')
echo "$PROJECT" | jq .
PROJECT_ID=$(echo "$PROJECT" | jq -r '.id')

echo "==> create endpoint -> receiver"
ENDPOINT=$(curl -fsS -X POST "$BASE/api/v1/endpoints" \
  -H "$(auth)" -H "X-Cove-Project: $PROJECT_ID" -H "Content-Type: application/json" \
  -d "{\"url\":\"$RECEIVER/?status=200\",\"enabled\":true}")
echo "$ENDPOINT" | jq .
ENDPOINT_ID=$(echo "$ENDPOINT" | jq -r '.id')
SECRET=$(echo "$ENDPOINT" | jq -r '.secret')
echo "endpoint secret (save for verification): $SECRET"

echo "==> create project API key"
APIKEY=$(curl -fsS -X POST "$BASE/api/v1/api-keys" \
  -H "$(auth)" -H "X-Cove-Project: $PROJECT_ID" -H "Content-Type: application/json" \
  -d '{"name":"smoke-key"}')
echo "$APIKEY" | jq .
API_KEY=$(echo "$APIKEY" | jq -r '.key // .plaintext // .secret // empty')
if [[ -z "$API_KEY" ]]; then
  echo "NOTE: plaintext key not in response; check handler field name." >&2
fi

echo "==> ingest event (idempotent)"
EVENT=$(curl -fsS -X POST "$BASE/api/v1/events" \
  -H "Authorization: Bearer $API_KEY" -H "Content-Type: application/json" \
  -H "Idempotency-Key: smoke-001" \
  -d '{"type":"order.created","data":{"order_id":"smoke-1","amount":42}}')
echo "$EVENT" | jq .
EVENT_ID=$(echo "$EVENT" | jq -r '.id')

echo "==> wait for delivery"
sleep 3

echo "==> list deliveries"
curl -fsS "$BASE/api/v1/deliveries" \
  -H "$(auth)" -H "X-Cove-Project: $PROJECT_ID" | jq .

echo "==> done. Verify receiver logged X-Cove-Signature and use docs/signing.md to verify HMAC."
