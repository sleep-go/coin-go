package margin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// ListenTokenOptions specifies cross margin (default) or isolated margin.
// The optional validity defaults to 24 hours and cannot exceed 24 hours.
type ListenTokenOptions struct {
	Isolated bool
	Symbol   string
	Validity time.Duration
}

// ListenToken is the REST response. ExpirationTime is in Unix milliseconds.
// Do not log or persist the token; fmt formatting redacts it.
type ListenToken struct {
	Token          string `json:"token"`
	ExpirationTime int64  `json:"expirationTime"`
}

func (ListenToken) String() string     { return "margin.ListenToken{redacted}" }
func (t ListenToken) GoString() string { return t.String() }

// CreateListenToken obtains a token for the legacy margin WebSocket API
// subscription. Binance may return -3086 for new or migrated accounts; those
// accounts need the v2 Margin listen-key lifecycle instead. No automatic
// fallback is attempted.
func CreateListenToken(ctx context.Context, c *binance.Client, o ListenTokenOptions) (*ListenToken, error) {
	if o.Isolated && strings.TrimSpace(o.Symbol) == "" {
		return nil, fmt.Errorf("binance margin: isolated user stream requires a symbol")
	}
	if o.Validity < 0 || o.Validity > 24*time.Hour || o.Validity%time.Millisecond != 0 {
		return nil, fmt.Errorf("binance margin: validity must be zero or whole milliseconds up to 24 hours")
	}
	if c.APIKey == "" {
		return nil, fmt.Errorf("binance margin: API key is required for listen token issuance")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/userListenToken"}
	if o.Isolated {
		req.SetParam("isIsolated", true)
	}
	req.SetOptionalParam("symbol", o.Symbol).SetOptionalParam("validity", o.Validity.Milliseconds())
	out, err := query[*ListenToken](ctx, c, req.SetNeedSign(true))
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out.Token) == "" || out.ExpirationTime <= 0 {
		return nil, fmt.Errorf("binance margin: malformed listen token response")
	}
	return out, nil
}

// ListenTokenSubscription is a WebSocket API margin user-data subscription.
// Zero is a valid ID. ExpirationTime is preserved exactly as returned by the
// WebSocket API, whose example uses a different timestamp scale from REST.
type ListenTokenSubscription struct {
	ID             int64 `json:"subscriptionId"`
	ExpirationTime int64 `json:"expirationTime"`
}

// SubscribeListenToken subscribes using only the token, without WebSocket
// logon, timestamp, API key or signature. Read events on c.NextUserDataEvent.
// Renew by creating a fresh token and calling this function again on the same
// connection before the current token expires. There is no automatic renewal.
func SubscribeListenToken(ctx context.Context, c *binance.Client, token string) (*ListenTokenSubscription, error) {
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("binance margin: listen token is required")
	}
	type result struct {
		ID             *int64 `json:"subscriptionId"`
		ExpirationTime int64  `json:"expirationTime"`
	}
	req := (&binance.Request{Path: "userDataStream.subscribe.listenToken"}).SetParam("listenToken", token)
	res, err := binance.WsApiHandler[struct {
		binance.WsApiResponse
		Result *result `json:"result"`
	}](ctx, c, req)
	if err != nil {
		return nil, err
	}
	if res.Error != nil {
		return nil, &apierrors.Error{Status: *res.Error}
	}
	if res.Status != http.StatusOK || res.Result == nil || res.Result.ID == nil || *res.Result.ID < 0 || res.Result.ExpirationTime <= 0 {
		return nil, fmt.Errorf("binance margin: invalid listen token subscription response (status %d)", res.Status)
	}
	return &ListenTokenSubscription{ID: *res.Result.ID, ExpirationTime: res.Result.ExpirationTime}, nil
}
