package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// Campaigns manages marketing campaigns to a contact list (client.Campaigns);
// the API's /v1/broadcasts routes. They need a marketing plan and an approved
// account. Unsubscribed, bounced and complained addresses, and topic opt-outs,
// are left out automatically. Needs a full-access API key.
type Campaigns struct{ client *Client }

// CampaignParams is a campaign's message and audience.
type CampaignParams struct {
	ListID  string `json:"listId"`
	From    string `json:"from"`
	Subject string `json:"subject"`
	HTML    string `json:"html"`
	Name    string `json:"name,omitempty"`
	ReplyTo string `json:"replyTo,omitempty"`
	// TopicID leaves out people who opted out of that topic.
	TopicID string `json:"topicId,omitempty"`
	// SegmentID sends only to the list's contacts matching that segment.
	SegmentID string `json:"segmentId,omitempty"`
	// OfferID is a coupon offer (client.Offers): each recipient gets their own
	// code, shown where the message has {{offerCode}}.
	OfferID string `json:"offerId,omitempty"`
}

// CreateCampaignParams sends a campaign now, or at ScheduledAt.
type CreateCampaignParams struct {
	CampaignParams
	// ScheduledAt is ISO 8601. Empty sends now.
	ScheduledAt string `json:"scheduledAt,omitempty"`
	// TemplateID records the saved template it started from (see
	// FromTemplate). The HTML passed is what's sent.
	TemplateID string `json:"templateId,omitempty"`
	// IdempotencyKey makes a retried call safe: it can't send the campaign twice.
	IdempotencyKey string `json:"-"`
}

// TestCampaignParams sends one test copy.
type TestCampaignParams struct {
	CampaignParams
	// To is an address on your account or team.
	To string `json:"to"`
}

// CreateCampaignResult is a campaign that is sending or scheduled.
type CreateCampaignResult struct {
	ID string `json:"id"`
	// Status is "sending" or "scheduled".
	Status              string `json:"status"`
	RecipientCount      int    `json:"recipientCount,omitempty"`
	ScheduledAt         string `json:"scheduledAt,omitempty"`
	EstimatedRecipients int    `json:"estimatedRecipients,omitempty"`
}

// CampaignHold says why a campaign is held, or why a due scheduled one
// hasn't gone out yet. A campaign is held when something stops it part-way
// through; the people it hasn't reached wait. Resumable: your account stopped
// it (an unpaid or lapsed marketing plan, a plan limit, a sending domain that
// stopped verifying) and Campaigns.Resume sends the rest once that's dealt
// with. Otherwise Quolle stopped it (spam complaints, bounces, a failed test
// batch) and support resumes it; Cancel still works.
type CampaignHold struct {
	// Code is e.g. "subscription_past_due", "plan_limit_exceeded",
	// "domain_not_verified", "account_paused", "test_batch_failed".
	Code      string  `json:"code"`
	Message   *string `json:"message"`
	Resumable bool    `json:"resumable"`
}

// CampaignSummary is one campaign in List.
type CampaignSummary struct {
	ID      string  `json:"id"`
	Name    *string `json:"name"`
	Subject string  `json:"subject"`
	// Status is "draft", "scheduled", "sending", "sent", "cancelled" or "held".
	Status string `json:"status"`
	// Hold is set while it's held, or due but waiting.
	Hold        *CampaignHold `json:"hold"`
	From        string        `json:"from"`
	ScheduledAt *string       `json:"scheduledAt"`
	SentAt      *string       `json:"sentAt"`
	CreatedAt   string        `json:"createdAt"`
	Recipients  int           `json:"recipients"`
	Delivered   int           `json:"delivered"`
	Bounced     int           `json:"bounced"`
	Opened      int           `json:"opened"`
}

// CampaignRecipient is one recipient in a Campaign.
type CampaignRecipient struct {
	Email       string  `json:"email"`
	Status      string  `json:"status"`
	SkipReason  *string `json:"skipReason"`
	OpenedAt    *string `json:"openedAt"`
	ClickedAt   *string `json:"clickedAt"`
	OpensCount  int     `json:"opensCount"`
	ClicksCount int     `json:"clicksCount"`
}

// Campaign is one campaign with its stats, dispatch outcome and recipients.
type Campaign struct {
	ID      string  `json:"id"`
	Name    *string `json:"name"`
	Subject string  `json:"subject"`
	From    string  `json:"from"`
	// Status is "draft", "scheduled", "sending", "sent", "cancelled" or "held".
	Status string `json:"status"`
	// Hold is set while it's held, or due but waiting.
	Hold *CampaignHold `json:"hold"`
	// SourceTemplate is the saved template it started from, if any.
	SourceTemplate *CampaignSourceTemplate `json:"sourceTemplate"`
	ScheduledAt    *string                 `json:"scheduledAt"`
	SentAt         *string                 `json:"sentAt"`
	CreatedAt      string                  `json:"createdAt"`
	Stats          map[string]any          `json:"stats"`
	Dispatch       map[string]any          `json:"dispatch"`
	Recipients     []CampaignRecipient     `json:"recipients"`
	// Draft is a draft's saved content, set only while it is a draft.
	Draft *DraftContent `json:"draft,omitempty"`
	// Offer is the coupon offer it handed out, if any.
	Offer *CampaignOffer `json:"offer,omitempty"`
	// Revenue is what it earned; nil for a draft.
	Revenue *CampaignRevenue `json:"revenue,omitempty"`
}

