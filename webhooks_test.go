package arara

import (
	"strconv"
	"testing"
	"time"
)

const (
	vectorSecret    = "whsec_test_0123456789abcdefghijklmnopqrstuvwxyzABCDE"
	vectorTimestamp = "1767225600"
	vectorBody      = `{"event":"webhook.test","apiVersion":"2026-05-13","data":{"test":true},"timestamp":"2026-01-01T00:00:00Z","organizationId":"00000000-0000-0000-0000-000000000001"}`
	vectorSignature = "sha256=a3a88f2af4a4be4858ab9f1adde72cbbfd69bc5adfe10615eef32cb475dc5589"
)

func TestShouldVerifyWebhookSignature(t *testing.T) {
	const noExpiry = 100 * 365 * 24 * time.Hour
	if !VerifyWebhookSignature(vectorSecret, vectorTimestamp, vectorSignature, []byte(vectorBody), noExpiry) {
		t.Fatal("the reference signature must verify")
	}
	for name, ok := range map[string]bool{
		"tampered body": VerifyWebhookSignature(vectorSecret, vectorTimestamp, vectorSignature, []byte(vectorBody+" "), noExpiry),
		"wrong secret":  VerifyWebhookSignature("whsec_other", vectorTimestamp, vectorSignature, []byte(vectorBody), noExpiry),
		"empty secret":  VerifyWebhookSignature("", vectorTimestamp, vectorSignature, []byte(vectorBody), noExpiry),
		"bad timestamp": VerifyWebhookSignature(vectorSecret, "x", vectorSignature, []byte(vectorBody), noExpiry),
		"stale":         VerifyWebhookSignature(vectorSecret, vectorTimestamp, vectorSignature, []byte(vectorBody), 0),
	} {
		if ok {
			t.Fatalf("%s must not verify", name)
		}
	}
}

func TestShouldAcceptFreshWebhook(t *testing.T) {
	now := strconv.FormatInt(time.Now().Unix(), 10)
	signature := signWebhook(vectorSecret, now, []byte(vectorBody))
	if !VerifyWebhookSignature(vectorSecret, now, signature, []byte(vectorBody), 0) {
		t.Fatal("a fresh delivery must verify with the default tolerance")
	}
}
