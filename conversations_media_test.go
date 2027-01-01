package arara

import "testing"

func TestShouldReplyWithMedia(t *testing.T) {
	fs, c := newFakeServer(t, ok(`{}`))
	if _, err := c.Conversations.Reply(bg, &ConversationReplyRequest{ConversationID: "c1", MediaURL: "https://example.com/a.png"}); err != nil {
		t.Fatal(err)
	}
	body := decodeBody(t, fs.only().Body)
	if _, sent := body["body"]; sent || body["mediaUrl"] != "https://example.com/a.png" {
		t.Fatalf("unexpected body %v", body)
	}
}