// CampaignOffer is the coupon offer a campaign hands out.
type CampaignOffer struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Kind        string  `json:"kind"`
}

// CampaignPreflight is the result of checking a campaign before sending.
type CampaignPreflight struct {
	// OK is false when any issue is "blocking": the campaign would be refused.
	OK     bool `json:"ok"`
	Issues []struct {
		Code     string `json:"code"`
		Severity string `json:"severity"`
		Message  string `json:"message"`
		Fix      string `json:"fix"`
	} `json:"issues"`
}

// CampaignAudience is how many people a campaign would reach.
type CampaignAudience struct {
	RecipientCount int      `json:"recipientCount"`
	Sample         []string `json:"sample"`
	Note           string   `json:"note"`
}

// ListRecipientsParams filters and pages a campaign's recipients. All optional.
type ListRecipientsParams struct {
	// Filter is all, delivered, opened, not_opened, clicked, bounced, unsubscribed or skipped.
	Filter string
	// Q searches by address.
	Q      string
	Cursor string
	// Limit is 100 by default, at most 500.
	Limit int
}

// RecipientPage is one page of a campaign's recipients.
type RecipientPage struct {
	Recipients []map[string]any `json:"recipients"`
	NextCursor *string          `json:"nextCursor"`
	Total      int              `json:"total"`
}

// List returns campaigns, newest first, with delivery and engagement counts.
func (c *Campaigns) List(ctx context.Context) ([]CampaignSummary, error) {
	var out struct {
		Broadcasts []CampaignSummary `json:"broadcasts"`
	}
	err := c.client.do(ctx, "GET", "/v1/broadcasts", nil, nil, &out)
	return out.Broadcasts, err
}

