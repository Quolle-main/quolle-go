package quolle

import (
	"context"
	"net/url"
)

// Templates manages email templates (client.Templates). Send with one by
// passing its slug as SendParams.Template. Needs a full-access API key.
type Templates struct{ client *Client }

// Template is an email template. List leaves out Body and TextBody.
type Template struct {
	ID       string  `json:"id"`
	Slug     string  `json:"slug"`
	Name     string  `json:"name"`
	Subject  string  `json:"subject"`
	Body     string  `json:"body,omitempty"`
	TextBody *string `json:"textBody,omitempty"`
	// Layout is a layout's slug, or nil.
	Layout    *string `json:"layout"`
	Draft     bool    `json:"draft"`
	CreatedAt string  `json:"createdAt"`
	UpdatedAt string  `json:"updatedAt"`
}

// CreateTemplateParams creates a template. Body is Handlebars, checked when
// saved so a broken one can't reach a send.
type CreateTemplateParams struct {
	// Slug is lower-case letters, digits and dashes: what you send with.
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	TextBody string `json:"textBody,omitempty"`
	// Layout is a layout's slug.
	Layout string `json:"layout,omitempty"`
	// Draft templates can't be sent.
	Draft bool `json:"draft,omitempty"`
}

// UpdateTemplateParams changes a template. Empty fields are left as they are;
// the Clear fields remove a value.
type UpdateTemplateParams struct {
	Slug          string
	Name          string
	Subject       string
	Body          string
	TextBody      string
	ClearTextBody bool
	Layout        string
	ClearLayout   bool
	Draft         *bool
}

// TemplateVersion is one saved version of a template. Body is only in Version.
type TemplateVersion struct {
	ID            string  `json:"id"`
	VersionNumber int     `json:"versionNumber"`
	Name          string  `json:"name"`
	Subject       string  `json:"subject"`
	Body          string  `json:"body,omitempty"`
	TextBody      *string `json:"textBody,omitempty"`
	CreatedAt     string  `json:"createdAt"`
}

func templatePath(id string) string { return "/v1/templates/" + esc(id) }

// List returns every template, without the bodies.
func (t *Templates) List(ctx context.Context) ([]Template, error) {
	var out struct {
		Templates []Template `json:"templates"`
	}
	err := t.client.do(ctx, "GET", "/v1/templates", nil, nil, &out)
	return out.Templates, err
}

// Create makes a template.
func (t *Templates) Create(ctx context.Context, p CreateTemplateParams) (*Template, error) {
	return t.one(ctx, "POST", "/v1/templates", p)
}

// Get returns one template, with its body.
func (t *Templates) Get(ctx context.Context, id string) (*Template, error) {
	return t.one(ctx, "GET", templatePath(id), nil)
}

// Update changes a template. Each save keeps the previous version.
func (t *Templates) Update(ctx context.Context, id string, p UpdateTemplateParams) (*Template, error) {
	body := map[string]any{}
	for k, v := range map[string]string{"slug": p.Slug, "name": p.Name, "subject": p.Subject, "body": p.Body} {
		if v != "" {
			body[k] = v
		}
	}
	if p.ClearTextBody {
		body["textBody"] = nil
	} else if p.TextBody != "" {
		body["textBody"] = p.TextBody
	}
	if p.ClearLayout {
		body["layout"] = nil
	} else if p.Layout != "" {
		body["layout"] = p.Layout
	}
	if p.Draft != nil {
		body["draft"] = *p.Draft
	}
	return t.one(ctx, "PUT", templatePath(id), body)
}

// Remove deletes a template.
func (t *Templates) Remove(ctx context.Context, id string) error {
	return t.client.do(ctx, "DELETE", templatePath(id), nil, nil, nil)
}

// Versions returns the version history, newest first.
func (t *Templates) Versions(ctx context.Context, id string) ([]TemplateVersion, error) {
	var out struct {
		Versions []TemplateVersion `json:"versions"`
	}
	err := t.client.do(ctx, "GET", templatePath(id)+"/versions", nil, nil, &out)
	return out.Versions, err
}

// Version returns one past version, with its body.
func (t *Templates) Version(ctx context.Context, id, versionID string) (*TemplateVersion, error) {
	var out struct {
		Version TemplateVersion `json:"version"`
	}
	if err := t.client.do(ctx, "GET", templatePath(id)+"/versions/"+esc(versionID), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out.Version, nil
}

// Stats returns how mail sent with this template performed between from and
// to (ISO 8601, both optional).
func (t *Templates) Stats(ctx context.Context, id, from, to string) (map[string]any, error) {
	out := map[string]any{}
	err := t.client.do(ctx, "GET", withQuery(templatePath(id)+"/stats", dateRange(from, to)), nil, nil, &out)
	return out, err
}

// Timeseries returns the same figures over time.
func (t *Templates) Timeseries(ctx context.Context, id, from, to string) (map[string]any, error) {
	out := map[string]any{}
	err := t.client.do(ctx, "GET", withQuery(templatePath(id)+"/stats/timeseries", dateRange(from, to)), nil, nil, &out)
	return out, err
}

func (t *Templates) one(ctx context.Context, method, path string, body any) (*Template, error) {
	var out struct {
		Template Template `json:"template"`
	}
	if err := t.client.do(ctx, method, path, body, nil, &out); err != nil {
		return nil, err
	}
	return &out.Template, nil
}

func dateRange(from, to string) url.Values {
	q := url.Values{}
	if from != "" {
		q.Set("from", from)
	}
	if to != "" {
		q.Set("to", to)
	}
	return q
}
