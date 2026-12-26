package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// The API additions of 24 December 2026: email extras, campaign drafts,
// account-wide contacts, typed contact properties, import history, request
// logs, and smaller additions to keys, templates, suppressions and domains.

// CursorParams pages a list by id: After the last id you have for the next
// page, Before the first for the previous one. All optional.
type CursorParams struct {
	Limit  int
	After  string
	Before string
}

func (p CursorParams) values() url.Values {
	q := url.Values{}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.After != "" {
		q.Set("after", p.After)
	}
	if p.Before != "" {
		q.Set("before", p.Before)
	}
	return q
}

// ── Emails ───────────────────────────────────────────────────────────────────

// RescheduleResult is a scheduled email's new time.
type RescheduleResult struct {
	ID          string `json:"id"`
	ScheduledAt string `json:"scheduledAt"`
	Status      string `json:"status"`
}

// Reschedule moves a scheduled email to another time. scheduledAt is ISO 8601
// with an offset or Z. Same rules as scheduling: in the future, at most 90
// days ahead. Only a scheduled email can be moved (409 otherwise).
func (e *Emails) Reschedule(ctx context.Context, id, scheduledAt string) (*RescheduleResult, error) {
	var out RescheduleResult
	body := map[string]string{"scheduledAt": scheduledAt}
	if err := e.client.do(ctx, "PATCH", "/v1/emails/"+esc(id), body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EmailAttachmentRecord is what an email carried. Quolle keeps the record,
// not the file.
type EmailAttachmentRecord struct {
	Filename    string  `json:"filename"`
	ContentType *string `json:"contentType"`
	// Size is in bytes, for files sent as content.
	Size      *int   `json:"size"`
	ContentID string `json:"contentId,omitempty"`
	Path      string `json:"path,omitempty"`
}

// Attachments lists what an email carried: name, type and size.
func (e *Emails) Attachments(ctx context.Context, id string) ([]EmailAttachmentRecord, error) {
	var out struct {
		Attachments []EmailAttachmentRecord `json:"attachments"`
	}
	err := e.client.do(ctx, "GET", "/v1/emails/"+esc(id)+"/attachments", nil, nil, &out)
	return out.Attachments, err
}

// ShareLink is a link that shows an email as sent, without account access.
type ShareLink struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

// Share makes a link to the email as sent. It lasts expiresInHours (1-168;
// 0 means the default, 24) and can't be withdrawn early.
func (e *Emails) Share(ctx context.Context, id string, expiresInHours int) (*ShareLink, error) {
	body := map[string]any{}
	if expiresInHours > 0 {
		body["expiresInHours"] = expiresInHours
	}
	var out ShareLink
	if err := e.client.do(ctx, "POST", "/v1/emails/"+esc(id)+"/share", body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ── API keys, templates, suppressions, domains ───────────────────────────────

// Rename changes a key's name. The key keeps working.
func (k *APIKeys) Rename(ctx context.Context, id, name string) error {
	return k.client.do(ctx, "PATCH", "/v1/keys/"+esc(id), map[string]string{"name": name}, nil, nil)
}

// Publish makes a draft template sendable. It changes nothing else and
// writes no version.
func (t *Templates) Publish(ctx context.Context, id string) (*Template, error) {
	return t.one(ctx, "POST", templatePath(id)+"/publish", nil)
}

// DuplicateTemplateParams names a template's copy. Both optional: Slug
// defaults to the original's plus "-copy", Name to the original's plus "(copy)".
type DuplicateTemplateParams struct {
	Slug string `json:"slug,omitempty"`
	Name string `json:"name,omitempty"`
}

// Duplicate copies a template as a draft with its own history.
func (t *Templates) Duplicate(ctx context.Context, id string, p DuplicateTemplateParams) (*Template, error) {
	return t.one(ctx, "POST", templatePath(id)+"/duplicate", p)
}

// BatchSuppressResult is what CreateMany did.
type BatchSuppressResult struct {
	Suppressed int           `json:"suppressed"`
	Data       []Suppression `json:"data"`
}

// BatchUnsuppressResult says which addresses were removed, and why the rest stayed.
type BatchUnsuppressResult struct {
	Removed []string `json:"removed"`
	Failed  []struct {
		Email string `json:"email"`
		Code  string `json:"code"`
		Error string `json:"error"`
	} `json:"failed"`
}

// CreateMany suppresses up to 100 addresses. One already suppressed keeps its reason.
func (s *Suppressions) CreateMany(ctx context.Context, emails []string) (*BatchSuppressResult, error) {
	var out BatchSuppressResult
	if err := s.client.do(ctx, "POST", "/v1/suppressions/batch", map[string]any{"emails": emails}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RemoveMany removes up to 100 addresses, each by the same rules as Remove.
// Each succeeds or fails on its own.
func (s *Suppressions) RemoveMany(ctx context.Context, emails []string) (*BatchUnsuppressResult, error) {
	var out BatchUnsuppressResult
	if err := s.client.do(ctx, "POST", "/v1/suppressions/batch/remove", map[string]any{"emails": emails}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CheckRecords is Records with a live DNS check: each record also carries its
// status (ok, missing or wrong) and the value found. While another account
// holds the domain, the answer has a "claim" note.
func (d *Domains) CheckRecords(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	err := d.client.do(ctx, "GET", "/v1/domains/"+esc(id)+"/records?check=true", nil, nil, &out)
	return out, err
}

// ── Campaign drafts and paging ───────────────────────────────────────────────

// CampaignPage is one page of campaigns.
type CampaignPage struct {
	Broadcasts []CampaignSummary `json:"broadcasts"`
	HasMore    bool              `json:"has_more"`
}

// ListPage returns one page of campaigns, newest first (50 by default, up to 100).
func (c *Campaigns) ListPage(ctx context.Context, p CursorParams) (*CampaignPage, error) {
	var out CampaignPage
	if err := c.client.do(ctx, "GET", withQuery("/v1/broadcasts", p.values()), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DraftParams are a draft's fields. Empty fields are left as they are; list a
// field's API name in Clear to set it to null, e.g. []string{"segmentId"}.
// Clearable: name, listId, replyTo, topicId, segmentId, templateId, offerId.
type DraftParams struct {
	Name    string
	ListID  string
	From    string
	ReplyTo string
	Subject string
	HTML    string
	TopicID string
	// SegmentID sends only to the list's contacts matching that segment.
	SegmentID string
	// TemplateID starts the draft from a saved template (id or slug).
	TemplateID string
	// OfferID is a coupon offer: each recipient gets their own code.
	OfferID string
	Clear   []string
	// IdempotencyKey makes a retried CreateDraft safe.
	IdempotencyKey string
}

func (p DraftParams) body() map[string]any {
	body := map[string]any{}
	for k, v := range map[string]string{
		"name": p.Name, "listId": p.ListID, "from": p.From, "replyTo": p.ReplyTo, "subject": p.Subject,
		"html": p.HTML, "topicId": p.TopicID, "segmentId": p.SegmentID, "templateId": p.TemplateID,
		"offerId": p.OfferID,
	} {
		if v != "" {
			body[k] = v
		}
	}
	for _, k := range p.Clear {
		body[k] = nil
	}
	return body
}

// DraftContent is a draft's saved content.
type DraftContent struct {
	ListID           *string `json:"listId"`
	FromAddress      string  `json:"fromAddress"`
	ReplyTo          *string `json:"replyTo"`
	Subject          string  `json:"subject"`
	HTML             string  `json:"html"`
	TopicID          *string `json:"topicId"`
	SegmentID        *string `json:"segmentId"`
	OfferID          *string `json:"offerId,omitempty"`
	SourceTemplateID *string `json:"sourceTemplateId"`
}

// CampaignDraft is a saved, unsent campaign.
type CampaignDraft struct {
	DraftContent
	ID        string  `json:"id"`
	Name      *string `json:"name"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"createdAt"`
}

func (c *Campaigns) draft(ctx context.Context, method, path string, body any, headers map[string]string) (*CampaignDraft, error) {
	var out struct {
		Draft CampaignDraft `json:"draft"`
	}
	if err := c.client.do(ctx, method, path, body, headers, &out); err != nil {
		return nil, err
	}
	return &out.Draft, nil
}

// CreateDraft saves a campaign without sending it. Every field is optional;
// send it later with SendDraft. Get returns its content in Draft.
func (c *Campaigns) CreateDraft(ctx context.Context, p DraftParams) (*CampaignDraft, error) {
	var headers map[string]string
	if p.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": p.IdempotencyKey}
	}
	return c.draft(ctx, "POST", "/v1/broadcasts/drafts", p.body(), headers)
}

// UpdateDraft changes a draft's given fields. 409 once it isn't a draft.
func (c *Campaigns) UpdateDraft(ctx context.Context, id string, p DraftParams) (*CampaignDraft, error) {
	return c.draft(ctx, "PATCH", "/v1/broadcasts/"+esc(id), p.body(), nil)
}

// Duplicate copies any campaign, sent or not, into a new draft.
func (c *Campaigns) Duplicate(ctx context.Context, id string) (*CampaignDraft, error) {
	return c.draft(ctx, "POST", "/v1/broadcasts/"+esc(id)+"/duplicate", nil, nil)
}

// DeleteDraft deletes a draft. A campaign that was scheduled or sent keeps its
// history (409); cancel it instead.
func (c *Campaigns) DeleteDraft(ctx context.Context, id string) error {
	return c.client.do(ctx, "DELETE", "/v1/broadcasts/"+esc(id), nil, nil, nil)
}

// SendDraftParams sends a draft now, or at ScheduledAt (ISO 8601).
type SendDraftParams struct {
	ScheduledAt string
	// IdempotencyKey makes a retried call safe: it can't send the campaign twice.
	IdempotencyKey string
}

// SendDraft sends a draft through the same checks as Create. An incomplete
// draft gets a 400 naming the missing fields, and stays a draft.
func (c *Campaigns) SendDraft(ctx context.Context, id string, p SendDraftParams) (*CreateCampaignResult, error) {
	body := map[string]any{}
	if p.ScheduledAt != "" {
		body["scheduledAt"] = p.ScheduledAt
	}
	var headers map[string]string
	if p.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": p.IdempotencyKey}
	}
	var out CreateCampaignResult
	if err := c.client.do(ctx, "POST", "/v1/broadcasts/"+esc(id)+"/send", body, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ── Account-wide contacts ────────────────────────────────────────────────────

// ListAllContactsParams filters every contact in the account. All optional.
type ListAllContactsParams struct {
	// Email matches part of an address.
	Email  string
	ListID string
	// Unsubscribed, when set, keeps only (un)subscribed contacts.
	Unsubscribed *bool
	CursorParams
}

// AccountContactPage is one page of the account's contacts.
type AccountContactPage struct {
	Contacts []Contact `json:"contacts"`
	HasMore  bool      `json:"has_more"`
}

// ContactDetail is one contact with its lists and topic opt-outs.
type ContactDetail struct {
	Contact
	Lists []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"lists"`
	OptedOutOfTopics []string `json:"optedOutOfTopics"`
}

// AddContactParams creates a contact on no list, or on several (ListIDs, up to 20).
type AddContactParams struct {
	Email     string         `json:"email"`
	FirstName string         `json:"firstName,omitempty"`
	LastName  string         `json:"lastName,omitempty"`
	Phone     string         `json:"phone,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	ListIDs   []string       `json:"listIds,omitempty"`
}

// UpdateContactParams changes a contact. Nil fields are left as they are; the
// Clear fields set one to null. Metadata is merged: a nil value removes that key.
type UpdateContactParams struct {
	FirstName      *string
	ClearFirstName bool
	LastName       *string
	ClearLastName  bool
	Phone          *string
	ClearPhone     bool
	Metadata       map[string]any
	// Unsubscribe unsubscribes the contact. Opting back in is the contact's to do.
	Unsubscribe bool
}

// ListAll returns every contact in the account, newest first (100 by default,
// up to 500). Contacts are referred to by id or email address.
func (c *Contacts) ListAll(ctx context.Context, p ListAllContactsParams) (*AccountContactPage, error) {
	q := p.CursorParams.values()
	if p.Email != "" {
		q.Set("email", p.Email)
	}
	if p.ListID != "" {
		q.Set("listId", p.ListID)
	}
	if p.Unsubscribed != nil {
		q.Set("unsubscribed", strconv.FormatBool(*p.Unsubscribed))
	}
	var out AccountContactPage
	if err := c.client.do(ctx, "GET", withQuery("/v1/contacts", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve returns one contact by id or address.
func (c *Contacts) Retrieve(ctx context.Context, ref string) (*ContactDetail, error) {
	return c.detail(ctx, "GET", "/v1/contacts/"+esc(ref), nil)
}

func (c *Contacts) detail(ctx context.Context, method, path string, body any) (*ContactDetail, error) {
	var out struct {
		Contact ContactDetail `json:"contact"`
	}
	if err := c.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out.Contact, nil
}

// Add creates a contact in the account. An address already there is returned
// with Duplicate set.
func (c *Contacts) Add(ctx context.Context, p AddContactParams) (*Contact, error) {
	var out struct {
		Contact
		Existing *Contact `json:"contact"`
	}
	if err := c.client.do(ctx, "POST", "/v1/contacts", p, nil, &out); err != nil {
		return nil, err
	}
	if out.Existing != nil {
		existing := *out.Existing
		existing.Duplicate = true
		return &existing, nil
	}
	return &out.Contact, nil
}

// Update changes a contact by id or address. Declared properties must match their type.
func (c *Contacts) Update(ctx context.Context, ref string, p UpdateContactParams) (*ContactDetail, error) {
	body := map[string]any{}
	setOrClear(body, "firstName", p.FirstName, p.ClearFirstName)
	setOrClear(body, "lastName", p.LastName, p.ClearLastName)
	setOrClear(body, "phone", p.Phone, p.ClearPhone)
	if p.Metadata != nil {
		body["metadata"] = p.Metadata
	}
	if p.Unsubscribe {
		body["unsubscribed"] = true
	}
	return c.detail(ctx, "PATCH", "/v1/contacts/"+esc(ref), body)
}

// Delete removes a contact from the account and every list. Its suppression record stays.
func (c *Contacts) Delete(ctx context.Context, ref string) error {
	return c.client.do(ctx, "DELETE", "/v1/contacts/"+esc(ref), nil, nil, nil)
}

// AddToList puts a contact on a list. added is false if it was already there.
func (c *Contacts) AddToList(ctx context.Context, ref, listID string) (added bool, err error) {
	var out struct {
		Added bool `json:"added"`
	}
	err = c.client.do(ctx, "POST", "/v1/contacts/"+esc(ref)+"/lists/"+esc(listID), nil, nil, &out)
	return out.Added, err
}

// RemoveFromList takes a contact off a list. It stays in the account.
func (c *Contacts) RemoveFromList(ctx context.Context, ref, listID string) (removed bool, err error) {
	var out struct {
		Removed bool `json:"removed"`
	}
	err = c.client.do(ctx, "DELETE", "/v1/contacts/"+esc(ref)+"/lists/"+esc(listID), nil, nil, &out)
	return out.Removed, err
}

// ContactSegment is a saved segment a contact matches.
type ContactSegment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Segments returns the saved segments the contact matches now.
func (c *Contacts) Segments(ctx context.Context, ref string) ([]ContactSegment, error) {
	var out struct {
		Segments []ContactSegment `json:"segments"`
	}
	err := c.client.do(ctx, "GET", "/v1/contacts/"+esc(ref)+"/segments", nil, nil, &out)
	return out.Segments, err
}

// ── Contact properties and imports ───────────────────────────────────────────

// ContactProperties manages typed contact fields (client.Contacts.Properties).
// A declared field's values must match its type on writes through the API.
type ContactProperties struct{ client *Client }

// ContactProperty is a declared contact field.
type ContactProperty struct {
	ID  string `json:"id"`
	Key string `json:"key"`
	// Type is "string", "number", "boolean" or "date".
	Type        string  `json:"type"`
	Description *string `json:"description"`
	CreatedAt   string  `json:"createdAt"`
}

// CreateContactPropertyParams declares a field. Key and Type are fixed once declared.
type CreateContactPropertyParams struct {
	Key         string `json:"key"`
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

func (p *ContactProperties) one(ctx context.Context, method, path string, body any) (*ContactProperty, error) {
	var out struct {
		Property ContactProperty `json:"property"`
	}
	if err := p.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out.Property, nil
}

// List returns every declared field.
func (p *ContactProperties) List(ctx context.Context) ([]ContactProperty, error) {
	var out struct {
		Properties []ContactProperty `json:"properties"`
	}
	err := p.client.do(ctx, "GET", "/v1/contacts/properties", nil, nil, &out)
	return out.Properties, err
}

// Create declares a field.
func (p *ContactProperties) Create(ctx context.Context, params CreateContactPropertyParams) (*ContactProperty, error) {
	return p.one(ctx, "POST", "/v1/contacts/properties", params)
}

// UpdateDescription changes a field's description (the only part that
// changes). Nil clears it.
func (p *ContactProperties) UpdateDescription(ctx context.Context, id string, description *string) (*ContactProperty, error) {
	return p.one(ctx, "PATCH", "/v1/contacts/properties/"+esc(id), map[string]any{"description": description})
}

// Remove deletes a declaration. Contacts keep their values, now free-form.
func (p *ContactProperties) Remove(ctx context.Context, id string) error {
	return p.client.do(ctx, "DELETE", "/v1/contacts/properties/"+esc(id), nil, nil, nil)
}

// ContactImports lists CSV imports and what came of them (client.Contacts.Imports).
type ContactImports struct{ client *Client }

// ContactImport is one CSV import.
type ContactImport struct {
	ID     string  `json:"id"`
	ListID *string `json:"listId"`
	// Status is "completed" or "failed".
	Status     string `json:"status"`
	Imported   int    `json:"imported"`
	Updated    int    `json:"updated"`
	Duplicates int    `json:"duplicates"`
	Skipped    int    `json:"skipped"`
	CreatedAt  string `json:"createdAt"`
	// Summary is only filled by Get.
	Summary map[string]any `json:"summary,omitempty"`
}

// ContactImportPage is one page of imports.
type ContactImportPage struct {
	Imports []ContactImport `json:"imports"`
	HasMore bool            `json:"has_more"`
}

// List returns imports, newest first (50 by default, up to 100).
func (i *ContactImports) List(ctx context.Context, p CursorParams) (*ContactImportPage, error) {
	var out ContactImportPage
	if err := i.client.do(ctx, "GET", withQuery("/v1/contacts/imports", p.values()), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one import with its full Summary.
func (i *ContactImports) Get(ctx context.Context, id string) (*ContactImport, error) {
	var out struct {
		Import ContactImport `json:"import"`
	}
	if err := i.client.do(ctx, "GET", "/v1/contacts/imports/"+esc(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out.Import, nil
}

// ── Request logs ─────────────────────────────────────────────────────────────

// RequestLogs lists every request made with your API keys in the last 30 days
// (client.RequestLogs): status, timing, and for an error the code and message
// returned. Bodies aren't recorded. Needs a full-access key.
type RequestLogs struct{ client *Client }

// RequestLog is one API request.
type RequestLog struct {
	ID           string  `json:"id"`
	APIKeyID     *string `json:"apiKeyId"`
	Method       string  `json:"method"`
	Path         string  `json:"path"`
	Route        *string `json:"route"`
	Status       int     `json:"status"`
	DurationMs   int     `json:"durationMs"`
	UserAgent    *string `json:"userAgent"`
	IP           *string `json:"ip"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
	CreatedAt    string  `json:"createdAt"`
}

// ListRequestLogsParams filters the log. All optional.
type ListRequestLogsParams struct {
	// Status is an exact code ("422") or a class ("4xx").
	Status   string
	Method   string
	APIKeyID string
	CursorParams
}

// RequestLogPage is one page of the log.
type RequestLogPage struct {
	Data    []RequestLog `json:"data"`
	HasMore bool         `json:"has_more"`
}

// List returns requests, newest first (50 by default, up to 100).
func (r *RequestLogs) List(ctx context.Context, p ListRequestLogsParams) (*RequestLogPage, error) {
	q := p.CursorParams.values()
	if p.Status != "" {
		q.Set("status", p.Status)
	}
	if p.Method != "" {
		q.Set("method", p.Method)
	}
	if p.APIKeyID != "" {
		q.Set("apiKeyId", p.APIKeyID)
	}
	var out RequestLogPage
	if err := r.client.do(ctx, "GET", withQuery("/v1/request-logs", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one request.
func (r *RequestLogs) Get(ctx context.Context, id string) (*RequestLog, error) {
	var out struct {
		Log RequestLog `json:"log"`
	}
	if err := r.client.do(ctx, "GET", "/v1/request-logs/"+esc(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out.Log, nil
}
