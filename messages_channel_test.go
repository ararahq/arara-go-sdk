package arara

import "testing"

func TestShouldSendEmailAndDecodeChannelFields(t *testing.T) {
	fs, c := newFakeServer(t, ok(`{"id":"ara_msg_x","status":"WAITING_LIMIT","channel":"EMAIL","providerErrorCode":"470","times":{"createdAt":"2026-01-01T00:00:00Z","sentAt":null}}`))
	msg, err := c.Messages.Send(bg, &SendMessageRequest{Receiver: "someone@example.com", Channel: "email", Subject: "s", HTML: "<p>x</p>", ReplyToEmail: "reply@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	body := decodeBody(t, fs.only().Body)
	for key, want := range map[string]string{"channel": "email", "subject": "s", "html": "<p>x</p>", "replyToEmail": "reply@example.com"} {
		if body[key] != want {
			t.Fatalf("%s = %v", key, body[key])
		}
	}
	if msg.Channel != "EMAIL" || deref(msg.ProviderErrorCode) != "470" || msg.Times == nil || deref(msg.Times.CreatedAt) == "" || msg.Times.SentAt != nil {
		t.Fatalf("unexpected response %+v", msg)
	}
}

func TestShouldSendBatchFromChosenNumber(t *testing.T) {
	fs, c := newFakeServer(t, ok(`{}`))
	_, err := c.Messages.SendBatch(bg, &BatchMessageRequest{TemplateName: "t", Sender: "+5500000000000", Messages: []BatchMessageItem{{Receiver: "+5500000000001"}}})
	if err != nil || decodeBody(t, fs.only().Body)["sender"] != "+5500000000000" {
		t.Fatalf("sender not sent: %v", err)
	}
}
