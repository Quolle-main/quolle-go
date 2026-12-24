package quolle

import (
	"context"
	"encoding/json"
	"testing"
)

func TestSendParamsCopiesHeadersAndReplyTo(t *testing.T) {
	one, _ := json.Marshal(SendParams{From: "a@acme.com", To: To("b@x.com"), ReplyTo: "r@acme.com"})
	check(t, string(one), `{"from":"a@acme.com","to":"b@x.com","replyTo":"r@acme.com"}`)

	many, _ := json.Marshal(SendParams{
		From: "a@acme.com", To: To("b@x.com"), ReplyTo: "ignored@acme.com",
		ReplyToAll: []string{"r1@acme.com", "r2@acme.com"}, Cc: []string{"c@x.com"}, Bcc: []string{"d@x.com"},
		Headers: map[string]string{"X-Ref": "1"}, TopicID: "t1",
	})
	var got map[string]any
	_ = json.Unmarshal(many, &got)
	check(t, got["replyTo"], []any{"r1@acme.com", "r2@acme.com"})
	check(t, got["cc"], []any{"c@x.com"})
	check(t, got["bcc"], []any{"d@x.com"})
	check(t, got["headers"], map[string]any{"X-Ref": "1"})
	check(t, got["topicId"], "t1")

	// In a batch the same rule applies to each email.
	batch, _ := json.Marshal(map[string]any{"emails": []SendParams{{From: "a@acme.com", To: To("b@x.com"), ReplyToAll: []string{"r1@acme.com"}}}})
	check(t, string(batch), `{"emails":[{"from":"a@acme.com","to":"b@x.com","replyTo":["r1@acme.com"]}]}`)
}

func TestEmailKeyTemplateSuppressionDomainAdditions(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"attachments":[{"filename":"a.pdf","contentType":"application/pdf","size":12}],"url":"https://x","template":{"id":"tp2"},"removed":["a@x.com"],"failed":[]}`)
	defer done()
	ctx := context.Background()
	_, _ = c.Emails.Reschedule(ctx, "e1", "2027-01-02T03:04:05Z")
	files, err := c.Emails.Attachments(ctx, "e1")
	if err != nil || files[0].Filename != "a.pdf" || *files[0].Size != 12 {
		t.Fatalf("attachments: %v %v", files, err)
	}
	_, _ = c.Emails.Share(ctx, "e1", 4)
	_, _ = c.Emails.Share(ctx, "e1", 0)
	_ = c.APIKeys.Rename(ctx, "k1", "Staging")
	tpl, _ := c.Templates.Publish(ctx, "tp1")
	check(t, tpl.ID, "tp2")
	_, _ = c.Templates.Duplicate(ctx, "tp1", DuplicateTemplateParams{Slug: "welcome-v2"})
	_, _ = c.Templates.Duplicate(ctx, "tp1", DuplicateTemplateParams{})
	_, _ = c.Suppressions.CreateMany(ctx, []string{"a@x.com", "b@x.com"})
	res, _ := c.Suppressions.RemoveMany(ctx, []string{"a@x.com"})
	check(t, res.Removed, []string{"a@x.com"})
	_, _ = c.Domains.CheckRecords(ctx, "d1")
	check(t, lines(*seen), []string{
		"PATCH /v1/emails/e1",
		"GET /v1/emails/e1/attachments",
		"POST /v1/emails/e1/share",
		"POST /v1/emails/e1/share",
		"PATCH /v1/keys/k1",
		"POST /v1/templates/tp1/publish",
		"POST /v1/templates/tp1/duplicate",
		"POST /v1/templates/tp1/duplicate",
		"POST /v1/suppressions/batch",
		"POST /v1/suppressions/batch/remove",
		"GET /v1/domains/d1/records?check=true",
	})
	s := *seen
	check(t, s[0].body, map[string]any{"scheduledAt": "2027-01-02T03:04:05Z"})
	check(t, s[2].body, map[string]any{"expiresInHours": float64(4)})
	check(t, s[3].body, map[string]any{})
	check(t, s[4].body, map[string]any{"name": "Staging"})
	check(t, s[6].body, map[string]any{"slug": "welcome-v2"})
	check(t, s[7].body, map[string]any{})
	check(t, s[8].body, map[string]any{"emails": []any{"a@x.com", "b@x.com"}})
}

func TestCampaignDraftsAndPaging(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"draft":{"id":"cmp1","fromAddress":"a@acme.com","listId":null},"broadcasts":[{"id":"b1"}],"has_more":true,"status":"scheduled"}`)
	defer done()
	ctx := context.Background()
	page, _ := c.Campaigns.ListPage(ctx, CursorParams{Limit: 10, After: "b0"})
	if !page.HasMore || page.Broadcasts[0].ID != "b1" {
		t.Fatalf("page: %+v", page)
	}
	d, err := c.Campaigns.CreateDraft(ctx, DraftParams{Name: "Feb", ListID: "l1", IdempotencyKey: "k-1"})
	if err != nil || d.ID != "cmp1" || d.FromAddress != "a@acme.com" || d.ListID != nil {
		t.Fatalf("draft: %+v %v", d, err)
	}
	_, _ = c.Campaigns.UpdateDraft(ctx, "cmp1", DraftParams{Subject: "Hello", Clear: []string{"segmentId"}})
	_, _ = c.Campaigns.Duplicate(ctx, "cmp1")
	r, _ := c.Campaigns.SendDraft(ctx, "cmp1", SendDraftParams{ScheduledAt: "2027-01-02T09:00:00Z", IdempotencyKey: "k-2"})
	check(t, r.Status, "scheduled")
	_, _ = c.Campaigns.SendDraft(ctx, "cmp1", SendDraftParams{})
	_ = c.Campaigns.DeleteDraft(ctx, "cmp1")
	check(t, lines(*seen), []string{
		"GET /v1/broadcasts?after=b0&limit=10",
		"POST /v1/broadcasts/drafts",
		"PATCH /v1/broadcasts/cmp1",
		"POST /v1/broadcasts/cmp1/duplicate",
		"POST /v1/broadcasts/cmp1/send",
		"POST /v1/broadcasts/cmp1/send",
		"DELETE /v1/broadcasts/cmp1",
	})
	s := *seen
	check(t, s[1].body, map[string]any{"name": "Feb", "listId": "l1"})
	check(t, s[1].idem, "k-1")
	check(t, s[2].body, map[string]any{"subject": "Hello", "segmentId": nil})
	check(t, s[4].body, map[string]any{"scheduledAt": "2027-01-02T09:00:00Z"})
	check(t, s[4].idem, "k-2")
	check(t, s[5].body, map[string]any{})
}

