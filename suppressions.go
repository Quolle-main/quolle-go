package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// Suppressions manages addresses Quolle won't mail (client.Suppressions).
// Needs a full-access API key.
type Suppressions struct{ client *Client }

// Suppression is an address Quolle won't mail.
type Suppression struct {
	Email string `json:"email"`
	// Reason is manual, bounce, validation, complaint or unsubscribed.
	Reason string `json:"reason"`
	Detail string `json:"detail"`
	// Removable is false for complaints and unsubscribes: only the recipient can undo those.
	Removable bool   `json:"removable"`
	CreatedAt string `json:"createdAt"`
}

// SuppressionPage is one page of suppressed addresses.
type SuppressionPage struct {
	Data       []Suppression `json:"data"`
	Total      int           `json:"total"`
	NextCursor *string       `json:"nextCursor"`
}

// ListSuppressionsParams filters and pages the list. All optional.
type ListSuppressionsParams struct {
	Email  string
	Reason string
	// Since is ISO 8601.
	Since string
	// Cursor is the previous page's NextCursor.
	Cursor string
	// Limit is 50 by default, at most 100.
	Limit int
}

// List returns one page of suppressed addresses.
func (s *Suppressions) List(ctx context.Context, p ListSuppressionsParams) (*SuppressionPage, error) {
	q := url.Values{}
	for k, v := range map[string]string{"email": p.Email, "reason": p.Reason, "since": p.Since, "cursor": p.Cursor} {
		if v != "" {
			q.Set(k, v)
		}
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	var out SuppressionPage
	if err := s.client.do(ctx, "GET", withQuery("/v1/suppressions", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create stops mailing an address.
func (s *Suppressions) Create(ctx context.Context, email string) (*Suppression, error) {
	var out Suppression
	if err := s.client.do(ctx, "POST", "/v1/suppressions", map[string]string{"email": email}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove mails an address again. Refused for complaints and unsubscribes, and
// limited for bounces.
func (s *Suppressions) Remove(ctx context.Context, email string) error {
	return s.client.do(ctx, "DELETE", "/v1/suppressions/"+esc(email), nil, nil, nil)
}
