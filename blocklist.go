package quolle

import "context"

// Blocklist manages addresses and domains you never want to mail
// (client.Blocklist). Needs a full-access API key.
type Blocklist struct{ client *Client }

// BlocklistEntry is a blocked address or domain.
type BlocklistEntry struct {
	ID        string `json:"id"`
	Pattern   string `json:"pattern"`
	CreatedAt string `json:"createdAt"`
}

// List returns the entries, and how many the blocklist can hold.
func (b *Blocklist) List(ctx context.Context) ([]BlocklistEntry, int, error) {
	var out struct {
		Data  []BlocklistEntry `json:"data"`
		Limit int              `json:"limit"`
	}
	err := b.client.do(ctx, "GET", "/v1/blocklist", nil, nil, &out)
	return out.Data, out.Limit, err
}

// Create blocks an address (a@b.com) or a whole domain (b.com).
func (b *Blocklist) Create(ctx context.Context, pattern string) (*BlocklistEntry, error) {
	var out BlocklistEntry
	if err := b.client.do(ctx, "POST", "/v1/blocklist", map[string]string{"pattern": pattern}, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Remove unblocks an entry.
func (b *Blocklist) Remove(ctx context.Context, id string) error {
	return b.client.do(ctx, "DELETE", "/v1/blocklist/"+esc(id), nil, nil, nil)
}
