package quolle

import (
	"context"
	"net/url"
	"strconv"
)

// ContactLists manages contact lists (client.Contacts.Lists). Needs a full-access API key.
type ContactLists struct{ client *Client }

// ContactList is a contact list.
type ContactList struct {
	ID                  string  `json:"id"`
	Name                string  `json:"name"`
	ContactCount        int     `json:"contactCount"`
	DoubleOptIn         bool    `json:"doubleOptIn"`
	DoubleOptInFrom     *string `json:"doubleOptInFrom"`
	DoubleOptInRedirect *string `json:"doubleOptInRedirect"`
	CreatedAt           string  `json:"createdAt"`
}

// UpdateListParams changes a list. Nil fields are left as they are; the Clear
// fields remove a value.
type UpdateListParams struct {
	Name *string
	// DoubleOptIn sends new contacts a confirmation email; they stay pending until they click it.
	DoubleOptIn *bool
	// DoubleOptInFrom is the sender of the confirmation email, e.g. "Acme <hello@mail.acme.com>".
	DoubleOptInFrom      *string
	ClearDoubleOptInFrom bool
	// DoubleOptInRedirect is where the confirmation link lands.
	DoubleOptInRedirect      *string
	ClearDoubleOptInRedirect bool
}

// SignupForm is a list's website sign-up form.
type SignupForm struct {
	Enabled     bool     `json:"enabled"`
	Key         *string  `json:"key"`
	Endpoint    *string  `json:"endpoint"`
	Origins     []string `json:"origins"`
	RedirectURL *string  `json:"redirectUrl"`
	DoubleOptIn bool     `json:"doubleOptIn"`
	EmbedHTML   *string  `json:"embedHtml"`
}

// SignupFormParams turns a sign-up form on or off.
type SignupFormParams struct {
	Enabled bool
	// Origins limits which sites may post to the form. Empty means any.
	Origins          []string
	RedirectURL      *string
	ClearRedirectURL bool
	// Rotate issues a new form key; the old endpoint stops accepting sign-ups.
	Rotate bool
}

// List returns every list, with how many contacts it has.
func (l *ContactLists) List(ctx context.Context) ([]ContactList, error) {
	var out struct {
		Lists []ContactList `json:"lists"`
	}
	err := l.client.do(ctx, "GET", "/v1/contacts/lists", nil, nil, &out)
	return out.Lists, err
}

