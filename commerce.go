package quolle

import (
	"context"
	"strings"
)

// Purchases and coupon offers: what campaigns earned.

// ── Purchases ────────────────────────────────────────────────────────────────

// Purchases tells Quolle about orders (client.Purchases). Each is credited to
// the campaign whose coupon code was used, else the last campaign the buyer
// clicked in the 7 days before buying.
type Purchases struct{ client *Client }

// PurchaseParams is a paid order.
type PurchaseParams struct {
	// OrderID is your order number. Reporting it again records nothing new.
	OrderID string `json:"orderId"`
	// Email is the buyer. Or set ContactID.
	Email     string `json:"email,omitempty"`
	ContactID string `json:"contactId,omitempty"`
	// Amount is the total paid in major units: 15000.5 is ₦15,000.50.
	Amount float64 `json:"amount"`
	// Currency is three letters. Empty means NGN.
	Currency string `json:"currency,omitempty"`
	// Code is the coupon code used, if any. A Quolle offer code is marked redeemed.
	Code string `json:"code,omitempty"`
	// OccurredAt is ISO 8601: when it was paid. Empty means now.
	OccurredAt string         `json:"occurredAt,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Purchase is a recorded order.
type Purchase struct {
	ID        string  `json:"id"`
	OrderID   string  `json:"orderId"`
	Email     string  `json:"email"`
	ContactID *string `json:"contactId"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	// Source is how it arrived: "api", "snippet", "shopify" or "woocommerce".
	Source     string  `json:"source"`
	OccurredAt string  `json:"occurredAt"`
	RefundedAt *string `json:"refundedAt"`
	CouponCode *string `json:"couponCode"`
	// CampaignID is the campaign credited, if any.
	CampaignID *string `json:"campaignId"`
	// AttributedBy is "code" (its coupon was used) or "click" (last campaign
	// clicked within 7 days), or nil.
	AttributedBy *string        `json:"attributedBy"`
	ClickedAt    *string        `json:"clickedAt"`
	Metadata     map[string]any `json:"metadata"`
	CreatedAt    string         `json:"createdAt"`
}

// RecordedPurchase is the answer to Report.
type RecordedPurchase struct {
	Purchase Purchase `json:"purchase"`
	// Duplicate is true when the order was already recorded; nothing changed.
	Duplicate bool `json:"duplicate"`
}

// ListPurchasesParams filters and pages Purchases.List. All optional.
type ListPurchasesParams struct {
	CampaignID string
	Email      string
	CursorParams
}

// PurchasePage is one page of purchases, newest first.
type PurchasePage struct {
	Data    []Purchase `json:"data"`
	HasMore bool       `json:"has_more"`
}

// CampaignRevenue is what a campaign earned (Campaign.Revenue).
type CampaignRevenue struct {
	Purchases int `json:"purchases"`
	Buyers    int `json:"buyers"`
	// Revenue is per currency, refunds left out.
	Revenue []struct {
		Currency string  `json:"currency"`
		Amount   float64 `json:"amount"`
	} `json:"revenue"`
	ByCode   int `json:"byCode"`
	ByClick  int `json:"byClick"`
	Refunded int `json:"refunded"`
	// ConversionRate is buyers as a share of delivered, one decimal.
	ConversionRate float64 `json:"conversionRate"`
	WindowDays     int     `json:"windowDays"`
}