func TestAccountContactsPropertiesImportsRequestLogs(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"contacts":[],"has_more":false,"contact":{"id":"c1","email":"ada@x.com","lists":[{"id":"l1","name":"News"}],"optedOutOfTopics":["t1"]},
		"added":true,"removed":true,"segments":[{"id":"s1","name":"Pro"}],"properties":[],"property":{"id":"p1","key":"plan"},
		"imports":[],"import":{"id":"i1","summary":{"imported":3}},"data":[],"log":{"id":"req1","status":422}}`)
	defer done()
	ctx := context.Background()
	no := false
	_, _ = c.Contacts.ListAll(ctx, ListAllContactsParams{Email: "ada", Unsubscribed: &no, CursorParams: CursorParams{Limit: 50}})
	got, _ := c.Contacts.Retrieve(ctx, "ada@x.com")
	check(t, got.Lists[0].Name, "News")
	check(t, got.OptedOutOfTopics, []string{"t1"})
	_, _ = c.Contacts.Add(ctx, AddContactParams{Email: "ada@x.com", ListIDs: []string{"l1", "l2"}})
	_, _ = c.Contacts.Update(ctx, "c1", UpdateContactParams{ClearPhone: true, Metadata: map[string]any{"plan": nil}, Unsubscribe: true})
	added, _ := c.Contacts.AddToList(ctx, "c1", "l1")
	check(t, added, true)
	_, _ = c.Contacts.RemoveFromList(ctx, "c1", "l1")
	segs, _ := c.Contacts.Segments(ctx, "c1")
	check(t, segs, []ContactSegment{{ID: "s1", Name: "Pro"}})
	_ = c.Contacts.Delete(ctx, "c1")
	_, _ = c.Contacts.Properties.List(ctx)
	_, _ = c.Contacts.Properties.Create(ctx, CreateContactPropertyParams{Key: "plan", Type: "string"})
	_, _ = c.Contacts.Properties.UpdateDescription(ctx, "p1", str("Billing plan"))
	_ = c.Contacts.Properties.Remove(ctx, "p1")
	_, _ = c.Contacts.Imports.List(ctx, CursorParams{Limit: 5})
	imp, _ := c.Contacts.Imports.Get(ctx, "i1")
	check(t, imp.Summary["imported"], float64(3))
	_, _ = c.RequestLogs.List(ctx, ListRequestLogsParams{Status: "4xx", Method: "POST", APIKeyID: "k1"})
	log, _ := c.RequestLogs.Get(ctx, "req1")
	check(t, log.Status, 422)
	check(t, lines(*seen), []string{
		"GET /v1/contacts?email=ada&limit=50&unsubscribed=false",
		"GET /v1/contacts/ada@x.com",
		"POST /v1/contacts",
		"PATCH /v1/contacts/c1",
		"POST /v1/contacts/c1/lists/l1",
		"DELETE /v1/contacts/c1/lists/l1",
		"GET /v1/contacts/c1/segments",
		"DELETE /v1/contacts/c1",
		"GET /v1/contacts/properties",
		"POST /v1/contacts/properties",
		"PATCH /v1/contacts/properties/p1",
		"DELETE /v1/contacts/properties/p1",
		"GET /v1/contacts/imports?limit=5",
		"GET /v1/contacts/imports/i1",
		"GET /v1/request-logs?apiKeyId=k1&method=POST&status=4xx",
		"GET /v1/request-logs/req1",
	})
	s := *seen
	check(t, s[2].body, map[string]any{"email": "ada@x.com", "listIds": []any{"l1", "l2"}})
	check(t, s[3].body, map[string]any{"phone": nil, "metadata": map[string]any{"plan": nil}, "unsubscribed": true})
	check(t, s[10].body, map[string]any{"description": "Billing plan"})
}
