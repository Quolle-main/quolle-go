package quolle

import (
	"context"
	"net/url"
)

// Topics manages kinds of mail (product news, offers) a contact can opt out of
// one at a time (client.Topics). Needs a full-access API key.
type Topics struct{ client *Client }

// Topic is a subscription topic.
type Topic struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Position    int     `json:"position"`
	Archived    bool    `json:"archived"`
	// OptedOut is how many people opted out of this topic.
	OptedOut  int    `json:"optedOut"`
	CreatedAt string `json:"createdAt"`
}

// TopicParams creates or changes a topic. Nil fields are left as they are.
type TopicParams struct {
	Name     *string `json:"name,omitempty"`
	Position *int    `json:"position,omitempty"`
	// Archived hides a topic; its opt-outs are kept.
	Archived *bool `json:"archived,omitempty"`
}

// TopicOptOuts is who opted out of a topic.
type TopicOptOuts struct {
	Topic struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"topic"`
	OptOuts []struct {
		Email      string  `json:"email"`
		Name       *string `json:"name"`
		OptedOutAt string  `json:"optedOutAt"`
	} `json:"optOuts"`
}

// List returns the topics; archived ones too when includeArchived is true.
func (t *Topics) List(ctx context.Context, includeArchived bool) ([]Topic, error) {
	q := url.Values{}
	if includeArchived {
		q.Set("includeArchived", "true")
	}
	var out struct {
		Topics []Topic `json:"topics"`
	}
	err := t.client.do(ctx, "GET", withQuery("/v1/topics", q), nil, nil, &out)
	return out.Topics, err
}

// Create adds a topic.
func (t *Topics) Create(ctx context.Context, p TopicParams) (map[string]any, error) {
	out := map[string]any{}
	err := t.client.do(ctx, "POST", "/v1/topics", p, nil, &out)
	return out, err
}

// Update renames, reorders or archives a topic.
func (t *Topics) Update(ctx context.Context, id string, p TopicParams) (map[string]any, error) {
	out := map[string]any{}
	err := t.client.do(ctx, "PATCH", "/v1/topics/"+esc(id), p, nil, &out)
	return out, err
}

// Remove archives a topic. Its opt-outs are kept.
func (t *Topics) Remove(ctx context.Context, id string) error {
	return t.client.do(ctx, "DELETE", "/v1/topics/"+esc(id), nil, nil, nil)
}

// OptOuts returns who opted out of a topic.
func (t *Topics) OptOuts(ctx context.Context, id string) (*TopicOptOuts, error) {
	var out TopicOptOuts
	if err := t.client.do(ctx, "GET", "/v1/topics/"+esc(id)+"/opt-outs", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
