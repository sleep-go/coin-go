package wsapi

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
)

// OrderBook is a snapshot of bids and asks; each level holds price and size.
type OrderBook struct {
	LastUpdateID    int64       `json:"lastUpdateId"`
	EventTime       int64       `json:"E"`
	TransactionTime int64       `json:"T"`
	Bids            [][2]string `json:"bids"`
	Asks            [][2]string `json:"asks"`
}

// Depth obtains a market depth snapshot. Zero uses the exchange default limit.
func (c *Client) Depth(ctx context.Context, symbol string, limit int) (*Response[OrderBook], error) {
	if symbol == "" {
		return nil, fmt.Errorf("wsapi: symbol is required")
	}
	switch limit {
	case 0, 5, 10, 20, 50, 100, 500, 1000:
	default:
		return nil, fmt.Errorf("wsapi: invalid depth limit")
	}
	return send[OrderBook](ctx, c, "depth", public, func(r *binance.Request) { r.SetParam("symbol", symbol).SetOptionalParam("limit", limit) })
}

// PriceTicker reports the latest price for one symbol.
type PriceTicker struct {
	Symbol string `json:"symbol"`
	Price  string `json:"price"`
	Time   int64  `json:"time"`
}

// BookTicker reports the best bid and ask for one symbol.
type BookTicker struct {
	Symbol       string `json:"symbol"`
	BidPrice     string `json:"bidPrice"`
	BidQty       string `json:"bidQty"`
	AskPrice     string `json:"askPrice"`
	AskQty       string `json:"askQty"`
	Time         int64  `json:"time"`
	LastUpdateID int64  `json:"lastUpdateId"`
}

type tickers[T any] []T

func (dst *tickers[T]) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '{' {
		var item T
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		*dst = tickers[T]{item}
		return nil
	}
	return json.Unmarshal(data, (*[]T)(dst))
}

func queryTickers[T any](ctx context.Context, c *Client, method, symbol string) (*Response[[]T], error) {
	x, err := send[tickers[T]](ctx, c, method, public, func(r *binance.Request) { r.SetOptionalParam("symbol", symbol) })
	if x == nil {
		return nil, err
	}
	return &Response[[]T]{WsApiResponse: x.WsApiResponse, Result: x.Result}, err
}

// Prices gets the latest price for symbol. An empty symbol queries all symbols.
func (c *Client) Prices(ctx context.Context, symbol string) (*Response[[]PriceTicker], error) {
	return queryTickers[PriceTicker](ctx, c, "ticker.price", symbol)
}

// BookTickers gets the best bid and ask. An empty symbol queries all symbols.
func (c *Client) BookTickers(ctx context.Context, symbol string) (*Response[[]BookTicker], error) {
	return queryTickers[BookTicker](ctx, c, "ticker.book", symbol)
}
