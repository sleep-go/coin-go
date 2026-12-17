package stream

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

var ErrSubscriptionsClosed = derivws.ErrSubscriptionsClosed
var ErrSubscriptionOverflow = derivws.ErrSubscriptionOverflow

type SubscriptionError = derivws.SubscriptionError
type SubscriptionSession = derivws.SubscriptionSession

// OpenSubscriptions opens a routed raw stream and starts reading immediately.
// Supply 1 to 1024 initial stream names. Add more streams with Subscribe,
// respecting Binance’s control-message rate and total subscription limits.
// The context owns the session lifetime. Each command has a separate context.
func (c Client) OpenSubscriptions(ctx context.Context, route Route, initial ...string) (*SubscriptionSession, error) {
	if route != PublicRoute && route != MarketRoute {
		return nil, fmt.Errorf("binance futures: unsupported subscription route %q", route)
	}
	if len(initial) == 0 {
		return nil, fmt.Errorf("binance futures: supply at least one initial stream")
	}
	if err := derivws.CheckSubscriptionNames(initial); err != nil {
		return nil, err
	}
	base := c.BaseURL
	if base == "" {
		base = "wss://fstream.binance.com"
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "ws" && u.Scheme != "wss") || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return nil, fmt.Errorf("binance futures: invalid WebSocket base URL")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/" + string(route) + "/ws/" + strings.Join(initial, "/")
	u.RawPath = ""
	return derivws.OpenSubscriptionSession(ctx, c.Dialer, u.String())
}
