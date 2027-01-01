package arara

import (
	"errors"
	"net/http"
	"testing"
)

func TestShouldReadEveryErrorBodyShape(t *testing.T) {
	cases := []struct {
		name, body, code, message string
		status                    int
	}{
		{"string error", `{"error":"Conversation window closed"}`, "UNKNOWN_ERROR", "Conversation window closed", http.StatusBadRequest},
		{"bare code", `{"error":"invalid_id"}`, "invalid_id", "invalid_id", http.StatusBadRequest},
		{"code and message", `{"error":"configure_webhook_first","message":"Configure it"}`, "configure_webhook_first", "Configure it", http.StatusBadRequest},
		{"auth filter", `{"timestamp":"2026-01-01T00:00:00+00:00","status":403,"error":"Forbidden","path":"/v1/x"}`, "FORBIDDEN", "request failed with status 403", http.StatusForbidden},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, c := newFakeServer(t, fakeResponse{status: tc.status, body: tc.body})
			_, err := c.Messages.Get(bg, "m1")
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Code != tc.code || apiErr.Message != tc.message {
				t.Fatalf("unexpected error %+v", apiErr)
			}
		})
	}
}