// Create sends a campaign now, or at ScheduledAt.
func (c *Campaigns) Create(ctx context.Context, p CreateCampaignParams) (*CreateCampaignResult, error) {
	var headers map[string]string
	if p.IdempotencyKey != "" {
		headers = map[string]string{"Idempotency-Key": p.IdempotencyKey}
	}
	var out CreateCampaignResult
	if err := c.client.do(ctx, "POST", "/v1/broadcasts", p, headers, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get returns one campaign.
func (c *Campaigns) Get(ctx context.Context, id string) (*Campaign, error) {
	var out Campaign
	if err := c.client.do(ctx, "GET", "/v1/broadcasts/"+esc(id), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel stops a draft, scheduled, sending or held campaign.
func (c *Campaigns) Cancel(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	err := c.client.do(ctx, "POST", "/v1/broadcasts/"+esc(id)+"/cancel", nil, nil, &out)
	return out, err
}

// CampaignSourceTemplate is the saved template a campaign started from.
type CampaignSourceTemplate struct {
	ID      string  `json:"id"`
	Name    *string `json:"name"`
	Version *int    `json:"version"`
}

// ResumeResult is a resumed campaign.
type ResumeResult struct {
	Message string `json:"message"`
	// Remaining is how many people it still has to reach.
	Remaining int `json:"remaining"`
}

// Resume sends the rest of a campaign your account stopped part-way
// (Hold.Resumable): once the marketing plan is paid or upgraded, or the
// sending domain verifies again. The plan, limits and domain are checked
// again for everyone still waiting; if one still stands it returns an *Error
// with that Code (e.g. "subscription_past_due"). A campaign Quolle held
// returns a 403: contact support, or Cancel it.
func (c *Campaigns) Resume(ctx context.Context, id string) (*ResumeResult, error) {
	var out ResumeResult
	if err := c.client.do(ctx, "POST", "/v1/broadcasts/"+esc(id)+"/resume", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CampaignLink is one link readers clicked.
type CampaignLink struct {
	// URL is scheme, host and path: query strings don't split a link.
	URL string `json:"url"`
	// Label is the link's words in the campaign, when found.
	Label *string `json:"label"`
	// Clicks counts every click, repeats included.
	Clicks int `json:"clicks"`
	// People clicked it at least once.
	People         int    `json:"people"`
	FirstClickedAt string `json:"firstClickedAt"`
	LastClickedAt  string `json:"lastClickedAt"`
}

// CampaignLinks is which links a campaign's readers clicked.
type CampaignLinks struct {
	// Links are most clicked first, up to 100.
	Links  []CampaignLink `json:"links"`
	People int            `json:"people"`
	Clicks int            `json:"clicks"`
	// Since is when per-link recording began for this campaign; nil if none.
	Since *string `json:"since"`
}

// Links returns which links readers clicked, named by their words in the campaign.
func (c *Campaigns) Links(ctx context.Context, id string) (*CampaignLinks, error) {
	var out CampaignLinks
	if err := c.client.do(ctx, "GET", "/v1/broadcasts/"+esc(id)+"/links", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ReportParams picks the report's format and time zone.
type ReportParams struct {
	// Format is "pdf" (the default) or "xlsx", which adds every recipient (up to 50,000).
	Format string
	// TZ is an IANA time zone for the report's times. Default Africa/Lagos.
	TZ string
}

// Report returns the campaign report as file bytes: results, clicks per link
// and timing. Limited to 30 reports an hour per account.
//
//	pdf, err := client.Campaigns.Report(ctx, id, quolle.ReportParams{})
//	os.WriteFile("report.pdf", pdf, 0o644)
func (c *Campaigns) Report(ctx context.Context, id string, p ReportParams) ([]byte, error) {
	q := url.Values{}
	if p.Format != "" {
		q.Set("format", p.Format)
	}
	if p.TZ != "" {
		q.Set("tz", p.TZ)
	}
	return c.client.CallBytes(ctx, "GET", "/v1/broadcasts/"+esc(id)+"/report", CallOptions{Query: q})
}

// TemplateForCampaign is a saved template, ready to start a campaign from.
type TemplateForCampaign struct {
	TemplateID string `json:"templateId"`
	Name       string `json:"name"`
	Version    *int   `json:"version"`
	Draft      bool   `json:"draft"`
	Subject    string `json:"subject"`
	// HTML has the template's layout wrapped around it. Merge tags are left as written.
	HTML string `json:"html"`
	// UnknownFields are merge tags no contact has: the preflight would block them.
	UnknownFields []string `json:"unknownFields"`
}

// FromTemplate returns a saved template's subject and HTML, to start a
// campaign from. Set CreateCampaignParams.TemplateID to record where it came from.
func (c *Campaigns) FromTemplate(ctx context.Context, templateID string) (*TemplateForCampaign, error) {
	var out TemplateForCampaign
	if err := c.client.do(ctx, "GET", "/v1/broadcasts/from-template/"+esc(templateID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Preflight checks a campaign before sending: an unverified From domain, an
// unknown merge tag, and so on.
func (c *Campaigns) Preflight(ctx context.Context, p CampaignParams) (*CampaignPreflight, error) {
	var out CampaignPreflight
	if err := c.client.do(ctx, "POST", "/v1/broadcasts/preflight", p, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Preview counts how many people a campaign would actually reach. topicID and
// segmentID are optional ("").
func (c *Campaigns) Preview(ctx context.Context, listID, topicID, segmentID string) (*CampaignAudience, error) {
	body := map[string]any{"listId": listID}
	if topicID != "" {
		body["topicId"] = topicID
	}
	if segmentID != "" {
		body["segmentId"] = segmentID
	}
	var out CampaignAudience
	if err := c.client.do(ctx, "POST", "/v1/broadcasts/preview", body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Test sends one test copy.
func (c *Campaigns) Test(ctx context.Context, p TestCampaignParams) (map[string]any, error) {
	out := map[string]any{}
	err := c.client.do(ctx, "POST", "/v1/broadcasts/test", p, nil, &out)
	return out, err
}

// Recipients returns a campaign's recipients, filtered and paged.
func (c *Campaigns) Recipients(ctx context.Context, id string, p ListRecipientsParams) (*RecipientPage, error) {
	q := url.Values{}
	for k, v := range map[string]string{"filter": p.Filter, "q": p.Q, "cursor": p.Cursor} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out RecipientPage
	if err := c.client.do(ctx, "GET", withQuery("/v1/broadcasts/"+esc(id)+"/recipients", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Recipient returns one recipient's activity on a campaign.
func (c *Campaigns) Recipient(ctx context.Context, id, recipientID string) (map[string]any, error) {
	out := map[string]any{}
	err := c.client.do(ctx, "GET", "/v1/broadcasts/"+esc(id)+"/recipients/"+esc(recipientID), nil, nil, &out)
	return out, err
}

// ExportRecipients returns a campaign's recipients as CSV, e.g. filter
// "not_opened" for a resend list. filter is optional ("").
func (c *Campaigns) ExportRecipients(ctx context.Context, id, filter string) (string, error) {
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	return c.client.CallText(ctx, "GET", "/v1/broadcasts/"+esc(id)+"/recipients/export", CallOptions{Query: q})
}

// SendTimeInsights reports when your marketing mail gets opened, by day and
// hour. campaignID, days and tz are optional ("", 0, "").
func (c *Campaigns) SendTimeInsights(ctx context.Context, campaignID string, days int, tz string) (map[string]any, error) {
	q := url.Values{}
	if campaignID != "" {
		q.Set("campaignId", campaignID)
	}
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	if tz != "" {
		q.Set("tz", tz)
	}
	out := map[string]any{}
	err := c.client.do(ctx, "GET", withQuery("/v1/broadcasts/insights/send-time", q), nil, nil, &out)
	return out, err
}

// PlanUsage returns marketing plan, contact and monthly send usage.
func (c *Campaigns) PlanUsage(ctx context.Context) (map[string]any, error) {
	out := map[string]any{}
	err := c.client.do(ctx, "GET", "/v1/broadcasts/plan/usage", nil, nil, &out)
	return out, err
}
