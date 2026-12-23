package quolle

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// Contacts, segments, topics, suppressions, blocklist, campaigns, automations,
// templates and domain tracking: each method hits the right route with the right body.

type seenRequest struct {
	line string
	body map[string]any
	idem string
}

func bodyRecorder(t *testing.T, answer string) (*Client, *[]seenRequest, func()) {
	t.Helper()
	var seen []seenRequest
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if r.URL.RawQuery != "" {
			p += "?" + r.URL.RawQuery
		}
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &body)
		}
		seen = append(seen, seenRequest{line: r.Method + " " + p, body: body, idem: r.Header.Get("Idempotency-Key")})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, answer)
	})
	return c, &seen, srv.Close
}

func lines(seen []seenRequest) []string {
	out := make([]string, len(seen))
	for i, s := range seen {
		out[i] = s.line
	}
	return out
}

func check(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got: %#v\nwant: %#v", got, want)
	}
}

func str(s string) *string { return &s }

const answer = `{"lists":[{"id":"l1","contactCount":3}],"segments":[],"topics":[],"broadcasts":[{"id":"b1"}],
	"runs":[{"id":"run1"}],"templates":[],"template":{"id":"tp1","slug":"welcome"},"versions":[{"id":"v1"}],
	"version":{"id":"v1","body":"<p/>"},"automations":[],"enrolledContacts":0,"data":[],"limit":1000}`

func TestContactsAndListsRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, answer)
	defer done()
	ctx := context.Background()
	lists, err := c.Contacts.Lists.List(ctx)
	if err != nil || lists[0].ContactCount != 3 {
		t.Fatalf("lists: %v %v", lists, err)
	}
	_, _ = c.Contacts.Lists.Create(ctx, "Newsletter")
	on := true
	_, _ = c.Contacts.Lists.Update(ctx, "l1", UpdateListParams{DoubleOptIn: &on, ClearDoubleOptInRedirect: true})
	_, _ = c.Contacts.Lists.SignupForm(ctx, "l1")
	_, _ = c.Contacts.Lists.SetSignupForm(ctx, "l1", SignupFormParams{Enabled: true, Origins: []string{"https://acme.com"}})
	_ = c.Contacts.Lists.Remove(ctx, "l1")
	_, _ = c.Contacts.List(ctx, "l1", 2, 50)
	_, _ = c.Contacts.Create(ctx, "l1", CreateContactParams{Email: "a@acme.com", FirstName: "Ada", Metadata: map[string]any{"plan": "pro"}})
	_ = c.Contacts.Remove(ctx, "l1", "c1")
	_ = c.Contacts.ResendConfirmation(ctx, "l1", "c1")
	check(t, lines(*seen), []string{
		"GET /v1/contacts/lists",
		"POST /v1/contacts/lists",
		"PATCH /v1/contacts/lists/l1",
		"GET /v1/contacts/lists/l1/signup-form",
		"PUT /v1/contacts/lists/l1/signup-form",
		"DELETE /v1/contacts/lists/l1",
		"GET /v1/contacts/l1?limit=50&page=2",
		"POST /v1/contacts/l1",
		"DELETE /v1/contacts/l1/c1",
		"POST /v1/contacts/l1/c1/resend-confirmation",
	})
	check(t, (*seen)[1].body, map[string]any{"name": "Newsletter"})
	// A Clear field sends null; a field not set is left out.
	check(t, (*seen)[2].body, map[string]any{"doubleOptIn": true, "doubleOptInRedirect": nil})
	check(t, (*seen)[4].body, map[string]any{"enabled": true, "origins": []any{"https://acme.com"}})
	check(t, (*seen)[7].body, map[string]any{"email": "a@acme.com", "firstName": "Ada", "metadata": map[string]any{"plan": "pro"}})
}

func TestCreateContactUnwrapsADuplicate(t *testing.T) {
	c, _, done := bodyRecorder(t, `{"duplicate":true,"contact":{"id":"c9","email":"a@acme.com","optInStatus":"confirmed"}}`)
	defer done()
	got, err := c.Contacts.Create(context.Background(), "l1", CreateContactParams{Email: "a@acme.com"})
	if err != nil || got.ID != "c9" || got.Email != "a@acme.com" || !got.Duplicate {
		t.Fatalf("duplicate: %+v %v", got, err)
	}
}

