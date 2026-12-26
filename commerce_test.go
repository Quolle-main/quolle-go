package quolle

import (
	"context"
	"testing"
)

func TestPurchases(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"purchase":{"orderId":"1001","amount":15000,"attributedBy":"code"},"duplicate":false,"data":[{"orderId":"1001"}],"has_more":true}`)
	defer done()
	ctx := context.Background()
	r, err := c.Purchases.Report(ctx, PurchaseParams{OrderID: "1001", Email: "ada@acme.com", Amount: 15000, Currency: "NGN", Code: "XMAS-7KQ2MP4D"})
	if err != nil || r.Duplicate || r.Purchase.Amount != 15000 || *r.Purchase.AttributedBy != "code" {
		t.Fatalf("report: %+v %v", r, err)
	}
	page, _ := c.Purchases.List(ctx, ListPurchasesParams{CampaignID: "bc_1", CursorParams: CursorParams{Limit: 10}})
	check(t, page.HasMore, true)
	check(t, page.Data[0].OrderID, "1001")
	_, _ = c.Purchases.Get(ctx, "order #7")
	_, _ = c.Purchases.Refund(ctx, "1001")
	check(t, lines(*seen), []string{
		"POST /v1/purchases",
		"GET /v1/purchases?campaignId=bc_1&limit=10",
		"GET /v1/purchases/order #7", // the recorder shows the decoded path; # arriving intact means it was escaped
		"POST /v1/purchases/1001/refund",
	})
	check(t, (*seen)[0].body, map[string]any{"orderId": "1001", "email": "ada@acme.com", "amount": float64(15000), "currency": "NGN", "code": "XMAS-7KQ2MP4D"})
}

func TestOffers(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"offer":{"id":"of_1","codes":{"total":4,"assigned":1,"redeemed":1,"available":3}},"data":[{"id":"of_1"}],"has_more":false,"upload":{"added":2,"duplicates":0,"invalid":[]},"code":{"code":"XMAS-7KQ2MP4D","valid":true,"reason":null}}`)
	defer done()
	ctx := context.Background()
	_, _ = c.Offers.Create(ctx, CreateOfferParams{Name: "Xmas", Kind: OfferGenerated, Prefix: "XMAS"})
	list, _ := c.Offers.List(ctx, true)
	check(t, list[0].ID, "of_1")
	o, _ := c.Offers.Get(ctx, "of_1")
	check(t, *o.Codes.Available, 3)
	yes := true
	_, _ = c.Offers.Update(ctx, "of_1", UpdateOfferParams{Archived: &yes, Clear: []string{"expiresAt"}})
	up, _ := c.Offers.UploadCodes(ctx, "of_1", []string{"A1B2C3", "D4E5F6"})
	check(t, up.Upload.Added, 2)
	_, _ = c.Offers.ListCodes(ctx, "of_1", ListOfferCodesParams{Status: "available", CursorParams: CursorParams{Limit: 100}})
	chk, _ := c.Offers.CheckCode(ctx, " xmas-7kq2mp4d ")
	check(t, chk.Valid, true)
	_, _ = c.Offers.RedeemCode(ctx, "XMAS-7KQ2MP4D", "1001")
	_, _ = c.Campaigns.Create(ctx, CreateCampaignParams{CampaignParams: CampaignParams{ListID: "l1", From: "a@acme.com", Subject: "Gift", HTML: "{{offerCode}}", OfferID: "of_1"}})
	_, _ = c.Campaigns.CreateDraft(ctx, DraftParams{OfferID: "of_1"})
	check(t, lines(*seen), []string{
		"POST /v1/offers",
		"GET /v1/offers?includeArchived=true",
		"GET /v1/offers/of_1",
		"PATCH /v1/offers/of_1",
		"POST /v1/offers/of_1/codes",
		"GET /v1/offers/of_1/codes?limit=100&status=available",
		"GET /v1/offers/codes/xmas-7kq2mp4d",
		"POST /v1/offers/codes/XMAS-7KQ2MP4D/redeem",
		"POST /v1/broadcasts",
		"POST /v1/broadcasts/drafts",
	})
	check(t, (*seen)[0].body, map[string]any{"name": "Xmas", "kind": "generated", "prefix": "XMAS"})
	check(t, (*seen)[3].body, map[string]any{"archived": true, "expiresAt": nil})
	check(t, (*seen)[4].body, map[string]any{"codes": []any{"A1B2C3", "D4E5F6"}})
	check(t, (*seen)[7].body, map[string]any{"orderId": "1001"})
	check(t, (*seen)[8].body["offerId"], "of_1")
	check(t, (*seen)[9].body, map[string]any{"offerId": "of_1"})
}
