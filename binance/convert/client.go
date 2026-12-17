// Package convert implements Binance Convert REST endpoints on the spot API host.
package convert

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const basePath = "/sapi/v1/convert"

// Client uses an existing Binance REST client and its configured signer.
type Client struct{ rest *binance.Client }

// NewClient creates a Convert client. The underlying REST client must be non-nil.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

type param struct{ key, value string }

func call[T any](ctx context.Context, c *Client, method, path string, signed bool, fields ...param) (T, error) {
	req := (&binance.Request{Method: method, Path: basePath + path}).SetNeedSign(signed)
	for _, p := range fields {
		if p.value != "" {
			req.SetParam(p.key, p.value)
		}
	}
	resp, err := c.rest.Do(ctx, req)
	if err != nil {
		var zero T
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

type Pair struct {
	FromAsset          string `json:"fromAsset"`
	ToAsset            string `json:"toAsset"`
	FromAssetMinAmount string `json:"fromAssetMinAmount"`
	FromAssetMaxAmount string `json:"fromAssetMaxAmount"`
	ToAssetMinAmount   string `json:"toAssetMinAmount"`
	ToAssetMaxAmount   string `json:"toAssetMaxAmount"`
	FromIsBase         *bool  `json:"fromIsBase,omitempty"`
}

// Pairs lists available Convert pairs, optionally filtered by asset.
func (c *Client) Pairs(ctx context.Context, fromAsset, toAsset string) ([]Pair, error) {
	return call[[]Pair](ctx, c, http.MethodGet, "/exchangeInfo", false, param{"fromAsset", fromAsset}, param{"toAsset", toAsset})
}

type AssetPrecision struct {
	Asset    string `json:"asset"`
	Fraction int64  `json:"fraction"`
}

// AssetPrecision returns the maximum precision supported for each asset.
func (c *Client) AssetPrecision(ctx context.Context) ([]AssetPrecision, error) {
	return call[[]AssetPrecision](ctx, c, http.MethodGet, "/assetInfo", true)
}

// QuoteParams uses decimal strings to avoid rounding amounts. Supply exactly one amount.
type QuoteParams struct{ FromAsset, ToAsset, FromAmount, ToAmount, WalletType, ValidTime string }

type Quote struct {
	ID             string `json:"quoteId"`
	Ratio          string `json:"ratio"`
	InverseRatio   string `json:"inverseRatio"`
	ValidTimestamp int64  `json:"validTimestamp"`
	ToAmount       string `json:"toAmount"`
	FromAmount     string `json:"fromAmount"`
}

// Quote requests a quote. It does not accept or execute the conversion.
func (c *Client) Quote(ctx context.Context, p QuoteParams) (*Quote, error) {
	if p.FromAsset == "" || p.ToAsset == "" || (p.FromAmount == "") == (p.ToAmount == "") {
		return nil, fmt.Errorf("binance convert: source and destination assets and exactly one amount are required")
	}
	return call[*Quote](ctx, c, http.MethodPost, "/getQuote", true, param{"fromAsset", p.FromAsset}, param{"toAsset", p.ToAsset}, param{"fromAmount", p.FromAmount}, param{"toAmount", p.ToAmount}, param{"walletType", p.WalletType}, param{"validTime", p.ValidTime})
}

type AcceptedQuote struct {
	OrderID     string `json:"orderId"`
	OrderStatus string `json:"orderStatus"`
	CreateTime  int64  `json:"createTime"`
}

// AcceptQuote accepts a quote and can execute a conversion. It does not retry.
func (c *Client) AcceptQuote(ctx context.Context, id string) (*AcceptedQuote, error) {
	if id == "" {
		return nil, fmt.Errorf("binance convert: quote ID is required")
	}
	return call[*AcceptedQuote](ctx, c, http.MethodPost, "/acceptQuote", true, param{"quoteId", id})
}

type Order struct {
	OrderID          int64  `json:"orderId"`
	QuoteID          string `json:"quoteId,omitempty"`
	OrderStatus      string `json:"orderStatus"`
	FromAsset        string `json:"fromAsset"`
	FromAmount       string `json:"fromAmount"`
	ToAsset          string `json:"toAsset"`
	ToAmount         string `json:"toAmount"`
	Ratio            string `json:"ratio"`
	InverseRatio     string `json:"inverseRatio"`
	CreateTime       int64  `json:"createTime"`
	ExpiredTimestamp int64  `json:"expiredTimestamp,omitempty"`
}

// OrderStatus retrieves a conversion status using the order or quote ID.
func (c *Client) OrderStatus(ctx context.Context, orderID, quoteID string) (*Order, error) {
	if orderID == "" && quoteID == "" {
		return nil, fmt.Errorf("binance convert: an order or quote ID is required")
	}
	return call[*Order](ctx, c, http.MethodGet, "/orderStatus", true, param{"orderId", orderID}, param{"quoteId", quoteID})
}

type TradeHistory struct {
	List      []Order `json:"list"`
	StartTime int64   `json:"startTime"`
	EndTime   int64   `json:"endTime"`
	Limit     int64   `json:"limit"`
	MoreData  bool    `json:"moreData"`
}

// TradeHistory fetches a page for the time interval in Unix milliseconds. A zero limit uses the server default.
func (c *Client) TradeHistory(ctx context.Context, start, end, limit int64) (*TradeHistory, error) {
	if start < 0 || end <= start {
		return nil, fmt.Errorf("binance convert: invalid history interval")
	}
	max := ""
	if limit != 0 {
		max = strconv.FormatInt(limit, 10)
	}
	return call[*TradeHistory](ctx, c, http.MethodGet, "/tradeFlow", true, param{"startTime", strconv.FormatInt(start, 10)}, param{"endTime", strconv.FormatInt(end, 10)}, param{"limit", max})
}

// LimitOrderParams uses decimal strings to avoid rounding. Supply one amount.
type LimitOrderParams struct{ BaseAsset, QuoteAsset, LimitPrice, BaseAmount, QuoteAmount, Side, WalletType, ExpiredType string }

type LimitOrderStatus struct {
	OrderID int64  `json:"orderId"`
	Status  string `json:"status"`
}

// PlaceLimitOrder can create a live limit conversion order. It does not retry.
func (c *Client) PlaceLimitOrder(ctx context.Context, p LimitOrderParams) (*LimitOrderStatus, error) {
	if p.BaseAsset == "" || p.QuoteAsset == "" || p.LimitPrice == "" || p.Side == "" || p.WalletType == "" || p.ExpiredType == "" || (p.BaseAmount == "") == (p.QuoteAmount == "") {
		return nil, fmt.Errorf("binance convert: missing limit order fields or an unambiguous amount")
	}
	return call[*LimitOrderStatus](ctx, c, http.MethodPost, "/limit/placeOrder", true, param{"baseAsset", p.BaseAsset}, param{"quoteAsset", p.QuoteAsset}, param{"limitPrice", p.LimitPrice}, param{"baseAmount", p.BaseAmount}, param{"quoteAmount", p.QuoteAmount}, param{"side", p.Side}, param{"walletType", p.WalletType}, param{"expiredType", p.ExpiredType})
}

// CancelLimitOrder can cancel a live limit conversion order. It does not retry.
func (c *Client) CancelLimitOrder(ctx context.Context, id int64) (*LimitOrderStatus, error) {
	if id <= 0 {
		return nil, fmt.Errorf("binance convert: order ID must be positive")
	}
	return call[*LimitOrderStatus](ctx, c, http.MethodPost, "/limit/cancelOrder", true, param{"orderId", strconv.FormatInt(id, 10)})
}

type LimitOrders struct {
	List []Order `json:"list"`
}

// OpenLimitOrders returns current limit conversion orders.
func (c *Client) OpenLimitOrders(ctx context.Context) (*LimitOrders, error) {
	return call[*LimitOrders](ctx, c, http.MethodGet, "/limit/queryOpenOrders", true)
}
