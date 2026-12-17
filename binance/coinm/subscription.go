package coinm

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// SubscriptionSession controls one public COIN-M market socket. Consume Events
// continuously. The client does not reconnect, replay commands or rebuild books.
type SubscriptionSession = derivws.SubscriptionSession

// SubscriptionError is a rejection from the market-stream control API.
type SubscriptionError = derivws.SubscriptionError

// ErrSubscriptionsClosed indicates a caller-initiated close.
var ErrSubscriptionsClosed = derivws.ErrSubscriptionsClosed

// ErrSubscriptionOverflow indicates the consumer fell behind.
var ErrSubscriptionOverflow = derivws.ErrSubscriptionOverflow

// OpenSubscriptions opens a combined COIN-M market socket with optional initial
// streams. Use Subscribe, Unsubscribe and Subscriptions to edit/test a watchlist.
// Keep within Binance's 1024-stream connection limit and 10 incoming messages
// per second (including control frames). ctx owns the connection lifetime.
func (m MarketStreams) OpenSubscriptions(ctx context.Context, initial ...string) (*SubscriptionSession, error) {
	if err := derivws.CheckSubscriptionNames(initial); err != nil {
		return nil, err
	}
	base := m.baseURL()
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "ws" && u.Scheme != "wss") ||
		u.User != nil || u.ForceQuery || u.RawQuery != "" || strings.Contains(base, "#") {
		return nil, errors.New("binance COIN-M: invalid market WebSocket base URL")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/stream"
	u.RawPath = ""
	if len(initial) > 0 {
		u.RawQuery = strings.ReplaceAll((&url.URL{Path: "streams=" + strings.Join(initial, "/")}).EscapedPath(), "%21", "!")
	}
	return derivws.OpenSubscriptionSession(ctx, nil, u.String())
}