func TestSegmentsTopicsSuppressionsBlocklistRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, answer)
	defer done()
	ctx := context.Background()
	rule := map[string]any{"all": []any{map[string]any{"field": "metadata.plan", "op": "eq", "value": "pro"}}}
	_, _ = c.Segments.List(ctx)
	_, _ = c.Segments.Create(ctx, "Pro", rule)
	_, _ = c.Segments.Update(ctx, "s1", "Pro users", rule)
	_, _ = c.Segments.Fields(ctx)
	_, _ = c.Segments.Preview(ctx, rule)
	_, _ = c.Segments.Contacts(ctx, "s1", 10)
	_ = c.Segments.Remove(ctx, "s1")
	_, _ = c.Topics.List(ctx, true)
	_, _ = c.Topics.Create(ctx, TopicParams{Name: str("Offers")})
	archived := true
	_, _ = c.Topics.Update(ctx, "t1", TopicParams{Archived: &archived})
	_, _ = c.Topics.OptOuts(ctx, "t1")
	_ = c.Topics.Remove(ctx, "t1")
	_, _ = c.Suppressions.List(ctx, ListSuppressionsParams{Reason: "bounce", Limit: 20})
	_, _ = c.Suppressions.Create(ctx, "x@acme.com")
	_ = c.Suppressions.Remove(ctx, "x+tag@acme.com")
	_, _, _ = c.Blocklist.List(ctx)
	_, _ = c.Blocklist.Create(ctx, "spamtrap.example")
	_ = c.Blocklist.Remove(ctx, "b1")
	check(t, lines(*seen), []string{
		"GET /v1/segments",
		"POST /v1/segments",
		"PUT /v1/segments/s1",
		"GET /v1/segments/fields",
		"POST /v1/segments/preview",
		"GET /v1/segments/s1/contacts?limit=10",
		"DELETE /v1/segments/s1",
		"GET /v1/topics?includeArchived=true",
		"POST /v1/topics",
		"PATCH /v1/topics/t1",
		"GET /v1/topics/t1/opt-outs",
		"DELETE /v1/topics/t1",
		"GET /v1/suppressions?limit=20&reason=bounce",
		"POST /v1/suppressions",
		"DELETE /v1/suppressions/x+tag@acme.com",
		"GET /v1/blocklist",
		"POST /v1/blocklist",
		"DELETE /v1/blocklist/b1",
	})
	check(t, (*seen)[4].body, map[string]any{"rule": map[string]any{"all": []any{map[string]any{"field": "metadata.plan", "op": "eq", "value": "pro"}}}})
	check(t, (*seen)[8].body, map[string]any{"name": "Offers"})
	check(t, (*seen)[9].body, map[string]any{"archived": true})
	check(t, (*seen)[16].body, map[string]any{"pattern": "spamtrap.example"})
}

func TestCampaignRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, answer)
	defer done()
	ctx := context.Background()
	draft := CampaignParams{ListID: "l1", From: "Acme <news@mail.acme.com>", Subject: "Hi", HTML: "<p>Hi</p>"}
	list, err := c.Campaigns.List(ctx)
	if err != nil || list[0].ID != "b1" {
		t.Fatalf("list: %v %v", list, err)
	}
	withSegment := draft
	withSegment.SegmentID = "s1"
	_, _ = c.Campaigns.Create(ctx, CreateCampaignParams{CampaignParams: withSegment, ScheduledAt: "2027-01-05T09:00:00Z", IdempotencyKey: "launch-1"})
	_, _ = c.Campaigns.Get(ctx, "b1")
	_, _ = c.Campaigns.Cancel(ctx, "b1")
	_, _ = c.Campaigns.Preflight(ctx, draft)
	_, _ = c.Campaigns.Preview(ctx, "l1", "", "s1")
	_, _ = c.Campaigns.Test(ctx, TestCampaignParams{CampaignParams: draft, To: "me@acme.com"})
	_, _ = c.Campaigns.Recipients(ctx, "b1", ListRecipientsParams{Filter: "not_opened", Limit: 200})
	_, _ = c.Campaigns.Recipient(ctx, "b1", "r1")
	_, _ = c.Campaigns.SendTimeInsights(ctx, "", 30, "Africa/Lagos")
	_, _ = c.Campaigns.PlanUsage(ctx)
	check(t, lines(*seen), []string{
		"GET /v1/broadcasts",
		"POST /v1/broadcasts",
		"GET /v1/broadcasts/b1",
		"POST /v1/broadcasts/b1/cancel",
		"POST /v1/broadcasts/preflight",
		"POST /v1/broadcasts/preview",
		"POST /v1/broadcasts/test",
		"GET /v1/broadcasts/b1/recipients?filter=not_opened&limit=200",
		"GET /v1/broadcasts/b1/recipients/r1",
		"GET /v1/broadcasts/insights/send-time?days=30&tz=Africa%2FLagos",
		"GET /v1/broadcasts/plan/usage",
	})
	check(t, (*seen)[1].body, map[string]any{
		"listId": "l1", "from": "Acme <news@mail.acme.com>", "subject": "Hi", "html": "<p>Hi</p>",
		"segmentId": "s1", "scheduledAt": "2027-01-05T09:00:00Z",
	})
	check(t, (*seen)[1].idem, "launch-1")
	check(t, (*seen)[4].idem, "")
	check(t, (*seen)[5].body, map[string]any{"listId": "l1", "segmentId": "s1"})
	check(t, (*seen)[6].body["to"], "me@acme.com")
}

func TestAutomationRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, answer)
	defer done()
	ctx := context.Background()
	graph := AutomationParams{
		Name: "Welcome",
		Steps: []AutomationStep{
			{Key: "t", Type: StepTrigger, Config: map[string]any{"on": "list", "listId": "l1"}},
			{Key: "e", Type: StepSendEmail, Config: map[string]any{"template": "welcome", "from": "a@mail.acme.com"}},
		},
		Connections: []AutomationConnection{{From: "t", To: "e"}},
	}
	_, _, _ = c.Automations.List(ctx)
	_, _ = c.Automations.Create(ctx, graph)
	_, _ = c.Automations.Get(ctx, "a1")
	_, _ = c.Automations.Update(ctx, "a1", UpdateAutomationParams{Name: "Welcome v2", ClearTopic: true})
	_, _ = c.Automations.Enable(ctx, "a1")
	_, _ = c.Automations.Disable(ctx, "a1")
	_, _ = c.Automations.Duplicate(ctx, "a1")
	runs, err := c.Automations.Runs(ctx, "a1", "running", 0)
	if err != nil || runs[0].ID != "run1" {
		t.Fatalf("runs: %v %v", runs, err)
	}
	_, _ = c.Automations.Stats(ctx, "a1")
	_, _ = c.Automations.Test(ctx, "a1", TestAutomationParams{Email: "me@acme.com", SendToMe: true})
	_ = c.Automations.CancelRun(ctx, "run1")
	_ = c.Automations.Archive(ctx, "a1")
	check(t, lines(*seen), []string{
		"GET /v1/automations",
		"POST /v1/automations",
		"GET /v1/automations/a1",
		"PATCH /v1/automations/a1",
		"POST /v1/automations/a1/enable",
		"POST /v1/automations/a1/disable",
		"POST /v1/automations/a1/duplicate",
		"GET /v1/automations/a1/runs?status=running",
		"GET /v1/automations/a1/stats",
		"POST /v1/automations/a1/test",
		"POST /v1/automations/runs/run1/cancel",
		"POST /v1/automations/a1/archive",
	})
	check(t, (*seen)[1].body, map[string]any{
		"name": "Welcome",
		"steps": []any{
			map[string]any{"key": "t", "type": "trigger", "config": map[string]any{"on": "list", "listId": "l1"}},
			map[string]any{"key": "e", "type": "send_email", "config": map[string]any{"template": "welcome", "from": "a@mail.acme.com"}},
		},
		"connections": []any{map[string]any{"from": "t", "to": "e"}},
	})
	check(t, (*seen)[3].body, map[string]any{"name": "Welcome v2", "topicId": nil})
	check(t, (*seen)[9].body, map[string]any{"email": "me@acme.com", "sendToMe": true})
}

func TestTemplateRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, answer)
	defer done()
	ctx := context.Background()
	_, _ = c.Templates.List(ctx)
	tpl, err := c.Templates.Create(ctx, CreateTemplateParams{Slug: "welcome", Name: "Welcome", Subject: "Hi {{name}}", Body: "<p>Hi</p>"})
	if err != nil || tpl.Slug != "welcome" {
		t.Fatalf("create: %v %v", tpl, err)
	}
	_, _ = c.Templates.Get(ctx, "tp1")
	_, _ = c.Templates.Update(ctx, "tp1", UpdateTemplateParams{ClearTextBody: true, ClearLayout: true})
	vs, _ := c.Templates.Versions(ctx, "tp1")
	v, _ := c.Templates.Version(ctx, "tp1", "v1")
	if vs[0].ID != "v1" || v.Body != "<p/>" {
		t.Fatalf("versions: %v %v", vs, v)
	}
	_, _ = c.Templates.Stats(ctx, "tp1", "2026-12-01", "")
	_, _ = c.Templates.Timeseries(ctx, "tp1", "", "")
	_ = c.Templates.Remove(ctx, "tp1")
	check(t, lines(*seen), []string{
		"GET /v1/templates",
		"POST /v1/templates",
		"GET /v1/templates/tp1",
		"PUT /v1/templates/tp1",
		"GET /v1/templates/tp1/versions",
		"GET /v1/templates/tp1/versions/v1",
		"GET /v1/templates/tp1/stats?from=2026-12-01",
		"GET /v1/templates/tp1/stats/timeseries",
		"DELETE /v1/templates/tp1",
	})
	check(t, (*seen)[1].body, map[string]any{"slug": "welcome", "name": "Welcome", "subject": "Hi {{name}}", "body": "<p>Hi</p>"})
	check(t, (*seen)[3].body, map[string]any{"textBody": nil, "layout": nil})
}

