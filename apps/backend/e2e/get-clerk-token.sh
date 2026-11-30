#!/usr/bin/env bash
# Mint a short-lived Clerk session JWT for local API smoke testing.
#
# Uses the Clerk Backend API with CLERK_SECRET_KEY (same value as
# COVE_AUTH__SECRET_KEY). Creates a reusable test user if needed, then a
# session + session token. Token lifetime is Clerk's default (~60s), so
# run your smoke test immediately after.
#
# Usage:
#   CLERK_SECRET_KEY=sk_test_... ./e2e/get-clerk-token.sh
#   # or, if .env is loaded:
#   ./e2e/get-clerk-token.sh
set -euo pipefail

BACKEND_DIR="$(cd "$(dirname "$0")/.." && pwd)"
SECRET="${CLERK_SECRET_KEY:-${COVE_AUTH__SECRET_KEY:-}}"
if [[ -z "$SECRET" ]]; then
  # try sourcing the backend .env
  if [[ -f "$BACKEND_DIR/.env" ]]; then
    # shellcheck disable=SC1091
    set -a; source "$BACKEND_DIR/.env"; set +a
    SECRET="${CLERK_SECRET_KEY:-${COVE_AUTH__SECRET_KEY:-${COVE_AUTH_SECRET_KEY:-}}}"
  fi
fi
if [[ -z "$SECRET" ]]; then
  echo "ERROR: set CLERK_SECRET_KEY (or COVE_AUTH__SECRET_KEY)." >&2
  exit 1
fi
# Clerk secret keys start with sk_test_ / sk_live_. A placeholder (e.g. "secret"
# or a hex string) will not work against the Clerk Backend API.
if [[ "$SECRET" != sk_* ]]; then
  echo "ERROR: CLERK secret key must be a real Clerk key (sk_test_... / sk_live_...)." >&2
  echo "       The value in .env looks like a placeholder. Get it from the Clerk dashboard" >&2
  echo "       (API Keys -> Secret keys) and put it in COVE_AUTH__SECRET_KEY." >&2
  exit 1
fi

EMAIL="${CLERK_TEST_EMAIL:-smoke-test@example.com}"
API="https://api.clerk.com/v1"

auth_header="Authorization: Bearer $SECRET"

# 1. Find or create the test user.
USER_ID=$(curl -fsS -G "$API/users" \
  --data-urlencode "email_address=$EMAIL" \
  -H "$auth_header" | jq -r '.[0].id // empty')

if [[ -z "$USER_ID" ]]; then
  echo "creating test user $EMAIL" >&2
  USER=$(curl -sS -X POST "$API/users" \
    -H "$auth_header" -H "Content-Type: application/json" \
    -d "{\"email_address\":[\"$EMAIL\"],\"password\":\"SmokeTest!12345\",\"first_name\":\"Smoke\",\"last_name\":\"Test\"}")
  USER_ID=$(echo "$USER" | jq -r '.id // empty')
  if [[ -z "$USER_ID" ]]; then
    echo "user creation failed: $USER" >&2
    exit 1
  fi
fi
echo "user: $USER_ID" >&2

# 2. Create a session for the user.
SESSION=$(curl -fsS -X POST "$API/sessions" \
  -H "$auth_header" -H "Content-Type: application/json" \
  -d "{\"user_id\":\"$USER_ID\"}")
SESSION_ID=$(echo "$SESSION" | jq -r '.id')
echo "session: $SESSION_ID" >&2

# 3. Mint a session token (default template).
TOKEN_RESP=$(curl -fsS -X POST "$API/sessions/$SESSION_ID/tokens" \
  -H "$auth_header" -H "Content-Type: application/json" \
  -d '{}')
TOKEN=$(echo "$TOKEN_RESP" | jq -r '.jwt')

if [[ -z "$TOKEN" || "$TOKEN" == "null" ]]; then
  echo "ERROR: failed to mint token: $TOKEN_RESP" >&2
  exit 1
fi

# Print only the token to stdout so it can be captured: TOKEN=$(./e2e/get-clerk-token.sh)
echo "$TOKEN"
