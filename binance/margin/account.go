// Package margin implements Binance cross and isolated margin requests.
// Configure an API key for market data and a signing key for USER_DATA.
package margin

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

func query[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	var zero T
	resp, err := send(ctx, c, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

// Strip the full request URL on errors: it can include signatures, client
// order details, and identifiers of low-latency API keys.
func send(ctx context.Context, c *binance.Client, req *binance.Request) (*http.Response, error) {
	resp, err := c.Do(ctx, req)
	if u, ok := err.(*url.Error); ok {
		return nil, &url.Error{Op: u.Op, URL: req.Path, Err: u.Err}
	}
	return resp, err
}

// CapitalFlowFilter filters margin ledger entries. Times are Unix milliseconds.
// FromID is optional; pass a pointer to zero to request ID zero explicitly.
type CapitalFlowFilter struct {
	Asset, Symbol, Type       string
	StartTime, EndTime, Limit int64
	FromID                    *int64
}

func (f CapitalFlowFilter) apply(req *binance.Request) {
	req.SetOptionalParam("asset", f.Asset).SetOptionalParam("symbol", f.Symbol).SetOptionalParam("type", f.Type)
	req.SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime).SetOptionalParam("limit", f.Limit)
	if f.FromID != nil {
		req.SetParam("fromId", *f.FromID)
	}
}

// GetCrossAccount queries Binance Margin cross account.
func GetCrossAccount(ctx context.Context, c *binance.Client) (*CrossAccount, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/account"}

	req.SetNeedSign(true)
	return query[*CrossAccount](ctx, c, req)
}

// GetIsolatedAccount queries Binance Margin isolated account. Omit symbols for all positions.
func GetIsolatedAccount(ctx context.Context, c *binance.Client, symbols ...string) (*IsolatedAccount, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/isolated/account"}
	if len(symbols) > 5 {
		return nil, fmt.Errorf("margin: at most five isolated symbols")
	}
	req.SetOptionalParam("symbols", strings.Join(symbols, ","))
	req.SetNeedSign(true)
	return query[*IsolatedAccount](ctx, c, req)
}

// GetIsolatedLimit queries Binance Margin isolated limit.
func GetIsolatedLimit(ctx context.Context, c *binance.Client) (*IsolatedLimit, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/isolated/accountLimit"}

	req.SetNeedSign(true)
	return query[*IsolatedLimit](ctx, c, req)
}

// GetBNBBurn queries Binance Margin bnbburn.
func GetBNBBurn(ctx context.Context, c *binance.Client) (*BNBBurn, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/bnbBurn"}

	req.SetNeedSign(true)
	return query[*BNBBurn](ctx, c, req)
}

// GetTradeCoefficients queries Binance Margin trade coefficients.
func GetTradeCoefficients(ctx context.Context, c *binance.Client) (*TradeCoefficients, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/tradeCoeff"}

	req.SetNeedSign(true)
	return query[*TradeCoefficients](ctx, c, req)
}

// GetCrossFees queries Binance Margin cross fees.
func GetCrossFees(ctx context.Context, c *binance.Client, coin string, vipLevel *int64) ([]CrossFee, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/crossMarginData"}
	req.SetOptionalParam("coin", coin)
	if vipLevel != nil {
		req.SetParam("vipLevel", *vipLevel)
	}
	req.SetNeedSign(true)
	return query[[]CrossFee](ctx, c, req)
}

// GetIsolatedFees queries Binance Margin isolated fees.
func GetIsolatedFees(ctx context.Context, c *binance.Client, symbol string, vipLevel *int64) ([]IsolatedFee, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/isolatedMarginData"}
	req.SetOptionalParam("symbol", symbol)
	if vipLevel != nil {
		req.SetParam("vipLevel", *vipLevel)
	}
	req.SetNeedSign(true)
	return query[[]IsolatedFee](ctx, c, req)
}

// GetCapitalFlow queries Binance Margin capital flow.
func GetCapitalFlow(ctx context.Context, c *binance.Client, f CapitalFlowFilter) ([]CapitalFlow, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/capital-flow"}
	f.apply(req)
	req.SetNeedSign(true)
	return query[[]CapitalFlow](ctx, c, req)
}

// GetCapitalFlowV2 queries Binance Margin capital flow v2.
func GetCapitalFlowV2(ctx context.Context, c *binance.Client, f CapitalFlowFilter) (*CapitalFlowPage, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v2/margin/capital-flow"}
	f.apply(req)
	req.SetNeedSign(true)
	return query[*CapitalFlowPage](ctx, c, req)
}
