package arara

import "testing"

func TestShouldClearEmailAndTags(t *testing.T) {
	fs, c := newFakeServer(t, ok(`{}`), ok(`{}`))
	if _, err := c.Contacts.Update(bg, "+5500000000000", &ContactPatchRequest{ClearEmail: true, ClearTags: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Contacts.Update(bg, "+5500000000000", &ContactPatchRequest{Name: "Ana", Tags: []string{}}); err != nil {
		t.Fatal(err)
	}
	cleared := decodeBody(t, fs.requests[0].Body)
	if cleared["email"] != "" || len(cleared["tags"].([]any)) != 0 {
		t.Fatalf("unexpected body %s", fs.requests[0].Body)
	}
	if string(fs.requests[1].Body) != `{"name":"Ana"}` {
		t.Fatalf("an unset field must stay untouched, got %s", fs.requests[1].Body)
	}
}
