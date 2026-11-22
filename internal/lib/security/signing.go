package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

const webhookSignatureVersion = "v1"

// SignWebhook returns the signature header value for a webhook payload. The
// signed content is the unix timestamp, a dot, and the exact request body.
func SignWebhook(secret string, timestamp time.Time, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(strconv.FormatInt(timestamp.Unix(), 10)))
	_, _ = mac.Write([]byte("."))
	_, _ = mac.Write(body)
	return webhookSignatureVersion + "=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhook reports whether signature matches the expected value for the
// given secret, timestamp and body. The comparison is constant time.
func VerifyWebhook(secret string, timestamp time.Time, body []byte, signature string) bool {
	expected := SignWebhook(secret, timestamp, body)
	return hmac.Equal([]byte(expected), []byte(signature))
}
