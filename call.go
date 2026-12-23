package quolle

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"strings"
)

// CallOptions configures Client.Call and Client.CallText.
type CallOptions struct {
	// Body is sent as JSON.
	Body any
	// Form is sent as multipart/form-data instead of Body.
	Form *Form
	// Query becomes the query string.
	Query url.Values
	// Headers are extra request headers.
	Headers map[string]string
}

// Form is a multipart/form-data body: text fields and files.
type Form struct {
	Fields map[string]string
	Files  []FormFile
}

// FormFile is one file in a Form.
type FormFile struct {
	Field       string
	Filename    string
	ContentType string
	Content     []byte
}

// Call reaches any API route with the same authentication, retries and errors
// as every other method, decoding the JSON response into out (which may be nil).
//
//	var usage map[string]any
//	err := client.Call(ctx, "GET", "/v1/usage", quolle.CallOptions{}, &usage)
func (c *Client) Call(ctx context.Context, method, path string, opts CallOptions, out any) error {
	raw, err := c.call(ctx, method, path, opts, "application/json")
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

// CallText is Call for routes that answer with text, such as a CSV export.
func (c *Client) CallText(ctx context.Context, method, path string, opts CallOptions) (string, error) {
	raw, err := c.call(ctx, method, path, opts, "text/csv, text/plain, */*")
	return string(raw), err
}

// CallBytes is Call for routes that answer with a file, such as a PDF.
func (c *Client) CallBytes(ctx context.Context, method, path string, opts CallOptions) ([]byte, error) {
	return c.call(ctx, method, path, opts, "*/*")
}

func (c *Client) call(ctx context.Context, method, path string, opts CallOptions, accept string) ([]byte, error) {
	if len(opts.Query) > 0 {
		path += "?" + opts.Query.Encode()
	}
	var rb *requestBody
	switch {
	case opts.Form != nil:
		data, contentType, err := encodeForm(opts.Form)
		if err != nil {
			return nil, err
		}
		rb = &requestBody{data: data, contentType: contentType}
	case opts.Body != nil:
		data, err := json.Marshal(opts.Body)
		if err != nil {
			return nil, fmt.Errorf("quolle: encoding request: %w", err)
		}
		rb = &requestBody{data: data, contentType: "application/json"}
	}
	return c.send(ctx, method, path, rb, opts.Headers, accept)
}

func encodeForm(f *Form) ([]byte, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for name, value := range f.Fields {
		if err := w.WriteField(name, value); err != nil {
			return nil, "", fmt.Errorf("quolle: encoding form: %w", err)
		}
	}
	for _, file := range f.Files {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, escapeQuotes(file.Field), escapeQuotes(file.Filename)))
		ct := file.ContentType
		if ct == "" {
			ct = "application/octet-stream"
		}
		h.Set("Content-Type", ct)
		part, err := w.CreatePart(h)
		if err != nil {
			return nil, "", fmt.Errorf("quolle: encoding form: %w", err)
		}
		if _, err := part.Write(file.Content); err != nil {
			return nil, "", fmt.Errorf("quolle: encoding form: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", fmt.Errorf("quolle: encoding form: %w", err)
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}

var quoteEscaper = strings.NewReplacer("\\", "\\\\", `"`, "\\\"")

func escapeQuotes(s string) string { return quoteEscaper.Replace(s) }

// withQuery appends a query string when q has values.
func withQuery(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}

// esc escapes one path segment.
func esc(s string) string { return url.PathEscape(s) }
