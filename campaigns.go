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
}

// CreateCampaignParams sends a campaign now, or at ScheduledAt.
type CreateCampaignParams struct {
	CampaignParams
	// ScheduledAt is ISO 8601. Empty sends now.
	ScheduledAt string `json:"scheduledAt,omitempty"`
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

// CampaignSummary is one campaign in List.
type CampaignSummary struct {
	ID          string  `json:"id"`
	Name        *string `json:"name"`
	Subject     string  `json:"subject"`
	Status      string  `json:"status"`
	From        string  `json:"from"`
	ScheduledAt *string `json:"scheduledAt"`
	SentAt      *string `json:"sentAt"`
	CreatedAt   string  `json:"createdAt"`
	Recipients  int     `json:"recipients"`
	Delivered   int     `json:"delivered"`
	Bounced     int     `json:"bounced"`
	Opened      int     `json:"opened"`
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
	ID          string              `json:"id"`
	Name        *string             `json:"name"`
	Subject     string              `json:"subject"`
	From        string              `json:"from"`
	Status      string              `json:"status"`
	ScheduledAt *string             `json:"scheduledAt"`
	SentAt      *string             `json:"sentAt"`
	CreatedAt   string              `json:"createdAt"`
	Stats       map[string]any      `json:"stats"`
	Dispatch    map[string]any      `json:"dispatch"`
	Recipients  []CampaignRecipient `json:"recipients"`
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

// Cancel stops a draft, scheduled or sending campaign.
func (c *Campaigns) Cancel(ctx context.Context, id string) (map[string]any, error) {
	out := map[string]any{}
	err := c.client.do(ctx, "POST", "/v1/broadcasts/"+esc(id)+"/cancel", nil, nil, &out)
	return out, err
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
