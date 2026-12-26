# Quolle Go SDK

Official Go client for the [Quolle](https://quolle.com) email API.

## Install

```bash
go get github.com/Quolle-main/quolle-go
```

Requires Go 1.21+. No third-party dependencies.

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Quolle-main/quolle-go"
)

func main() {
	client := quolle.New("qle_...") // or set QUOLLE_API_KEY

	res, err := client.Emails.Send(context.Background(), quolle.SendParams{
		From:    "hello@mail.yourdomain.com",
		To:      quolle.To("customer@example.com"),
		Subject: "Welcome!",
		HTML:    "<h1>Thanks for signing up</h1>",
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Queued:", res.ID)
}
```

## Sending

### Multiple recipients

```go
client.Emails.Send(ctx, quolle.SendParams{
	From:    "hello@mail.yourdomain.com",
	To:      quolle.ToMany("a@example.com", "b@example.com"),
	Subject: "Announcement",
	HTML:    "<p>Hello everyone</p>",
})
```

### Copies, reply-to and headers

```go
client.Emails.Send(ctx, quolle.SendParams{
	From:       "hello@mail.yourdomain.com",
	To:         quolle.To("ada@example.com"),
	Cc:         []string{"accounts@example.com"},  // To + Cc + Bcc: at most 50 addresses
	Bcc:        []string{"audit@yourdomain.com"},
	ReplyToAll: []string{"support@yourdomain.com", "ada.manager@yourdomain.com"}, // up to 10; or ReplyTo for one
	Headers:    map[string]string{"X-Entity-Ref-ID": "order-1042"}, // up to 12 of your own headers
	TopicID:    "topic_product_news",              // skipped if the contact opted out of it
	Subject:    "Your order",
	HTML:       "<p>…</p>",
})
```

`Cc` and `Bcc` aren't accepted by `SendBatch`.

### Templates

```go
client.Emails.Send(ctx, quolle.SendParams{
	From:      "hello@mail.yourdomain.com",
	To:        quolle.To("customer@example.com"),
	Template:  "welcome-email",
	Variables: map[string]any{"firstName": "Amaka", "planName": "Starter"},
})
```

### Scheduled send

```go
client.Emails.Send(ctx, quolle.SendParams{
	From:        "hello@mail.yourdomain.com",
	To:          quolle.To("customer@example.com"),
	Subject:     "Your weekly digest",
	HTML:        "<p>Here's what happened this week.</p>",
	ScheduledAt: "2026-12-25T09:00:00.000Z",
})
```

### Idempotency

```go
client.Emails.Send(ctx, params, quolle.WithIdempotencyKey("order_invoice_12345"))
```

### Batch

```go
out, _ := client.Emails.SendBatch(ctx, []quolle.SendParams{
	{From: "hello@mail.yourdomain.com", To: quolle.To("a@example.com"), Subject: "Hi Alice", HTML: "<p>Hi Alice</p>"},
	{From: "hello@mail.yourdomain.com", To: quolle.To("b@example.com"), Subject: "Hi Bob", HTML: "<p>Hi Bob</p>"},
})
fmt.Printf("Queued %d: %v\n", out.Queued, out.IDs)
```

### Attachments

Attach files with the `Attachments` field. `quolle.FileAttachment` reads a file and
base64-encodes it (guessing the content type). Up to 20 files, 10 MB total.

```go
pdf, err := quolle.FileAttachment("invoice.pdf")
if err != nil {
	log.Fatal(err)
}
client.Emails.Send(ctx, quolle.SendParams{
	From:        "billing@mail.yourdomain.com",
	To:          quolle.To("customer@example.com"),
	Subject:     "Your invoice",
	HTML:        "<p>Invoice attached.</p>",
	Attachments: []quolle.Attachment{pdf},
})
```

## Retrieve & cancel

```go
email, _ := client.Emails.Get(ctx, "a1b2c3d4-...")
fmt.Println(email.Status) // queued | sending | sent | delivered | bounced | failed

client.Emails.Cancel(ctx, "a1b2c3d4-...") // only while status == "scheduled"
client.Emails.Reschedule(ctx, "a1b2c3d4-...", "2027-01-05T09:00:00Z") // move it instead

files, _ := client.Emails.Attachments(ctx, "a1b2c3d4-...") // names, types and sizes it carried
link, _ := client.Emails.Share(ctx, "a1b2c3d4-...", 24)    // link.URL: a view-only page for 24 hours
```

## Error handling

```go
res, err := client.Emails.Send(ctx, params)
if err != nil {
	var qe *quolle.Error
	if errors.As(err, &qe) {
		fmt.Println(qe.StatusCode) // e.g. 402
		fmt.Println(qe.Code)       // e.g. "monthly_quota_exceeded" — branch on this
		fmt.Println(qe.Message)    // e.g. "Monthly limit reached"
		fmt.Println(qe.Data)       // extra fields, e.g. map[limit:3000]
	}
}
```

## Testing your integration

Send to a reserved test address to simulate any outcome without touching your
sending reputation: `delivered@test.quolle.com`, `bounced@test.quolle.com`,
`complained@test.quolle.com`, `suppressed@test.quolle.com`.

## Verifying webhooks

Confirm an incoming webhook really came from Quolle with the raw body, the `Quolle-Signature` header, and your signing secret (`whsec_…`):

```go
func handler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    if err := quolle.VerifyWebhook(body, r.Header.Get("Quolle-Signature"), "whsec_...", 0); err != nil {
        http.Error(w, "invalid signature", http.StatusBadRequest)
        return
    }
    // signature valid — parse body and handle the event
}
```

HMAC-SHA256 with a 5-minute timestamp window (replay protection). Pass `0` for the default tolerance.

## Domains, API keys and webhooks

These need a **full-access** API key. A sending-only key gets `403` with code `restricted_api_key`, so a key you ship in an app can't create keys or change your domains.

```go
// Domains
created, err := client.Domains.Create(ctx, "mail.example.com") // created.DNSRecords to publish
_, err = client.Domains.Verify(ctx, created.Domain.ID)         // check DNS now
domains, err := client.Domains.List(ctx)
records, err := client.Domains.CheckRecords(ctx, created.Domain.ID) // each record's DNS status, and what was found

// API keys
key, err := client.APIKeys.Create(ctx, quolle.CreateAPIKeyParams{
	Name: "web app", Scope: quolle.ScopeSending, Domains: []string{"mail.example.com"},
})
fmt.Println(key.Key) // shown once
err = client.APIKeys.Rename(ctx, key.ID, "web app (old)")
err = client.APIKeys.Remove(ctx, key.ID)

// Every request made with your keys in the last 30 days
logs, err := client.RequestLogs.List(ctx, quolle.ListRequestLogsParams{Status: "4xx"})
older, err := client.RequestLogs.List(ctx, quolle.ListRequestLogsParams{
	CursorParams: quolle.CursorParams{After: logs.Data[len(logs.Data)-1].ID},
})

// Webhook endpoints
hook, err := client.Webhooks.Create(ctx, "https://example.com/hooks/quolle",
	[]string{"email.delivered", "email.bounced"})
// hook.Secret (whsec_…) is shown once; store it for quolle.VerifyWebhook
_, err = client.Webhooks.Test(ctx, hook.ID)
failed, err := client.Webhooks.Deliveries(ctx, hook.ID, "failed", 0)
for _, d := range failed {
	_ = client.Webhooks.Redeliver(ctx, hook.ID, d.ID)
}
newSecret, err := client.Webhooks.RotateSecret(ctx, hook.ID)

// Tracking
_, err = client.Domains.SetTracking(ctx, created.Domain.ID, true)
_, err = client.Domains.SetTrackingDomain(ctx, created.Domain.ID, "links.example.com") // then VerifyTrackingDomain
```

## Contacts and lists

Everything from here on also needs a full-access key.

```go
list, err := client.Contacts.Lists.Create(ctx, "Newsletter")
on, from := true, "Acme <hello@mail.example.com>"
_, err = client.Contacts.Lists.Update(ctx, list.ID, quolle.UpdateListParams{DoubleOptIn: &on, DoubleOptInFrom: &from})

contact, err := client.Contacts.Create(ctx, list.ID, quolle.CreateContactParams{
	Email: "ada@example.com", FirstName: "Ada", Metadata: map[string]any{"plan": "pro"},
})
// contact.Duplicate is true when the address was already on this list (nothing changed).
// contact.Warning is set when the address looks mistyped (e.g. gamil.com).
page, err := client.Contacts.List(ctx, list.ID, 1, 100)

// Import a CSV. Consent says how these people agreed to hear from you, and is
// required: bought, rented or scraped lists can't be imported. Extra columns
// become custom fields.
csv, err := os.ReadFile("customers.csv")
result, err := client.Contacts.Import(ctx, list.ID, quolle.ImportParams{
	CSV:     csv,
	Consent: "customers", // signup_form | customers | event | other_opt_in
	Typos:   "fix",       // gamil.com -> gmail.com (default: skip them)
})
fmt.Println(result.Message)

// A sign-up form for your website
form, err := client.Contacts.Lists.SetSignupForm(ctx, list.ID, quolle.SignupFormParams{
	Enabled: true, Origins: []string{"https://example.com"},
})
fmt.Println(*form.EmbedHTML)
```

A contact belongs to your account, once per address; lists group them. Methods that take a contact accept its id or its email address:

```go
_, err = client.Contacts.Add(ctx, quolle.AddContactParams{Email: "grace@example.com", ListIDs: []string{list.ID}})
page, err := client.Contacts.ListAll(ctx, quolle.ListAllContactsParams{Email: "example.com"}) // then CursorParams{After: …}
grace, err := client.Contacts.Retrieve(ctx, "grace@example.com") // with its lists and topic opt-outs
_, err = client.Contacts.Update(ctx, grace.ID, quolle.UpdateContactParams{
	Metadata: map[string]any{"plan": "pro", "trial": nil}, // merged; nil removes a key
})
_, err = client.Contacts.AddToList(ctx, grace.ID, otherList.ID)
_, err = client.Contacts.RemoveFromList(ctx, grace.ID, list.ID)
segments, err := client.Contacts.Segments(ctx, grace.ID) // segments it matches now
err = client.Contacts.Delete(ctx, grace.ID)               // off every list

// Typed fields: a declared field's values must match its type
_, err = client.Contacts.Properties.Create(ctx, quolle.CreateContactPropertyParams{Key: "renewsOn", Type: "date"})
// Each CSV import and what came of it
imports, err := client.Contacts.Imports.List(ctx, quolle.CursorParams{})
```

Segments, topics, suppressions and the blocklist work the same way:

```go
pro, err := client.Segments.Create(ctx, "Pro", rule) // see client.Segments.Fields for what a rule can test
preview, err := client.Segments.Preview(ctx, pro.Rule) // preview.Total, preview.Sample

name := "Product news"
_, err = client.Topics.Create(ctx, quolle.TopicParams{Name: &name}) // kinds of mail a contact can opt out of
_, err = client.Suppressions.Create(ctx, "bounced@example.com")
_, err = client.Suppressions.CreateMany(ctx, []string{"a@example.com", "b@example.com"}) // up to 100
res, err := client.Suppressions.RemoveMany(ctx, []string{"a@example.com"})               // res.Failed says why
_, err = client.Blocklist.Create(ctx, "competitor.example") // an address or a whole domain
```

To clear a setting rather than leave it unchanged, use the matching `Clear…` field (`ClearTextBody`, `ClearLayout`, `ClearTopic`, `ClearRedirectURL`, …).

## Campaigns

Marketing campaigns to a list (the API's `/v1/broadcasts`). They need a marketing plan and an approved account. Unsubscribed, bounced and complained addresses, and topic opt-outs, are left out automatically.

```go
draft := quolle.CampaignParams{
	ListID: list.ID, From: "Acme <news@mail.example.com>", Subject: "Hi {{firstName}}", HTML: "<p>…</p>",
}

check, err := client.Campaigns.Preflight(ctx, draft) // check.OK, check.Issues
reach, err := client.Campaigns.Preview(ctx, list.ID, "", pro.ID)
_, err = client.Campaigns.Test(ctx, quolle.TestCampaignParams{CampaignParams: draft, To: "me@example.com"})

draft.SegmentID = pro.ID
sent, err := client.Campaigns.Create(ctx, quolle.CreateCampaignParams{
	CampaignParams: draft,
	ScheduledAt:    "2027-01-05T09:00:00Z",
	IdempotencyKey: "jan-newsletter", // a retry can't send it twice
})

campaign, err := client.Campaigns.Get(ctx, sent.ID) // Stats, Dispatch, Recipients
notOpened, err := client.Campaigns.ExportRecipients(ctx, sent.ID, "not_opened") // CSV
links, err := client.Campaigns.Links(ctx, sent.ID) // what people clicked
pdf, err := client.Campaigns.Report(ctx, sent.ID, quolle.ReportParams{}) // or Format: "xlsx"
_ = os.WriteFile("report.pdf", pdf, 0o644)
_, err = client.Campaigns.Cancel(ctx, sent.ID)
```

### Drafts

Save a campaign and send it later. Every field is optional until you send:

```go
d, err := client.Campaigns.CreateDraft(ctx, quolle.DraftParams{Name: "February promo", ListID: list.ID})
_, err = client.Campaigns.UpdateDraft(ctx, d.ID, quolle.DraftParams{
	Subject: "February offers", HTML: "<p>…</p>", From: "Acme <news@mail.example.com>",
	Clear: []string{"segmentId"}, // set fields to null by their API name
})
c, err := client.Campaigns.Get(ctx, d.ID) // c.Draft: the saved content
_, err = client.Campaigns.SendDraft(ctx, d.ID, quolle.SendDraftParams{IdempotencyKey: "send-" + d.ID}) // or ScheduledAt
cp, err := client.Campaigns.Duplicate(ctx, sent.ID) // any campaign, as a new draft
err = client.Campaigns.DeleteDraft(ctx, cp.ID)
```

A draft that's missing something gets a `400` from `SendDraft`, naming the fields, and stays a draft. `Campaigns.ListPage(ctx, quolle.CursorParams{Limit: 100, After: lastID})` pages through campaigns and returns `HasMore`.

Start from a saved template: `client.Campaigns.FromTemplate(ctx, templateID)` gives its subject and HTML (layout included), and `UnknownFields` lists merge tags no contact has. Set `TemplateID` on `CreateCampaignParams` to record where it came from.

### Held campaigns

A campaign stopped part-way through is **held**: the people it hasn't reached yet wait, and `campaign.Hold` says why. If `Hold.Resumable` is true, your account stopped it (an unpaid or lapsed marketing plan, a plan limit, a sending domain that stopped verifying); deal with that, then:

```go
res, err := client.Campaigns.Resume(ctx, campaignID) // re-checks the plan, limits and domain, then sends the rest
```

If a reason still stands, `Resume` returns an `*quolle.Error` whose `Code` says which (e.g. `"subscription_past_due"`). A campaign Quolle held (spam complaints, bounces, a failed test batch) has `Resumable` false: contact support, or `Cancel` it to skip the rest.

## Offers and purchases

Give every person in a campaign their own coupon code, tell Quolle about your orders, and each campaign's report shows what it earned.

```go
// Quolle makes a unique code per recipient: XMAS-7KQ2MP4D
created, err := client.Offers.Create(ctx, quolle.CreateOfferParams{
	Name:        "Christmas gift",
	Description: "15% off your next order",
	Kind:        quolle.OfferGenerated,
	Prefix:      "XMAS",
	ExpiresAt:   "2026-12-31T23:59:59+01:00",
})

// Or hand out your own codes, one per recipient
own, _ := client.Offers.Create(ctx, quolle.CreateOfferParams{Name: "Free delivery", Kind: quolle.OfferUploaded, Codes: []string{"SHIP-001", "SHIP-002"}})
_, _ = client.Offers.UploadCodes(ctx, own.Offer.ID, moreCodes)

// Each recipient's email shows their code where you put {{offerCode}}
_, err = client.Campaigns.Create(ctx, quolle.CreateCampaignParams{CampaignParams: quolle.CampaignParams{
	ListID: listID, From: "news@acme.com", Subject: "A gift for you",
	HTML: "<p>Your code: {{offerCode}}</p>", OfferID: created.Offer.ID,
}})

// At checkout
check, _ := client.Offers.CheckCode(ctx, "XMAS-7KQ2MP4D") // Valid, Reason, Email, CampaignID, ...
if check.Valid {
	_, _ = client.Offers.RedeemCode(ctx, check.Code, "1001")
}

// Report each paid order. Safe to retry: the same OrderID is recorded once.
r, _ := client.Purchases.Report(ctx, quolle.PurchaseParams{
	OrderID: "1001", Email: "ada@example.com", Amount: 15000, Currency: "NGN", Code: "XMAS-7KQ2MP4D",
})
fmt.Println(r.Duplicate, *r.Purchase.AttributedBy) // false code

campaign, _ := client.Campaigns.Get(ctx, campaignID)
fmt.Println(campaign.Revenue.Purchases, campaign.Revenue.ConversionRate)

_, _ = client.Purchases.List(ctx, quolle.ListPurchasesParams{CampaignID: campaignID})
_, _ = client.Purchases.Refund(ctx, "1001") // comes off revenue
```

A purchase counts for the campaign whose coupon code was used, otherwise for the last campaign the buyer clicked in the 7 days before buying.

## Automations

```go
sender := "Acme <hello@mail.example.com>"
welcome, err := client.Automations.Create(ctx, quolle.AutomationParams{
	Name: "Welcome series",
	Steps: []quolle.AutomationStep{
		{Key: "start", Type: quolle.StepTrigger, Config: map[string]any{"on": "list", "listId": list.ID}}, // or on: event / date
		{Key: "hello", Type: quolle.StepSendEmail, Config: map[string]any{"template": "welcome", "from": sender}},
		{Key: "wait", Type: quolle.StepDelay, Config: map[string]any{"duration": "2d"}},
		{Key: "tips", Type: quolle.StepSendEmail, Config: map[string]any{"template": "getting-started", "from": sender}},
	},
	Connections: []quolle.AutomationConnection{
		{From: "start", To: "hello"},
		{From: "hello", To: "wait"},
		{From: "wait", To: "tips"},
	},
})
_, err = client.Automations.Test(ctx, welcome.ID, quolle.TestAutomationParams{Email: "me@example.com", SendToMe: true})
_, err = client.Automations.Enable(ctx, welcome.ID)

running, err := client.Automations.Runs(ctx, welcome.ID, "running", 0)
_, err = client.Automations.Disable(ctx, welcome.ID) // runs in progress finish
```

The step types are the `quolle.Step…` constants. For the more involved ones (conditions, webhooks), build the automation in the dashboard and `Get` it to see the config it uses.

## Templates

```go
tpl, err := client.Templates.Create(ctx, quolle.CreateTemplateParams{
	Slug:    "welcome",
	Name:    "Welcome",
	Subject: "Welcome, {{name}}",
	Body:    "<p>Hi {{name}}, thanks for joining.</p>", // Handlebars, checked when saved
})
_, err = client.Emails.Send(ctx, quolle.SendParams{
	From: "Acme <hello@mail.example.com>", To: quolle.To("ada@example.com"),
	Template: "welcome", Variables: map[string]any{"name": "Ada"},
})

_, err = client.Templates.Update(ctx, tpl.ID, quolle.UpdateTemplateParams{Subject: "Welcome aboard, {{name}}"})
history, err := client.Templates.Versions(ctx, tpl.ID)

cp, err := client.Templates.Duplicate(ctx, tpl.ID, quolle.DuplicateTemplateParams{}) // a draft copy, "welcome-copy"
_, err = client.Templates.Update(ctx, cp.ID, quolle.UpdateTemplateParams{Body: "<p>…</p>"})
_, err = client.Templates.Publish(ctx, cp.ID) // drafts can't be sent until published
```

## Anything else

`client.Call` reaches any API route with the same authentication, retries and errors (`client.CallText` for text responses):

```go
var usage map[string]any
err = client.Call(ctx, "GET", "/v1/usage", quolle.CallOptions{}, &usage)
```

## Automatic retries

Transient failures — HTTP 429 (rate limit) and 5xx, plus network errors — are retried automatically with exponential backoff, honoring the `Retry-After` header. To avoid double-sending, a POST is only retried on a 5xx/network error when you pass an idempotency key; a 429 is always safe to retry (the request was never processed). Quota limits are the exception: `daily_quota_exceeded` and `warmup_limit_exceeded` (and any `Retry-After` over 60 seconds) are returned immediately, because they reset at a fixed time, not in seconds; check `err.(*quolle.Error).Code` and queue the send for later. Tune with `quolle.WithMaxRetries(n)` (default 3).

## License

MIT
# quolle-go