// Report records a paid order. Safe to retry: the same OrderID is recorded
// once, and a repeat answers Duplicate true.
func (p *Purchases) Report(ctx context.Context, params PurchaseParams) (*RecordedPurchase, error) {
	var out RecordedPurchase
	if err := p.client.do(ctx, "POST", "/v1/purchases", params, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns purchases, newest first.
func (p *Purchases) List(ctx context.Context, params ListPurchasesParams) (*PurchasePage, error) {
	q := params.CursorParams.values()
	if params.CampaignID != "" {
		q.Set("campaignId", params.CampaignID)
	}
	if params.Email != "" {
		q.Set("email", params.Email)
	}
	var out PurchasePage
	if err := p.client.do(ctx, "GET", withQuery("/v1/purchases", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (p *Purchases) one(ctx context.Context, method, path string) (*Purchase, error) {
	var out struct {
		Purchase Purchase `json:"purchase"`
	}
	if err := p.client.do(ctx, method, path, nil, nil, &out); err != nil {
		return nil, err
	}
	return &out.Purchase, nil
}

// Get returns one purchase by your order id.
func (p *Purchases) Get(ctx context.Context, orderID string) (*Purchase, error) {
	return p.one(ctx, "GET", "/v1/purchases/"+esc(orderID))
}

// Refund marks a purchase refunded: it stops counting toward revenue and the
// buyer's purchase count.
func (p *Purchases) Refund(ctx context.Context, orderID string) (*Purchase, error) {
	return p.one(ctx, "POST", "/v1/purchases/"+esc(orderID)+"/refund")
}

// ── Offers ───────────────────────────────────────────────────────────────────

// Offers manages coupon offers (client.Offers). Set an offer's ID on a
// campaign (CampaignParams.OfferID) and each recipient gets their own code,
// shown where the message has {{offerCode}}.
type Offers struct{ client *Client }

// Offer kinds: OfferGenerated makes a unique code per recipient;
// OfferUploaded hands out your own codes, one each.
const (
	OfferGenerated = "generated"
	OfferUploaded  = "uploaded"
)

// CreateOfferParams creates an offer.
type CreateOfferParams struct {
	Name string `json:"name"`
	// Description is what the code gets them: "15% off your next order".
	Description string `json:"description,omitempty"`
	// Kind is OfferGenerated or OfferUploaded.
	Kind string `json:"kind"`
	// Prefix is for generated codes: "XMAS" makes XMAS-7KQ2MP4D.
	Prefix string `json:"prefix,omitempty"`
	// ExpiresAt is ISO 8601.
	ExpiresAt string `json:"expiresAt,omitempty"`
	// Codes are an uploaded offer's codes (up to 10,000 here).
	Codes []string `json:"codes,omitempty"`
}

// UpdateOfferParams changes an offer. Empty fields are left as they are; list
// "description" or "expiresAt" in Clear to remove one.
type UpdateOfferParams struct {
	Name        string
	Description string
	ExpiresAt   string
	// Archived true withdraws the offer: its codes stop working.
	Archived *bool
	Clear    []string
}

func (p UpdateOfferParams) body() map[string]any {
	body := map[string]any{}
	for k, v := range map[string]string{"name": p.Name, "description": p.Description, "expiresAt": p.ExpiresAt} {
		if v != "" {
			body[k] = v
		}
	}
	if p.Archived != nil {
		body["archived"] = *p.Archived
	}
	for _, k := range p.Clear {
		body[k] = nil
	}
	return body
}

// Offer is a coupon offer.
type Offer struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Kind        string  `json:"kind"`
	Prefix      *string `json:"prefix"`
	ExpiresAt   *string `json:"expiresAt"`
	Archived    bool    `json:"archived"`
	// Codes counts its codes. Available is nil for a generated offer: it never runs out.
	Codes struct {
		Total     int  `json:"total"`
		Assigned  int  `json:"assigned"`
		Redeemed  int  `json:"redeemed"`
		Available *int `json:"available"`
	} `json:"codes"`
	CreatedAt string `json:"createdAt"`
}

// UploadCodesResult is what happened to uploaded codes.
type UploadCodesResult struct {
	Added int `json:"added"`
	// Duplicates were already in your account.
	Duplicates int `json:"duplicates"`
	// Invalid are codes that weren't usable (3–64 letters, digits, - or _); up to 20 shown.
	Invalid []string `json:"invalid"`
}

// CreatedOffer is the answer to Create.
type CreatedOffer struct {
	Offer  Offer              `json:"offer"`
	Upload *UploadCodesResult `json:"upload,omitempty"`
}

// UploadedCodes is the answer to UploadCodes.
type UploadedCodes struct {
	Upload UploadCodesResult `json:"upload"`
	Offer  Offer             `json:"offer"`
}

// OfferCode is one code of an offer.
type OfferCode struct {
	ID         string  `json:"id"`
	Code       string  `json:"code"`
	Email      *string `json:"email"`
	CampaignID *string `json:"campaignId"`
	AssignedAt *string `json:"assignedAt"`
	RedeemedAt *string `json:"redeemedAt"`
	OrderID    *string `json:"orderId"`
	CreatedAt  string  `json:"createdAt"`
}

// ListOfferCodesParams filters and pages ListCodes.
type ListOfferCodesParams struct {
	// Status is "all" (default), "available", "assigned" or "redeemed".
	Status string
	CursorParams
}

// OfferCodePage is one page of an offer's codes.
type OfferCodePage struct {
	Data    []OfferCode `json:"data"`
	HasMore bool        `json:"has_more"`
}

// CodeCheck says whether a code can be used.
type CodeCheck struct {
	Code  string `json:"code"`
	Valid bool   `json:"valid"`
	// Reason is why not: "redeemed", "expired" or "archived". Nil when valid.
	Reason *string `json:"reason"`
	Offer  struct {
		ID          string  `json:"id"`
		Name        string  `json:"name"`
		Description *string `json:"description"`
		ExpiresAt   *string `json:"expiresAt"`
	} `json:"offer"`
	Email      *string `json:"email"`
	CampaignID *string `json:"campaignId"`
	AssignedAt *string `json:"assignedAt"`
	RedeemedAt *string `json:"redeemedAt"`
	OrderID    *string `json:"orderId"`
}

// List returns your offers; withdrawn ones too when includeArchived is true.
func (o *Offers) List(ctx context.Context, includeArchived bool) ([]Offer, error) {
	path := "/v1/offers"
	if includeArchived {
		path += "?includeArchived=true"
	}
	var out struct {
		Data []Offer `json:"data"`
	}
	err := o.client.do(ctx, "GET", path, nil, nil, &out)
	return out.Data, err
}

// Create creates an offer.
func (o *Offers) Create(ctx context.Context, p CreateOfferParams) (*CreatedOffer, error) {
	var out CreatedOffer
	if err := o.client.do(ctx, "POST", "/v1/offers", p, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (o *Offers) one(ctx context.Context, method, path string, body any) (*Offer, error) {
	var out struct {
		Offer Offer `json:"offer"`
	}
	if err := o.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out.Offer, nil
}

// Get returns one offer.
func (o *Offers) Get(ctx context.Context, id string) (*Offer, error) {
	return o.one(ctx, "GET", "/v1/offers/"+esc(id), nil)
}

// Update renames an offer, changes its expiry, or withdraws it.
func (o *Offers) Update(ctx context.Context, id string, p UpdateOfferParams) (*Offer, error) {
	return o.one(ctx, "PATCH", "/v1/offers/"+esc(id), p.body())
}

// UploadCodes adds your own codes to an uploaded offer, up to 10,000 at a time.
func (o *Offers) UploadCodes(ctx context.Context, id string, codes []string) (*UploadedCodes, error) {
	var out UploadedCodes
	if err := o.client.do(ctx, "POST", "/v1/offers/"+esc(id)+"/codes", map[string]any{"codes": codes}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListCodes returns an offer's codes.
func (o *Offers) ListCodes(ctx context.Context, id string, p ListOfferCodesParams) (*OfferCodePage, error) {
	q := p.CursorParams.values()
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	var out OfferCodePage
	if err := o.client.do(ctx, "GET", withQuery("/v1/offers/"+esc(id)+"/codes", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (o *Offers) code(ctx context.Context, method, path string, body any) (*CodeCheck, error) {
	var out struct {
		Code CodeCheck `json:"code"`
	}
	if err := o.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out.Code, nil
}

// CheckCode says whether a code can be used at a checkout, and if not, why.
func (o *Offers) CheckCode(ctx context.Context, code string) (*CodeCheck, error) {
	return o.code(ctx, "GET", "/v1/offers/codes/"+esc(strings.TrimSpace(code)), nil)
}

// RedeemCode spends a code. The error has status 409 when it was already used,
// 422 when it expired or the offer was withdrawn. orderID is optional.
func (o *Offers) RedeemCode(ctx context.Context, code, orderID string) (*CodeCheck, error) {
	body := map[string]any{}
	if orderID != "" {
		body["orderId"] = orderID
	}
	return o.code(ctx, "POST", "/v1/offers/codes/"+esc(strings.TrimSpace(code))+"/redeem", body)
}
