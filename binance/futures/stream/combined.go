package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// Route selects a Binance market stream route. Mixing routes on one socket is unsupported.
type Route string

const (
	// PublicRoute serves high-frequency public streams such as depth and book tickers.
	PublicRoute Route = "public"
	// MarketRoute serves regular market streams such as trades, prices and candles.
	MarketRoute Route = "market"
)

// CombinedEvent contains the Binance stream name and its unmodified payload.
type CombinedEvent struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

func validStreamName(name string) bool {
	return name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '!' || r == '@')
	})
}

// Combined opens a single WebSocket for a fixed set of streams on one route.
// Use Binance wire names such as btcusdt@aggTrade; symbol components must be lowercase.
func (c Client) Combined(ctx context.Context, route Route, names []string, handle func(CombinedEvent) error) error {
	if route != PublicRoute && route != MarketRoute {
		return fmt.Errorf("binance futures: invalid combined route %q", route)
	}
	if len(names) == 0 || len(names) > 1024 || handle == nil {
		return fmt.Errorf("binance futures: combined stream needs 1–1024 names and a handler")
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !validStreamName(name) || seen[name] {
			return fmt.Errorf("binance futures: invalid or duplicate combined stream name")
		}
		seen[name] = true
	}
	query := url.Values{"streams": {strings.Join(names, "/")}}
	return receivePath(ctx, c, "/"+string(route)+"/stream", query, false, func(e CombinedEvent) error {
		if !seen[e.Stream] || len(e.Data) == 0 || bytes.Equal(e.Data, []byte("null")) {
			return fmt.Errorf("binance futures: invalid combined event envelope")
		}
		return handle(e)
	})
}
