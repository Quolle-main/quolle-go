// Package quolle is the official Go client for the Quolle email API.
//
//	client := quolle.New("qle_...")
//	res, err := client.Emails.Send(context.Background(), quolle.SendParams{
//	    From:    "hello@mail.yourdomain.com",
//	    To:      quolle.To("customer@example.com"),
//	    Subject: "Welcome!",
//	    HTML:    "<h1>Thanks for signing up</h1>",
//	})
//	if err != nil { log.Fatal(err) }
//	fmt.Println(res.ID)
package quolle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version is the SDK version, sent in the User-Agent header.
const Version = "1.6.0"

const defaultBaseURL = "https://api.quolle.com"

// Client is the Quolle API client. Create one with New.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	maxRetries int

	// Emails exposes the email operations (Send, SendBatch, Get, Cancel, Reschedule, Attachments, Share).
	Emails *Emails
	// Domains manages sending domains (full-access key).
	Domains *Domains
	// APIKeys manages API keys (full-access key).
	APIKeys *APIKeys
	// Webhooks manages webhook endpoints (full-access key). See VerifyWebhook for incoming deliveries.
	Webhooks *Webhooks
	// Contacts manages contacts, by id or address. Lists are Contacts.Lists.
	Contacts *Contacts
	// Segments manages saved audience rules.
	Segments *Segments
	// Topics manages kinds of mail a contact can opt out of one at a time.
	Topics *Topics
	// Purchases records orders and which campaign earned each.
	Purchases *Purchases
	// Offers manages coupon offers: a code for every campaign recipient.
	Offers *Offers
	// Suppressions manages addresses Quolle won't mail.
	Suppressions *Suppressions
	// Blocklist manages addresses and domains you never want to mail.
	Blocklist *Blocklist
	// Campaigns manages marketing campaigns (the API's /v1/broadcasts).
	Campaigns *Campaigns
	// Automations manages automations: a trigger, then emails, waits and branches.
	Automations *Automations
	// Templates manages email templates.
	Templates *Templates
	// RequestLogs lists every request made with your API keys in the last 30 days.
	RequestLogs *RequestLogs
}

// Option customizes a Client.
type Option func(*Client)

// WithBaseURL overrides the API base URL (default https://api.quolle.com).
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(url, "/") }
}

// WithHTTPClient supplies a custom *http.Client (e.g. with a proxy or timeout).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithMaxRetries sets how many times to retry transient failures (default 3).
func WithMaxRetries(n int) Option {
	return func(c *Client) { c.maxRetries = n }
}

// noRetryCodes are 429s that retrying can't fix: the limit resets at a fixed
// time (midnight UTC, the next billing period), not in seconds. Returned at once
// so the caller can queue the send instead of blocking in a retry loop.
var noRetryCodes = map[string]bool{
	"daily_quota_exceeded":   true,
	"warmup_limit_exceeded":  true,
	"monthly_quota_exceeded": true,
}

// maxRetryWait: a Retry-After longer than this means "not soon"; return the
// error instead of sleeping through it.
const maxRetryWait = 60 * time.Second

// retryAfterTooLong reports whether a Retry-After header asks for longer than
// maxRetryWait.
func retryAfterTooLong(retryAfter string) bool {
	secs, err := strconv.Atoi(strings.TrimSpace(retryAfter))
	return err == nil && time.Duration(secs)*time.Second > maxRetryWait
}

// sleepBackoff waits before the next retry: Retry-After if provided, else
// exponential backoff (0.5s, 1s, 2s, …) capped at 8s with jitter. Respects ctx.
func sleepBackoff(ctx context.Context, attempt int, retryAfter string) {
	var d time.Duration
	if retryAfter != "" {
		if secs, err := strconv.Atoi(strings.TrimSpace(retryAfter)); err == nil && secs >= 0 {
			d = time.Duration(secs) * time.Second
		}
	}
	if d == 0 {
		base := time.Duration(500*(1<<attempt)) * time.Millisecond
		if base > 8*time.Second {
			base = 8 * time.Second
		}
		d = base + time.Duration(rand.Intn(250))*time.Millisecond
	}
	select {
	case <-time.After(d):
	case <-ctx.Done():
	}
}

