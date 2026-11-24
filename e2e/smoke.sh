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
RECEIVER="${RECEIVER_URL:-}"

if [[ -z "$RECEIVER" ]]; then
  echo "ERROR: RECEIVER_URL must be a PUBLIC URL (Cove rejects localhost/private IPs for SSRF safety)." >&2
  echo "       Options:" >&2
  echo "         - webhook.site: RECEIVER_URL=https://webhook.site/<your-uuid>" >&2
  echo "         - cloudflared tunnel: cloudflared tunnel --url http://localhost:9090" >&2
  echo "           then RECEIVER_URL=https://<random>.trycloudflare.com" >&2
  echo "       The local receiver (go run ./mocks/receiver) can still run behind the tunnel." >&2
  exit 1
fi
CLERK_TOKEN="${CLERK_TOKEN:-}"

if [[ -z "$CLERK_TOKEN" ]]; then
  # Try to mint one automatically from the Clerk Backend API.
  SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  if CLERK_TOKEN="$("$SCRIPT_DIR/get-clerk-token.sh" 2>/dev/null)"; then
    export CLERK_TOKEN
    echo "minted Clerk token automatically" >&2
  else
    echo "ERROR: set CLERK_TOKEN, or set CLERK_SECRET_KEY / COVE_AUTH__SECRET_KEY to mint one." >&2
    echo "       Run ./e2e/get-clerk-token.sh manually for details." >&2
    exit 1
  fi
fi

auth() { echo "Authorization: Bearer $CLERK_TOKEN"; }

echo "==> healthz"
curl -fsS "$BASE/healthz" && echo

echo "==> create project"
PROJECT=$(curl -fsS -X POST "$BASE/api/v1/projects" \
  -H "$(auth)" -H "Content-Type: application/json" \
  -d "{\"name\":\"smoke-project-$(date +%s)\"}")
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

echo "==> subscribe endpoint to order.created"
curl -fsS -X PUT "$BASE/api/v1/endpoints/$ENDPOINT_ID/subscriptions" \
  -H "$(auth)" -H "X-Cove-Project: $PROJECT_ID" -H "Content-Type: application/json" \
  -d '{"event_types":["order.created"]}' | jq .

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
