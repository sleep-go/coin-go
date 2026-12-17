// Package stream implements JSON market WebSocket streams for USDⓈ-M Futures.
package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/gorilla/websocket"
)

// Client opens one raw WebSocket per call. Its zero value uses Binance's
// production USDⓈ-M stream host. Configure BaseURL/Dialer before use.
type Client struct {
	BaseURL string
	Dialer  *websocket.Dialer
}

// BookTicker contains one best bid/ask update. Price and quantity preserve decimal precision.
type BookTicker struct {
	Event           string `json:"e"`
	UpdateID        int64  `json:"u"`
	EventTime       int64  `json:"E"`
	TransactionTime int64  `json:"T"`
	Symbol          string `json:"s"`
	BidPrice        string `json:"b"`
	BidQuantity     string `json:"B"`
	AskPrice        string `json:"a"`
	AskQuantity     string `json:"A"`
	Pair            string `json:"ps"`
	SymbolType      int    `json:"st"`
}

// Ticker contains rolling 24-hour statistics, not a UTC-day aggregate.
type Ticker struct {
	Event           string `json:"e"`
	EventTime       int64  `json:"E"`
	Symbol          string `json:"s"`
	Change          string `json:"p"`
	ChangePercent   string `json:"P"`
	WeightedAverage string `json:"w"`
	LastPrice       string `json:"c"`
	LastQuantity    string `json:"Q"`
	Open            string `json:"o"`
	High            string `json:"h"`
	Low             string `json:"l"`
	BaseVolume      string `json:"v"`
	QuoteVolume     string `json:"q"`
	StartTime       int64  `json:"O"`
	CloseTime       int64  `json:"C"`
	FirstTradeID    int64  `json:"F"`
	LastTradeID     int64  `json:"L"`
	Trades          int64  `json:"n"`
	Pair            string `json:"ps"`
	SymbolType      int    `json:"st"`
}

// MarkPrice contains valuation prices and funding information.
type MarkPrice struct {
	Event                string `json:"e"`
	EventTime            int64  `json:"E"`
	Symbol               string `json:"s"`
	Price                string `json:"p"`
	IndexPrice           string `json:"i"`
	EstimatedSettlePrice string `json:"P"`
	FundingRate          string `json:"r"`
	MovingAverage        string `json:"ap"`
	NextFundingTime      int64  `json:"T"`
	SymbolType           int    `json:"st"`
}

// BookTicker receives best bid/ask updates from the public route.
func (c Client) BookTicker(ctx context.Context, symbol string, handle func(BookTicker) error) error {
	return symbolStream(ctx, c, "public", symbol, "bookTicker", handle)
}

// AllBookTickers receives one changed book ticker per frame.
func (c Client) AllBookTickers(ctx context.Context, handle func(BookTicker) error) error {
	return receive(ctx, c, "public", "!bookTicker", handle)
}

// Ticker receives rolling 24-hour statistics for one symbol.
func (c Client) Ticker(ctx context.Context, symbol string, handle func(Ticker) error) error {
	return symbolStream(ctx, c, "market", symbol, "ticker", handle)
}

// AllTickers receives a batch containing only tickers that changed.
// After Binance's Futures consolidation, it may include USD-M and COIN-M
// symbols together. SymbolType is 1 for USD-M and 2 for COIN-M.
func (c Client) AllTickers(ctx context.Context, handle func([]Ticker) error) error {
	return receive(ctx, c, "market", "!ticker@arr", handle)
}

// MarkPrice receives mark price updates every three seconds, or every second with fast.
func (c Client) MarkPrice(ctx context.Context, symbol string, fast bool, handle func(MarkPrice) error) error {
	return symbolStream(ctx, c, "market", symbol, markInterval("markPrice", fast), handle)
}

// AllMarkPrices receives batches of mark prices, optionally every second.
func (c Client) AllMarkPrices(ctx context.Context, fast bool, handle func([]MarkPrice) error) error {
	return receive(ctx, c, "market", markInterval("!markPrice@arr", fast), handle)
}

func markInterval(name string, fast bool) string {
	if fast {
		return name + "@1s"
	}
	return name
}

func symbolStream[T any](ctx context.Context, c Client, route, symbol, kind string, handle func(T) error) error {
	if symbol == "" || strings.ContainsFunc(symbol, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
	}) {
		return fmt.Errorf("binance futures: invalid stream symbol %q", symbol)
	}
	return receive(ctx, c, route, strings.ToLower(symbol)+"@"+kind, handle)
}

func receive[T any](ctx context.Context, c Client, route, name string, handle func(T) error) error {
	return receivePath(ctx, c, "/"+route+"/ws/"+name, nil, false, handle)
}

// receivePath runs the handler synchronously so event order is preserved.
// The caller owns resubscription; this never retries a disconnected stream.
func receivePath[T any](ctx context.Context, c Client, path string, query url.Values, private bool, handle func(T) error) error {
	if handle == nil {
		return fmt.Errorf("binance futures: nil stream handler")
	}
	base := c.BaseURL
	if base == "" {
		base = "wss://fstream.binance.com"
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "ws" && u.Scheme != "wss") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("binance futures: invalid WebSocket base URL")
	}
	if private && u.Scheme != "wss" {
		host := u.Hostname()
		if !strings.EqualFold(host, "localhost") && !net.ParseIP(host).IsLoopback() {
			return fmt.Errorf("binance futures: private WebSocket requires wss outside loopback")
		}
	}
	u.Path = strings.TrimRight(u.Path, "/") + path
	u.RawQuery = query.Encode()
	d := c.Dialer
	if d == nil {
		d = websocket.DefaultDialer
	}
	conn, resp, err := d.DialContext(ctx, u.String(), nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		if ce := ctx.Err(); ce != nil {
			return ce
		}
		if private {
			return fmt.Errorf("binance futures: private WebSocket handshake failed")
		}
		return err
	}
	defer conn.Close()
	// Gorilla answers server pings from the reader. Close the socket to
	// interrupt a blocked read on cancellation.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadLimit(4 * 1024 * 1024)
	for {
		_, msg, err := conn.ReadMessage()
		if ce := ctx.Err(); ce != nil {
			return ce
		}
		if err != nil {
			return err
		}
		var event *T
		if err := json.Unmarshal(msg, &event); err != nil {
			return fmt.Errorf("binance futures: decode stream event: %w", err)
		}
		if event == nil {
			return fmt.Errorf("binance futures: null stream event")
		}
		if err := handle(*event); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
}
