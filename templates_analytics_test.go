package arara

import "testing"

const analyticsList = `[{"templateName":"a","period":"7d","sent":3,"delivered":2,"read":1,"failed":0,"deliveryRate":"66.7%","readRate":"50.0%"}]`

func TestShouldDecodeAnalyticsList(t *testing.T) {
	fs, c := newFakeServer(t, ok(analyticsList), ok(analyticsList))
	list, err := c.Templates.ListAnalytics(bg, "7d")
	if err != nil || len(list) != 1 || list[0].Sent != 3 || list[0].ReadRate != "50.0%" {
		t.Fatalf("unexpected %+v %v", list, err)
	}
	legacy, err := c.Templates.Analytics(bg, "7d")
	if err != nil || len(legacy["data"].([]any)) != 1 {
		t.Fatalf("unexpected %+v %v", legacy, err)
	}
	expectRoute(t, fs.requests[0], "GET", "/v1/templates/analytics")
}