func TestDomainTrackingRoutes(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{}`)
	defer done()
	ctx := context.Background()
	_, _ = c.Domains.Status(ctx, "d1")
	_, _ = c.Domains.SetTracking(ctx, "d1", false)
	_, _ = c.Domains.SetTrackingDomain(ctx, "d1", "links.acme.com")
	_, _ = c.Domains.VerifyTrackingDomain(ctx, "d1")
	_ = c.Domains.RemoveTrackingDomain(ctx, "d1")
	_ = c.Domains.ShareRecords(ctx, "d1", "it@acme.com", "")
	check(t, lines(*seen), []string{
		"GET /v1/domains/d1/status",
		"PATCH /v1/domains/d1/tracking",
		"PUT /v1/domains/d1/tracking-domain",
		"POST /v1/domains/d1/tracking-domain/verify",
		"DELETE /v1/domains/d1/tracking-domain",
		"POST /v1/domains/d1/share-records",
	})
	check(t, (*seen)[1].body, map[string]any{"enabled": false})
	check(t, (*seen)[2].body, map[string]any{"trackingDomain": "links.acme.com"})
	check(t, (*seen)[5].body, map[string]any{"email": "it@acme.com"})
}

func TestImportSendsMultipart(t *testing.T) {
	csv := "email,first_name\na@acme.com,Ada\nb@acme.com,Bo\n"
	var got struct {
		method, path, auth, consent, typos, filename, fileType, content string
	}
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		got.method, got.path, got.auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("not multipart: %v", err)
		}
		got.consent, got.typos = r.FormValue("consent"), r.FormValue("typos")
		f, h, err := r.FormFile("file")
		if err == nil {
			b, _ := io.ReadAll(f)
			got.filename, got.fileType, got.content = h.Filename, h.Header.Get("Content-Type"), string(b)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"imported":2,"message":"Imported 2 contacts"}`)
	})
	defer srv.Close()

	res, err := c.Contacts.Import(context.Background(), "l1", ImportParams{CSV: []byte(csv), Filename: "customers.csv", Consent: "customers", Typos: "fix"})
	if err != nil || res.Imported != 2 {
		t.Fatalf("import: %+v %v", res, err)
	}
	check(t, []string{got.method, got.path, got.auth, got.consent, got.typos, got.filename, got.fileType, got.content},
		[]string{"POST", "/v1/contacts/l1/import", "Bearer qle_test", "customers", "fix", "customers.csv", "text/csv", csv})
}

func TestImportRequiresConsentAndSurfacesAPIErrors(t *testing.T) {
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		_, _ = io.WriteString(w, `{"code":"consent_required","error":"Tell us how they agreed"}`)
	})
	defer srv.Close()
	if _, err := c.Contacts.Import(context.Background(), "l1", ImportParams{CSV: []byte("email\n")}); err == nil {
		t.Fatal("expected an error without Consent")
	}
	_, err := c.Contacts.Import(context.Background(), "l1", ImportParams{CSV: []byte("email\na@acme.com\n"), Consent: "customers"})
	apiErr, ok := err.(*Error)
	if !ok || apiErr.Code != "consent_required" || apiErr.StatusCode != 400 {
		t.Fatalf("got %v", err)
	}
}

func TestExportRecipientsReturnsCSV(t *testing.T) {
	var path string
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path + "?" + r.URL.RawQuery
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		_, _ = io.WriteString(w, "email,status\na@acme.com,delivered\n")
	})
	defer srv.Close()
	csv, err := c.Campaigns.ExportRecipients(context.Background(), "b1", "not_opened")
	if err != nil || csv != "email,status\na@acme.com,delivered\n" {
		t.Fatalf("export: %q %v", csv, err)
	}
	check(t, path, "/v1/broadcasts/b1/recipients/export?filter=not_opened")
}

