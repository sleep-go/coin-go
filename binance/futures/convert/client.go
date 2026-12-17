// Package convert implements USDⓈ-M Futures Convert REST endpoints.
package convert

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/derivrest"
)

const basePath = "/fapi/v1/convert"

// Client uses an existing USDⓈ-M futures REST client and its configured signer.
type Client struct{ rest *binance.Client }

// NewClient creates a Convert client. The underlying REST client must be non-nil.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

// New prepares a Convert client for Binance's USDⓈ-M futures origin.
func New(apiKey, secret string) *Client {
	return NewClient(binance.NewClient(apiKey, secret, "https://fapi.binance.com"))
}

type param struct{ key, value string }

func call[T any](ctx context.Context, c *Client, method, path string, signed bool, fields ...param) (T, error) {
	req := (&binance.Request{Method: method, Path: basePath + path}).SetNeedSign(signed)
	for _, p := range fields {
		if p.value != "" {
			req.SetParam(p.key, p.value)
		}
	}
	auth := derivrest.Public
	if signed {
		auth = derivrest.Signed
	}
	return derivrest.Call[T](ctx, c.rest, req, auth)
}

type Pair struct {
	FromAsset          string `json:"fromAsset"`
	ToAsset            string `json:"toAsset"`
	FromAssetMinAmount string `json:"fromAssetMinAmount"`
	FromAssetMaxAmount string `json:"fromAssetMaxAmount"`
	ToAssetMinAmount   string `json:"toAssetMinAmount"`
	ToAssetMaxAmount   string `json:"toAssetMaxAmount"`
}

// Pairs lists available Convert pairs, optionally filtered by asset.
func (c *Client) Pairs(ctx context.Context, fromAsset, toAsset string) ([]Pair, error) {
	return call[[]Pair](ctx, c, http.MethodGet, "/exchangeInfo", false, param{"fromAsset", fromAsset}, param{"toAsset", toAsset})
}

// QuoteParams uses decimal strings to avoid rounding amounts. Supply exactly one amount.
type QuoteParams struct{ FromAsset, ToAsset, FromAmount, ToAmount, ValidTime string }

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
	return call[*Quote](ctx, c, http.MethodPost, "/getQuote", true, param{"fromAsset", p.FromAsset}, param{"toAsset", p.ToAsset}, param{"fromAmount", p.FromAmount}, param{"toAmount", p.ToAmount}, param{"validTime", p.ValidTime})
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
