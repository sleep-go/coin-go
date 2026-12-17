package wsapi

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"slices"
)

// NewEd25519 constructs a client for Ed25519 request or session authentication.
// The private key is copied; endpoint rules are the same as in New.
func NewEd25519(apiKey string, key ed25519.PrivateKey, endpoint string) (*Client, error) {
	if apiKey == "" || len(key) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("wsapi: API key and valid Ed25519 private key required")
	}
	c, err := New(apiKey, "", endpoint)
	if err != nil {
		return nil, err
	}
	c.transport.PrivateKey = slices.Clone(key)
	return c, nil
}

// Session describes the connection and its authentication state. APIKey and
// AuthorizedSince are nil after logoff or when the session was never logged in.
type Session struct {
	APIKey           *string `json:"apiKey"`
	AuthorizedSince  *int64  `json:"authorizedSince"`
	ConnectedSince   int64   `json:"connectedSince"`
	ReturnRateLimits bool    `json:"returnRateLimits"`
	ServerTime       int64   `json:"serverTime"`
}

// Logon authenticates the connection. Binance requires an Ed25519 key for
// session authentication. Typed signed methods still sign each request.
func (c *Client) Logon(ctx context.Context) (*Response[Session], error) {
	if c == nil || c.transport == nil {
		return nil, fmt.Errorf("wsapi: construct a client with NewEd25519")
	}
	if _, ok := c.transport.PrivateKey.(ed25519.PrivateKey); !ok {
		return nil, fmt.Errorf("wsapi: session logon requires an Ed25519 client")
	}
	return send[Session](ctx, c, "session.logon", signed, nil)
}

// SessionStatus queries the current connection authentication state.
func (c *Client) SessionStatus(ctx context.Context) (*Response[Session], error) {
	return send[Session](ctx, c, "session.status", public, nil)
}

// Logout clears session-level authentication. It does not close the connection
// or disable explicitly signed requests.
func (c *Client) Logout(ctx context.Context) (*Response[Session], error) {
	return send[Session](ctx, c, "session.logout", public, nil)
}
