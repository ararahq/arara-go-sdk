package arara

import "testing"

func TestShouldDecodeCampaignFields(t *testing.T) {
	_, c := newFakeServer(t,
		ok(`{"content":[{"failedCount":2,"scheduledAt":"2026-01-01T00:00:00Z","senderNumber":"+5500000000000"}]}`),
		ok(`{"failedCount":2,"blockReasons":[{"motivo":"opt-out","quantidade":4}]}`),
		ok(`{"markets":[{"market":"BR","count":1,"unitPrice":0.5,"metaCostUnit":0.3,"subtotal":0.5}],"messagingLimit":null}`))
	list, err := c.Campaigns.List(bg, CampaignListParams{})
	if err != nil || list.Content[0].FailedCount != 2 || deref(list.Content[0].SenderNumber) == "" || deref(list.Content[0].ScheduledAt) == "" {
		t.Fatalf("unexpected list %+v %v", list, err)
	}
	detail, err := c.Campaigns.Get(bg, "id")
	if err != nil || detail.FailedCount != 2 || detail.BlockReasons[0].Count != 4 {
		t.Fatalf("unexpected detail %+v %v", detail, err)
	}
	estimate, err := c.Campaigns.Estimate(bg, "t", 1)
	if err != nil || estimate.Markets[0].Market != "BR" {
		t.Fatalf("unexpected estimate %+v %v", estimate, err)
	}
}

func TestShouldDecodeNumberTemplateAndWalletFields(t *testing.T) {
	fs, c := newFakeServer(t,
		ok(`{"numbers":[{"deliveredLast30d":5,"provisionedByArara":true,"wabaId":"w","isCoexistence":false,"paidThroughAt":"2026-01-01T00:00:00Z"}],"slot":{"included":1}}`),
		ok(`{"wabaId":"w","numbers":[{"id":"n","phoneNumber":"+5500000000000","label":"Main","isDefault":true}]}`),
		ok(`{"content":[{"hasReceipt":true,"fxRate":5.1}]}`),
		ok(`{"id":"t1","providerStatus":"PENDING","category":"UTILITY"}`))
	numbers, err := c.Numbers.List(bg)
	if err != nil || numbers.Numbers[0].DeliveredLast30d != 5 || !numbers.Numbers[0].ProvisionedByArara || deref(numbers.Numbers[0].WabaID) != "w" || numbers.Slot.Included != 1 {
		t.Fatalf("unexpected numbers %+v %v", numbers, err)
	}
	tpl, err := c.Templates.Get(bg, "id")
	if err != nil || deref(tpl.WabaID) != "w" || tpl.Numbers[0].Label != "Main" {
		t.Fatalf("unexpected template %+v %v", tpl, err)
	}
	wallet, err := c.Wallet.Transactions(bg, 0, 10)
	if err != nil || !wallet.Content[0].HasReceipt || *wallet.Content[0].FxRate != 5.1 {
		t.Fatalf("unexpected wallet %+v %v", wallet, err)
	}
	created, err := c.Templates.Create(bg, &CreateTemplateRequest{Name: "n", NumberID: "num",
		Buttons:       []TemplateButton{{Type: "FLOW", Text: "Open", FlowID: "f"}},
		CarouselCards: []TemplateCarouselCard{{MediaURL: "https://example.com/a.png", Body: "b"}}})
	if err != nil || created.ProviderStatus != "PENDING" {
		t.Fatalf("unexpected create %+v %v", created, err)
	}
	body := decodeBody(t, fs.requests[3].Body)
	if body["numberId"] != "num" || len(body["carouselCards"].([]any)) != 1 || body["buttons"].([]any)[0].(map[string]any)["flowId"] != "f" {
		t.Fatalf("unexpected body %s", fs.requests[3].Body)
	}
}