// Create makes a list.
func (l *ContactLists) Create(ctx context.Context, name string) (*ContactList, error) {
	var out ContactList
	if err := l.client.do(ctx, "POST", "/v1/contacts/lists", map[string]string{"name": name}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update renames a list, or turns double opt-in on or off.
func (l *ContactLists) Update(ctx context.Context, id string, p UpdateListParams) (*ContactList, error) {
	body := map[string]any{}
	if p.Name != nil {
		body["name"] = *p.Name
	}
	if p.DoubleOptIn != nil {
		body["doubleOptIn"] = *p.DoubleOptIn
	}
	setOrClear(body, "doubleOptInFrom", p.DoubleOptInFrom, p.ClearDoubleOptInFrom)
	setOrClear(body, "doubleOptInRedirect", p.DoubleOptInRedirect, p.ClearDoubleOptInRedirect)
	var out ContactList
	if err := l.client.do(ctx, "PATCH", "/v1/contacts/lists/"+esc(id), body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove deletes a list. Its contacts stay on the account.
func (l *ContactLists) Remove(ctx context.Context, id string) error {
	return l.client.do(ctx, "DELETE", "/v1/contacts/lists/"+esc(id), nil, nil, nil)
}

// SignupForm returns the list's website sign-up form.
func (l *ContactLists) SignupForm(ctx context.Context, id string) (*SignupForm, error) {
	var out SignupForm
	if err := l.client.do(ctx, "GET", "/v1/contacts/lists/"+esc(id)+"/signup-form", nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SetSignupForm turns the sign-up form on or off, limits which sites may post
// to it, or rotates its key.
func (l *ContactLists) SetSignupForm(ctx context.Context, id string, p SignupFormParams) (*SignupForm, error) {
	body := map[string]any{"enabled": p.Enabled}
	if p.Origins != nil {
		body["origins"] = p.Origins
	}
	setOrClear(body, "redirectUrl", p.RedirectURL, p.ClearRedirectURL)
	if p.Rotate {
		body["rotate"] = true
	}
	var out SignupForm
	if err := l.client.do(ctx, "PUT", "/v1/contacts/lists/"+esc(id)+"/signup-form", body, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Contacts manages contacts (client.Contacts). A contact belongs to the
// account, once per address; lists group them. Needs a full-access API key.
type Contacts struct {
	client *Client
	// Lists manages the lists themselves.
	Lists *ContactLists
	// Properties manages typed contact fields.
	Properties *ContactProperties
	// Imports lists CSV imports and what came of them.
	Imports *ContactImports
}

// Contact is a contact.
type Contact struct {
	ID           string         `json:"id"`
	Email        string         `json:"email"`
	FirstName    *string        `json:"firstName"`
	LastName     *string        `json:"lastName"`
	Phone        *string        `json:"phone,omitempty"`
	Metadata     map[string]any `json:"metadata"`
	Unsubscribed bool           `json:"unsubscribed"`
	// OptInStatus is "confirmed", or "pending" until a double opt-in confirmation is clicked.
	OptInStatus string `json:"optInStatus"`
	CreatedAt   string `json:"createdAt"`
	// Duplicate is set by Create when the address was already on that list:
	// nothing changed, and the existing contact is returned.
	Duplicate bool `json:"duplicate,omitempty"`
	// Warning is set by Create when the domain looks misspelled (e.g. gamil.com).
	Warning *ContactWarning `json:"warning,omitempty"`
}

// ContactWarning flags a likely mistyped address. The contact is still created.
type ContactWarning struct {
	Code       string `json:"code"` // "possible_typo"
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
	// Confidence is "certain" for a known misspelling.
	Confidence string `json:"confidence"`
}

// ContactPage is one page of a list's contacts.
type ContactPage struct {
	Contacts   []Contact `json:"contacts"`
	Pagination struct {
		Total int `json:"total"`
		Page  int `json:"page"`
		Limit int `json:"limit"`
		Pages int `json:"pages"`
	} `json:"pagination"`
}

// CreateContactParams adds a contact. Metadata holds custom fields, usable in
// segments and merge tags.
type CreateContactParams struct {
	Email     string         `json:"email"`
	FirstName string         `json:"firstName,omitempty"`
	LastName  string         `json:"lastName,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// ImportParams imports a CSV with an email column.
type ImportParams struct {
	// CSV is the file's contents.
	CSV []byte
	// Filename defaults to contacts.csv.
	Filename string
	// Consent says how these people agreed to hear from you: "signup_form",
	// "customers", "event" or "other_opt_in". Required: bought, rented or
	// scraped lists can't be imported.
	Consent string
	// Typos: known misspelled domains are skipped ("skip", the default),
	// corrected ("fix") or kept ("keep").
	Typos string
}

// ImportResult is what an import did.
type ImportResult struct {
	Imported     int                 `json:"imported"`
	Skipped      int                 `json:"skipped"`
	Duplicates   int                 `json:"duplicates"`
	Updated      int                 `json:"updated"`
	NoMailServer int                 `json:"noMailServer"`
	Suppressed   int                 `json:"suppressed"`
	Blocklisted  int                 `json:"blocklisted"`
	TyposSkipped int                 `json:"typosSkipped"`
	TyposFixed   int                 `json:"typosFixed"`
	Errors       []any               `json:"errors"`
	CustomFields []map[string]string `json:"customFields"`
	Message      string              `json:"message"`
}

// List returns one page of a list's contacts, newest first. page and limit
// are optional (0): 100 a page by default, at most 500.
func (c *Contacts) List(ctx context.Context, listID string, page, limit int) (*ContactPage, error) {
	q := url.Values{}
	if page > 0 {
		q.Set("page", strconv.Itoa(page))
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out ContactPage
	if err := c.client.do(ctx, "GET", withQuery("/v1/contacts/"+esc(listID), q), nil, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create adds a contact to a list. An address already on the account but not
// on this list is added to it. One already on this list is left as it is and
// returned with Duplicate set.
func (c *Contacts) Create(ctx context.Context, listID string, p CreateContactParams) (*Contact, error) {
	// A contact the call added comes back as itself; one already on the list
	// as {"duplicate": true, "contact": {...}}. Both become a Contact.
	var out struct {
		Contact
		Existing *Contact `json:"contact"`
	}
	if err := c.client.do(ctx, "POST", "/v1/contacts/"+esc(listID), p, nil, &out); err != nil {
		return nil, err
	}
	if out.Existing != nil {
		existing := *out.Existing
		existing.Duplicate = true
		return &existing, nil
	}
	return &out.Contact, nil
}

// Remove takes a contact off a list.
func (c *Contacts) Remove(ctx context.Context, listID, contactID string) error {
	return c.client.do(ctx, "DELETE", "/v1/contacts/"+esc(listID)+"/"+esc(contactID), nil, nil, nil)
}

// ResendConfirmation sends a pending contact's double opt-in confirmation again.
func (c *Contacts) ResendConfirmation(ctx context.Context, listID, contactID string) error {
	return c.client.do(ctx, "POST", "/v1/contacts/"+esc(listID)+"/"+esc(contactID)+"/resend-confirmation", nil, nil, nil)
}

// Import uploads a CSV into a list. Extra columns become custom fields.
//
//	csv, _ := os.ReadFile("customers.csv")
//	res, err := client.Contacts.Import(ctx, listID, quolle.ImportParams{CSV: csv, Consent: "customers"})
func (c *Contacts) Import(ctx context.Context, listID string, p ImportParams) (*ImportResult, error) {
	if p.Consent == "" {
		return nil, &Error{Message: "Consent is required: signup_form, customers, event or other_opt_in"}
	}
	name := p.Filename
	if name == "" {
		name = "contacts.csv"
	}
	form := &Form{
		Fields: map[string]string{"consent": p.Consent},
		Files:  []FormFile{{Field: "file", Filename: name, ContentType: "text/csv", Content: p.CSV}},
	}
	if p.Typos != "" {
		form.Fields["typos"] = p.Typos
	}
	var out ImportResult
	if err := c.client.Call(ctx, "POST", "/v1/contacts/"+esc(listID)+"/import", CallOptions{Form: form}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// setOrClear sets body[key] to *v, or to null when clear is true.
func setOrClear(body map[string]any, key string, v *string, clear bool) {
	if clear {
		body[key] = nil
	} else if v != nil {
		body[key] = *v
	}
}
