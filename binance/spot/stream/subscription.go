package stream

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// Filter selects Spot user-data events. Pass nil for all events. Each field
// is optional, but supplied slices must be nonempty and contain distinct values.
// Keys are declared in canonical signature order.
type Filter struct {
	Assets         []string `json:"a,omitempty"`
	Events         []string `json:"e,omitempty"`
	Symbols        []string `json:"s,omitempty"`
	ExecutionTypes []string `json:"x,omitempty"`
}

func (f *Filter) encode() (string, error) {
	for _, values := range [][]string{f.Assets, f.Events, f.Symbols, f.ExecutionTypes} {
		if values != nil && len(values) == 0 {
			return "", fmt.Errorf("binance: empty subscription filter array")
		}
		seen := make(map[string]bool, len(values))
		for _, value := range values {
			if value == "" || seen[value] {
				return "", fmt.Errorf("binance: empty or duplicate subscription filter value")
			}
			seen[value] = true
		}
	}
	b, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	if string(b) == "{}" {
		return "", fmt.Errorf("binance: empty subscription filter")
	}
	return string(b), nil
}

// Subscription identifies a user-data stream on the current connection.
// Zero is a valid subscription ID.
type Subscription struct {
	ID int64 `json:"subscriptionId"`
}

// Session describes a Spot WebSocket API session. The API key may be
// present in authenticated responses; do not log the session.
type Session struct {
	APIKey           *string `json:"apiKey"`
	AuthorizedSince  *int64  `json:"authorizedSince"`
	ConnectedSince   int64   `json:"connectedSince"`
	ReturnRateLimits bool    `json:"returnRateLimits"`
	ServerTime       int64   `json:"serverTime"`
	UserDataStream   *bool   `json:"userDataStream"`
}

func call[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	var zero T
	res, err := binance.WsApiHandler[struct {
		binance.WsApiResponse
		Result *T `json:"result"`
	}](ctx, c, req)
	if err != nil {
		return zero, err
	}
	if res.Error != nil {
		return zero, &apierrors.Error{Status: *res.Error}
	}
	if res.Status != 200 || res.Result == nil {
		return zero, fmt.Errorf("binance: invalid %s response (status %d)", req.Path, res.Status)
	}
	return *res.Result, nil
}

// Logon authenticates the current WebSocket connection with an Ed25519 key.
func Logon(ctx context.Context, c *binance.Client) (Session, error) {
	if _, ok := c.PrivateKey.(ed25519.PrivateKey); !ok || c.SecretKey != "" || c.APIKey == "" {
		return Session{}, fmt.Errorf("binance: session logon requires an Ed25519 API key")
	}
	return call[Session](ctx, c, (&binance.Request{Path: "session.logon"}).SetNeedSign(true))
}

// SessionStatus returns the current session's authentication and stream state.
func SessionStatus(ctx context.Context, c *binance.Client) (Session, error) {
	return call[Session](ctx, c, &binance.Request{Path: "session.status"})
}

// Logout forgets the current session key. Signature subscriptions remain open.
func Logout(ctx context.Context, c *binance.Client) (Session, error) {
	return call[Session](ctx, c, &binance.Request{Path: "session.logout"})
}

// Subscribe starts a Spot user-data stream after Logon. Read updates with
// c.NextUserDataEvent. The context bounds the handshake, not the stream.
func Subscribe(ctx context.Context, c *binance.Client, filter *Filter) (Subscription, error) {
	return subscribe(ctx, c, &binance.Request{Path: "userDataStream.subscribe"}, filter)
}

// SubscribeSignature starts a signed Spot user-data stream without a prior
// Logon. Read updates with c.NextUserDataEvent, and unsubscribe explicitly.
func SubscribeSignature(ctx context.Context, c *binance.Client, filter *Filter) (Subscription, error) {
	if c.APIKey == "" {
		return Subscription{}, fmt.Errorf("binance: missing API key for signature subscription")
	}
	return subscribe(ctx, c, (&binance.Request{Path: "userDataStream.subscribe.signature"}).SetNeedSign(true), filter)
}

func subscribe(ctx context.Context, c *binance.Client, req *binance.Request, filter *Filter) (Subscription, error) {
	if filter != nil {
		encoded, err := filter.encode()
		if err != nil {
			return Subscription{}, err
		}
		req.SetParam("filter", encoded)
	}
	s, err := call[struct {
		ID *int64 `json:"subscriptionId"`
	}](ctx, c, req)
	if err != nil {
		return Subscription{}, err
	}
	if s.ID == nil || *s.ID < 0 {
		return Subscription{}, fmt.Errorf("binance: invalid subscription ID")
	}
	return Subscription{ID: *s.ID}, nil
}

// Subscriptions lists all active user-data subscriptions on this connection.
func Subscriptions(ctx context.Context, c *binance.Client) ([]Subscription, error) {
	rows, err := call[[]struct {
		ID *int64 `json:"subscriptionId"`
	}](ctx, c, &binance.Request{Path: "session.subscriptions"})
	if err != nil {
		return nil, err
	}
	subscriptions := make([]Subscription, len(rows))
	for i, row := range rows {
		if row.ID == nil || *row.ID < 0 {
			return nil, fmt.Errorf("binance: invalid subscription ID in session.subscriptions")
		}
		subscriptions[i] = Subscription{ID: *row.ID}
	}
	return subscriptions, nil
}

// Unsubscribe closes exactly one subscription, including subscription zero.
func Unsubscribe(ctx context.Context, c *binance.Client, id int64) error {
	if id < 0 {
		return fmt.Errorf("binance: negative subscription ID")
	}
	_, err := call[struct{}](ctx, c, (&binance.Request{Path: "userDataStream.unsubscribe"}).SetParam("subscriptionId", id))
	return err
}

// UnsubscribeAll closes all user-data subscriptions on this connection.
func UnsubscribeAll(ctx context.Context, c *binance.Client) error {
	_, err := call[struct{}](ctx, c, &binance.Request{Path: "userDataStream.unsubscribe"})
	return err
}