// New creates a Client. If apiKey is empty, it falls back to the QUOLLE_API_KEY
// environment variable. It panics only if no key can be found.
func New(apiKey string, opts ...Option) *Client {
	if apiKey == "" {
		apiKey = os.Getenv("QUOLLE_API_KEY")
	}
	c := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		maxRetries: 3,
	}
	for _, o := range opts {
		o(c)
	}
	c.Emails = &Emails{client: c}
	c.Domains = &Domains{client: c}
	c.APIKeys = &APIKeys{client: c}
	c.Webhooks = &Webhooks{client: c}
	c.Contacts = &Contacts{
		client:     c,
		Lists:      &ContactLists{client: c},
		Properties: &ContactProperties{client: c},
		Imports:    &ContactImports{client: c},
	}
	c.Segments = &Segments{client: c}
	c.Topics = &Topics{client: c}
	c.Purchases = &Purchases{client: c}
	c.Offers = &Offers{client: c}
	c.Suppressions = &Suppressions{client: c}
	c.Blocklist = &Blocklist{client: c}
	c.Campaigns = &Campaigns{client: c}
	c.Automations = &Automations{client: c}
	c.Templates = &Templates{client: c}
	c.RequestLogs = &RequestLogs{client: c}
	return c
}

// Error is returned when the API responds with a non-2xx status.
type Error struct {
	// StatusCode is the HTTP status code.
	StatusCode int
	// Code is the API's stable, machine-readable error code (e.g.
	// "validation_error", "rate_limit_exceeded", "warmup_limit_exceeded").
	// Branch on this rather than on Message. Empty for transport failures.
	Code string
	// Message is the human-readable error (from the API's "error" field).
	Message string
	// Data holds any extra fields returned alongside "error".
	Data map[string]any
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("quolle: [%d %s] %s", e.StatusCode, e.Code, e.Message)
	}
	return fmt.Sprintf("quolle: [%d] %s", e.StatusCode, e.Message)
}

// do performs an authenticated JSON request. out may be nil.
func (c *Client) do(ctx context.Context, method, path string, body any, headers map[string]string, out any) error {
	var rb *requestBody
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("quolle: encoding request: %w", err)
		}
		rb = &requestBody{data: buf, contentType: "application/json"}
	}
	raw, err := c.send(ctx, method, path, rb, headers, "application/json")
	if err != nil {
		return err
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("quolle: decoding response: %w", err)
		}
	}
	return nil
}

// requestBody is an encoded request body and its Content-Type.
type requestBody struct {
	data        []byte
	contentType string
}

// send performs an authenticated request, with retries, and returns the raw
// response body of a 2xx.
func (c *Client) send(ctx context.Context, method, path string, rb *requestBody, headers map[string]string, accept string) ([]byte, error) {
	if c.apiKey == "" {
		return nil, &Error{Message: "a Quolle API key is required (pass it to New or set QUOLLE_API_KEY)"}
	}

	// Retry safety: a 429 (rate limited — never processed) is always safe to
	// retry. A 5xx/network error is only retried for idempotent methods
	// (GET/DELETE) or when an Idempotency-Key is set, so a POST can't double-send.
	idempotent := method == http.MethodGet || method == http.MethodDelete
	_, hasIdem := headers["Idempotency-Key"]

	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		// A fresh reader over the same bytes for each attempt.
		var reqReader io.Reader
		contentType := "application/json"
		if rb != nil {
			reqReader = bytes.NewReader(rb.data)
			contentType = rb.contentType
		}

		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqReader)
		if err != nil {
			return nil, fmt.Errorf("quolle: building request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Content-Type", contentType)
		req.Header.Set("Accept", accept)
		req.Header.Set("User-Agent", "quolle-go/"+Version)
		for k, v := range headers {
			req.Header.Set(k, v)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = &Error{Message: "network error: " + err.Error()}
			if attempt < c.maxRetries && (idempotent || hasIdem) {
				sleepBackoff(ctx, attempt, "")
				continue
			}
			return nil, lastErr
		}

		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := parseError(resp.StatusCode, raw)
			lastErr = apiErr
			retryable := (resp.StatusCode == 429 && !noRetryCodes[apiErr.Code]) ||
				((resp.StatusCode >= 500 && resp.StatusCode <= 504) && (idempotent || hasIdem))
			if attempt < c.maxRetries && retryable && !retryAfterTooLong(resp.Header.Get("Retry-After")) {
				sleepBackoff(ctx, attempt, resp.Header.Get("Retry-After"))
				continue
			}
			return nil, lastErr
		}
		return raw, nil
	}
	return nil, lastErr
}

func parseError(status int, raw []byte) *Error {
	e := &Error{StatusCode: status, Message: fmt.Sprintf("request failed with status %d", status)}
	var payload map[string]any
	if len(raw) > 0 && json.Unmarshal(raw, &payload) == nil {
		if msg, ok := payload["error"].(string); ok {
			e.Message = msg
			delete(payload, "error")
		}
		if code, ok := payload["code"].(string); ok {
			e.Code = code
			delete(payload, "code")
		}
		e.Data = payload
	}
	return e
}