func TestCallReachesAnyRoute(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"plan":"growth"}`)
	defer done()
	var usage map[string]any
	if err := c.Call(context.Background(), "GET", "/v1/usage", CallOptions{}, &usage); err != nil || usage["plan"] != "growth" {
		t.Fatalf("call: %v %v", usage, err)
	}
	if !strings.HasPrefix((*seen)[0].line, "GET /v1/usage") {
		t.Fatalf("got %v", (*seen)[0].line)
	}
}

func TestCreateContactReadsATypoWarning(t *testing.T) {
	c, _, done := bodyRecorder(t, `{"id":"c1","email":"a@gamil.com","optInStatus":"confirmed",
		"warning":{"code":"possible_typo","message":"Did you mean a@gmail.com?","suggestion":"a@gmail.com","confidence":"certain"}}`)
	defer done()
	got, err := c.Contacts.Create(context.Background(), "l1", CreateContactParams{Email: "a@gamil.com"})
	if err != nil {
		t.Fatalf("a created contact with a warning must not be an error: %v", err)
	}
	if got.ID != "c1" || got.Duplicate || got.Warning == nil || got.Warning.Suggestion != "a@gmail.com" || got.Warning.Code != "possible_typo" {
		t.Fatalf("got %+v (warning %+v)", got, got.Warning)
	}
}

func TestHeldCampaignsLinksAndTemplates(t *testing.T) {
	c, seen, done := bodyRecorder(t, `{"message":"Campaign resumed.","remaining":3,"links":[],"people":0,"clicks":0,"since":null,
		"templateId":"tpl_1","name":"Welcome","version":2,"draft":false,"subject":"Hi","html":"<p/>","unknownFields":["code"]}`)
	defer done()
	ctx := context.Background()
	res, err := c.Campaigns.Resume(ctx, "b1")
	if err != nil || res.Remaining != 3 {
		t.Fatalf("resume: %v %v", res, err)
	}
	if _, err := c.Campaigns.Links(ctx, "b1"); err != nil {
		t.Fatal(err)
	}
	tpl, err := c.Campaigns.FromTemplate(ctx, "tpl_1")
	if err != nil || tpl.UnknownFields[0] != "code" || *tpl.Version != 2 {
		t.Fatalf("from template: %v %v", tpl, err)
	}
	_, err = c.Campaigns.Create(ctx, CreateCampaignParams{
		CampaignParams: CampaignParams{ListID: "l1", From: "news@mail.acme.com", Subject: "Hi", HTML: "<p>Hi</p>"},
		TemplateID:     tpl.TemplateID,
	})
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, s := range *seen {
		lines = append(lines, s.line)
	}
	check(t, lines, []string{
		"POST /v1/broadcasts/b1/resume",
		"GET /v1/broadcasts/b1/links",
		"GET /v1/broadcasts/from-template/tpl_1",
		"POST /v1/broadcasts",
	})
	check(t, (*seen)[3].body["templateId"], "tpl_1")
}

func TestCampaignHoldDecodes(t *testing.T) {
	c, _, done := bodyRecorder(t, `{"broadcasts":[{"id":"b1","status":"held",
		"hold":{"code":"subscription_past_due","message":"Pay first","resumable":true}},{"id":"b2","status":"sent","hold":null}]}`)
	defer done()
	list, err := c.Campaigns.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	check(t, *list[0].Hold, CampaignHold{Code: "subscription_past_due", Message: str("Pay first"), Resumable: true})
	if list[1].Hold != nil {
		t.Fatalf("a sent campaign has no hold: %#v", list[1].Hold)
	}
}

func TestReportReturnsTheFileBytes(t *testing.T) {
	pdf := []byte("%PDF-1.7\n\x00\xff\x10 binary")
	var path, accept string
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		path, accept = r.URL.Path+"?"+r.URL.RawQuery, r.Header.Get("Accept")
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(pdf)
	})
	defer srv.Close()
	got, err := c.Campaigns.Report(context.Background(), "b1", ReportParams{Format: "xlsx", TZ: "Europe/London"})
	if err != nil {
		t.Fatal(err)
	}
	check(t, got, pdf)
	check(t, path, "/v1/broadcasts/b1/report?format=xlsx&tz=Europe%2FLondon")
	check(t, accept, "*/*")
}

func TestARefusedResumeSaysWhy(t *testing.T) {
	c, srv := newTestClient(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(402)
		_, _ = io.WriteString(w, `{"code":"subscription_past_due","error":"Pay first"}`)
	})
	defer srv.Close()
	_, err := c.Campaigns.Resume(context.Background(), "b1")
	var qe *Error
	if !errors.As(err, &qe) || qe.Code != "subscription_past_due" || qe.StatusCode != 402 {
		t.Fatalf("got %v", err)
	}
}
