package arara

import (
	"net/http"
	"testing"
)

func TestShouldNotRetryWhenWaitingIsPointless(t *testing.T) {
	cases := map[string]fakeResponse{
		"long retry after": {status: 429, body: `{"error":{"code":"SEND_RATE_LIMITED","message":"x","details":{}}}`, headers: map[string]string{"Retry-After": "3600"}},
		"frequency":        {status: 429, body: `{"error":{"code":"MARKETING_FREQUENCY_EXCEEDED","message":"x","details":{}}}`},
		"messaging limit":  {status: 429, body: `{"error":{"code":"MESSAGING_LIMIT_REACHED","message":"x","details":{}}}`},
	}
	for name, response := range cases {
		t.Run(name, func(t *testing.T) {
			fs, c := newFakeServer(t, response, ok(`{}`))
			_, err := c.Messages.Send(bg, &SendMessageRequest{Receiver: "+5500000000000", Body: "hi"})
			if err == nil || len(fs.requests) != 1 {
				t.Fatalf("expected a single failed attempt, got %d attempts, err %v", len(fs.requests), err)
			}
		})
	}
}

func TestShouldRetryShortRateLimit(t *testing.T) {
	fs, c := newFakeServer(t, fakeResponse{status: http.StatusTooManyRequests, body: `{}`, headers: map[string]string{"Retry-After": "0"}}, ok(`{}`))
	if _, err := c.Messages.Send(bg, &SendMessageRequest{Receiver: "+5500000000000", Body: "hi"}); err != nil || len(fs.requests) != 2 {
		t.Fatalf("expected a retry, got %d attempts, err %v", len(fs.requests), err)
	}
}
