# Webhook signing

Cove signs every delivery so the receiver can verify that it came from Cove and
that the body was not tampered with.

## Headers

Every delivery carries these headers:

| Header | Value |
|---|---|
| `X-Cove-Event` | Event UUID |
| `X-Cove-Delivery` | Delivery UUID (use as the idempotency key) |
| `X-Cove-Timestamp` | Unix timestamp (seconds) of the attempt |
| `X-Cove-Signature` | `v1=<hex>` |
| `Content-Type` | `application/json` |
| `User-Agent` | configured user agent (default `Cove-Webhooks/1.0`) |

## Signature

```
X-Cove-Signature: v1=<hex-encoded HMAC-SHA256>
```

The signed input is the timestamp, a dot, and the exact raw request body:

```
signed_input = "<unix-timestamp>.<raw-body>"
signature    = hex(HMAC-SHA256(endpoint_secret, signed_input))
```

## Verifying (Go)

```go
package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

const tolerance = 5 * time.Minute

func verifyWebhook(r *http.Request, secret string) error {
	timestampHeader := r.Header.Get("X-Cove-Timestamp")
	signatureHeader := r.Header.Get("X-Cove-Signature")

	ts, err := strconv.ParseInt(timestampHeader, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp: %w", err)
	}
	attempted := time.Unix(ts, 0)
	if time.Since(attempted).Abs() > tolerance {
		return fmt.Errorf("timestamp outside tolerance")
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	expected := sign(secret, attempted, body)
	if !hmac.Equal([]byte(expected), []byte(signatureHeader)) {
		return fmt.Errorf("signature mismatch")
	}
	return nil
}

func sign(secret string, timestamp time.Time, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(timestamp.Unix(), 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return "v1=" + hex.EncodeToString(mac.Sum(nil))
}
```

Always use constant-time comparison (`hmac.Equal`). Reject requests whose
timestamp is more than five minutes old. Deduplicate deliveries by
`X-Cove-Delivery` so a retried delivery is not processed twice.

## Secret rotation

Signing secrets are stored encrypted at rest (AES-256-GCM). Rotating an
endpoint's secret invalidates the old secret immediately: deliveries signed
with the previous secret will no longer verify. Plan rotation during a window
where in-flight deliveries can be retried under the new secret.
