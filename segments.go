package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// Segments manages saved audience rules (client.Segments). Use one in a
// campaign with SegmentID. Needs a full-access API key.
type Segments struct{ client *Client }

// Segment is a saved rule and how many contacts it matches now.
type Segment struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Rule      map[string]any `json:"rule"`
	Contacts  int            `json:"contacts"`
	CreatedAt string         `json:"createdAt"`
	UpdatedAt string         `json:"updatedAt"`
}

// SegmentPreview is how many contacts a rule matches, with a few of them.
type SegmentPreview struct {
	Total  int      `json:"total"`
	Sample []string `json:"sample"`
}

// SegmentContacts are the contacts a segment matches now.
type SegmentContacts struct {
	Total    int `json:"total"`
	Contacts []struct {
		ID        string  `json:"id"`
		Email     string  `json:"email"`
		FirstName *string `json:"firstName"`
		LastName  *string `json:"lastName"`
	} `json:"contacts"`
}

// List returns every segment.
func (s *Segments) List(ctx context.Context) ([]Segment, error) {
	var out struct {
		Segments []Segment `json:"segments"`
	}
	err := s.client.do(ctx, "GET", "/v1/segments", nil, nil, &out)
	return out.Segments, err
}

// Create saves a rule. Fields returns what a rule can test.
func (s *Segments) Create(ctx context.Context, name string, rule map[string]any) (*Segment, error) {
	var out Segment
	err := s.client.do(ctx, "POST", "/v1/segments", map[string]any{"name": name, "rule": rule}, nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Update replaces a segment's name and rule.
func (s *Segments) Update(ctx context.Context, id, name string, rule map[string]any) (*Segment, error) {
	var out Segment
	err := s.client.do(ctx, "PUT", "/v1/segments/"+esc(id), map[string]any{"name": name, "rule": rule}, nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove deletes a segment.
func (s *Segments) Remove(ctx context.Context, id string) error {
	return s.client.do(ctx, "DELETE", "/v1/segments/"+esc(id), nil, nil, nil)
}

// Fields returns the fields a rule can test, including your contacts' custom fields.
func (s *Segments) Fields(ctx context.Context) (map[string]any, error) {
	out := map[string]any{}
	err := s.client.do(ctx, "GET", "/v1/segments/fields", nil, nil, &out)
	return out, err
}

// Preview counts what a rule would match, without saving it.
func (s *Segments) Preview(ctx context.Context, rule map[string]any) (*SegmentPreview, error) {
	var out SegmentPreview
	if err := s.client.do(ctx, "POST", "/v1/segments/preview", map[string]any{"rule": rule}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Contacts returns the contacts a segment matches now. limit is optional (0):
// 100 by default, at most 500.
func (s *Segments) Contacts(ctx context.Context, id string, limit int) (*SegmentContacts, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out SegmentContacts
	if err := s.client.do(ctx, "GET", withQuery("/v1/segments/"+esc(id)+"/contacts", q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
