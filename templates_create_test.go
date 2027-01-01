package arara

import "testing"

func TestShouldOmitUnsetLanguage(t *testing.T) {
	fs, c := newFakeServer(t, ok(`{"id":"t1"}`))
	if _, err := c.Templates.Create(bg, &CreateTemplateRequest{Name: "n", Category: "UTILITY", Body: "Oi"}); err != nil {
		t.Fatal(err)
	}
	if value, sent := decodeBody(t, fs.only().Body)["language"]; sent {
		t.Fatalf("language must be omitted so the API applies pt_BR, got %q", value)
	}
}
