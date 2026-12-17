// Package blockmatching implements Binance Spot Block Matching REST.
package blockmatching

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const basePath = "/sapi/v1/block-match"

type Client struct{ rest *binance.Client }

// NewClient uses the caller's configured Binance Spot REST client and signer.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

func call[T any](ctx context.Context, c *Client, method, path string, params url.Values) (T, error) {
	var zero T
	if c == nil || c.rest == nil {
		return zero, errors.New("binance block matching: REST client is required")
	}
	req := (&binance.Request{Method: method, Path: basePath + path}).SetNeedSign(true)
	for key := range params {
		if method == http.MethodPost {
			req.SetFormParam(key, params.Get(key))
		} else {
			req.SetParam(key, params.Get(key))
		}
	}
	r, err := c.rest.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](r)
}

type PlaceOrderParams struct {
	Symbol string
	Side   Side
	// Price and Amount are positive decimal strings to preserve precision.
	Price, Amount string
}

type Side string

const (
	Buy  Side = "BUY"
	Sell Side = "SELL"
)

type PlacedOrder struct {
	OrderID       int64  `json:"orderId"`
	SettlementKey string `json:"settlementKey"`
}

var decimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

func positiveDecimal(s string) bool {
	return decimal.MatchString(s) && strings.Trim(s, "0.") != ""
}

// PlaceOrder places a block matching order. An ambiguous failure is not retried.
func (c *Client) PlaceOrder(ctx context.Context, p PlaceOrderParams) (*PlacedOrder, error) {
	base, quote, separated := strings.Cut(p.Symbol, "/")
	if !separated || base == "" || quote == "" || strings.Contains(quote, "/") {
		return nil, errors.New("binance block matching: symbol must be BASE/QUOTE")
	}
	if p.Side != Buy && p.Side != Sell {
		return nil, errors.New("binance block matching: side must be BUY or SELL")
	}
	if !positiveDecimal(p.Price) || !positiveDecimal(p.Amount) {
		return nil, errors.New("binance block matching: price and amount must be positive decimals")
	}
	return call[*PlacedOrder](ctx, c, http.MethodPost, "/order/place", url.Values{
		"symbol": {p.Symbol}, "side": {string(p.Side)}, "price": {p.Price}, "amount": {p.Amount},
	})
}

type Result struct {
	Success bool `json:"success"`
}

func orderAction(ctx context.Context, c *Client, path string, id int64) (*Result, error) {
	if id <= 0 {
		return nil, errors.New("binance block matching: positive order ID is required")
	}
	return call[*Result](ctx, c, http.MethodPost, path, url.Values{"orderId": {strconv.FormatInt(id, 10)}})
}

func (c *Client) CancelOrder(ctx context.Context, id int64) (*Result, error) {
	return orderAction(ctx, c, "/order/cancel", id)
}

func (c *Client) ExtendOrder(ctx context.Context, id int64) (*Result, error) {
	return orderAction(ctx, c, "/order/extend", id)
}

// TakeOrder accepts and may settle a block matching order. Do not log the settlement key.
func (c *Client) TakeOrder(ctx context.Context, settlementKey string) (*Result, error) {
	if strings.TrimSpace(settlementKey) == "" {
		return nil, errors.New("binance block matching: settlement key is required")
	}
	return call[*Result](ctx, c, http.MethodPost, "/order/take", url.Values{"settlementKey": {settlementKey}})
}

type Order struct {
	OrderID    string `json:"orderId"`
	Symbol     string `json:"symbol"`
	Side       string `json:"side"`
	Price      string `json:"price"`
	Amount     string `json:"amount"`
	Status     string `json:"status"`
	ExpireTime int64  `json:"expireTime"`
	CreateTime int64  `json:"createTime"`
}

type OpenOrder struct {
	Order
	SettlementKey string `json:"settlementKey"`
}

type HistoricalOrder struct {
	Order
	Role string `json:"role"`
	Fee  string `json:"fee"`
}

type Page[T any] struct {
	Total int64 `json:"total"`
	Rows  []T   `json:"rows"`
}

func pagination(page, rows int64) url.Values {
	return url.Values{"page": {strconv.FormatInt(page, 10)}, "rows": {strconv.FormatInt(rows, 10)}}
}

func (c *Client) OpenOrders(ctx context.Context, page, rows int64) (*Page[OpenOrder], error) {
	if page < 1 || rows < 1 || rows > 2000 {
		return nil, errors.New("binance block matching: page must be positive and rows between 1 and 2000")
	}
	return call[*Page[OpenOrder]](ctx, c, http.MethodGet, "/order/query-open-order", pagination(page, rows))
}

// OrderHistory returns historical block orders for the given millisecond time range.
func (c *Client) OrderHistory(ctx context.Context, startTime, endTime, page, rows int64) (*Page[HistoricalOrder], error) {
	if page < 1 || rows < 1 || startTime <= 0 || endTime < startTime {
		return nil, errors.New("binance block matching: valid time range and positive page and rows are required")
	}
	params := pagination(page, rows)
	params.Set("startTime", strconv.FormatInt(startTime, 10))
	params.Set("endTime", strconv.FormatInt(endTime, 10))
	return call[*Page[HistoricalOrder]](ctx, c, http.MethodGet, "/order/query-order-history", params)
}

func (c *Client) Symbols(ctx context.Context) ([]string, error) {
	return call[[]string](ctx, c, http.MethodPost, "/symbols", nil)
}
