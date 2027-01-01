package arara

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

// Headers of an outgoing webhook delivery.
const (
	WebhookSignatureHeader = "X-Arara-Signature"
	WebhookTimestampHeader = "X-Arara-Timestamp"
	// WebhookDeliveryIDHeader is the same across retries of one delivery: deduplicate on it.
	WebhookDeliveryIDHeader = "X-Arara-Delivery-Id"
)

// DefaultWebhookTolerance is how old a delivery may be before VerifyWebhookSignature refuses it.
const DefaultWebhookTolerance = 5 * time.Minute

// VerifyWebhookSignature reports whether a delivery was signed with your webhook secret (the whole
// "whsec_..." string) and is recent. Pass the X-Arara-Timestamp and X-Arara-Signature headers and
// the raw request body, before parsing it. A tolerance of zero or less uses DefaultWebhookTolerance.
func VerifyWebhookSignature(secret, timestamp, signature string, body []byte, tolerance time.Duration) bool {
	if secret == "" {
		return false
	}
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	if tolerance <= 0 {
		tolerance = DefaultWebhookTolerance
	}
	if time.Since(time.Unix(seconds, 0)).Abs() > tolerance {
		return false
	}
	return hmac.Equal([]byte(signWebhook(secret, timestamp, body)), []byte(signature))
}

func signWebhook(secret, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}
