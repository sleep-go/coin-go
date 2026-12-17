// Package vipservice implements the signed read endpoints of Binance VIP Service.
package vipservice

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const (
	futuresPath   = "/sapi/v1/vip/vip-portal/futures"
	liquidityPath = "/sapi/v1/vip/liquidity-programs"
)

type Client struct{ rest *binance.Client }

// NewClient uses the configured Binance Spot REST client for VIP Service SAPI routes.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

type vipEnvelope[T any] struct {
	Status string `json:"status"`
	Code   string `json:"code"`
	Data   *T     `json:"data"`
}

func get[T any](ctx context.Context, c *Client, path string, params url.Values) (T, error) {
	var zero T
	if c == nil || c.rest == nil {
		return zero, errors.New("binance VIP Service: REST client is required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: path}).SetNeedSign(true)
	for key := range params {
		req.SetParam(key, params.Get(key))
	}
	resp, err := c.rest.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

func wrapped[T any](ctx context.Context, c *Client, path string, p url.Values) (T, error) {
	var zero T
	result, err := get[vipEnvelope[T]](ctx, c, path, p)
	if err != nil {
		return zero, err
	}
	if result.Code != "000000000" {
		return zero, fmt.Errorf("binance VIP Service: unexpected code %q (status %q)", result.Code, result.Status)
	}
	if result.Data == nil {
		return zero, errors.New("binance VIP Service: response data is missing")
	}
	return *result.Data, nil
}

// FuturesIPWhitelists accepts FAPI-MM or FSTREAM-MM; empty queries all endpoints.
func (c *Client) FuturesIPWhitelists(ctx context.Context, endpoint string) ([]IPWhitelist, error) {
	params := url.Values{}
	switch endpoint {
	case "":
	case "FAPI-MM", "FSTREAM-MM":
		params.Set("endpoint", endpoint)
	default:
		return nil, errors.New("binance VIP Service: endpoint must be FAPI-MM or FSTREAM-MM")
	}
	return wrapped[[]IPWhitelist](ctx, c, futuresPath+"/ip-whitelists", params)
}

// ComplianceNotice accepts the case-insensitive notice categories offboard, rfi, or wom.
func (c *Client) ComplianceNotice(ctx context.Context, noticeType string) (*ComplianceNotice, error) {
	switch strings.ToLower(noticeType) {
	case "offboard", "rfi", "wom":
	default:
		return nil, errors.New("binance VIP Service: notice type must be offboard, rfi, or wom")
	}
	return get[*ComplianceNotice](ctx, c, "/sapi/v1/compliance/notice/detail", url.Values{"type": {noticeType}})
}

type PageParams struct{ PageIndex, PageSize int64 }

type Page[T any] struct {
	Total int64 `json:"total"`
	Rows  []T   `json:"rows"`
}

func rateParams(productType string, p *PageParams) (url.Values, error) {
	if productType != "CM" && productType != "UM" {
		return nil, errors.New("binance VIP Service: product type must be CM or UM")
	}
	query := url.Values{"productType": {productType}}
	if p != nil {
		if p.PageIndex < 1 || p.PageSize < 1 || p.PageSize > 100 {
			return nil, errors.New("binance VIP Service: pageIndex must be positive and pageSize must be in 1..100")
		}
		query.Set("pageIndex", strconv.FormatInt(p.PageIndex, 10))
		query.Set("pageSize", strconv.FormatInt(p.PageSize, 10))
	}
	return query, nil
}

func (c *Client) FuturesIPRateLimits(ctx context.Context, productType string) ([]IPRateLimit, error) {
	query, err := rateParams(productType, nil)
	if err != nil {
		return nil, err
	}
	return wrapped[[]IPRateLimit](ctx, c, futuresPath+"/rate-limits/ips", query)
}

func (c *Client) FuturesIPRateLimitsPage(ctx context.Context, productType string, p PageParams) (*Page[IPRateLimit], error) {
	query, err := rateParams(productType, &p)
	if err != nil {
		return nil, err
	}
	return wrapped[*Page[IPRateLimit]](ctx, c, futuresPath+"/rate-limits/ips/pages", query)
}

func (c *Client) FuturesOrderRateLimits(ctx context.Context, productType string) ([]OrderRateLimit, error) {
	query, err := rateParams(productType, nil)
	if err != nil {
		return nil, err
	}
	return wrapped[[]OrderRateLimit](ctx, c, futuresPath+"/rate-limits/orders", query)
}

func (c *Client) FuturesOrderRateLimitsPage(ctx context.Context, productType string, p PageParams) (*Page[OrderRateLimit], error) {
	query, err := rateParams(productType, &p)
	if err != nil {
		return nil, err
	}
	return wrapped[*Page[OrderRateLimit]](ctx, c, futuresPath+"/rate-limits/orders/pages", query)
}

func (c *Client) LiquidityOverview(ctx context.Context) ([]LiquidityProgramOverview, error) {
	return wrapped[[]LiquidityProgramOverview](ctx, c, liquidityPath+"/overview", nil)
}

// LiquidityPerformance queries a date by Unix milliseconds; zero requests Binance's default.
func (c *Client) LiquidityPerformance(ctx context.Context, dateMS int64) ([]LiquidityProgramPerformance, error) {
	return liquidityByDate[LiquidityProgramPerformance](ctx, c, "/performance", dateMS)
}

// LiquidityWeeklyResults queries a week by Unix milliseconds; zero requests Binance's default.
func (c *Client) LiquidityWeeklyResults(ctx context.Context, dateMS int64) ([]LiquidityProgramWeeklyResult, error) {
	return liquidityByDate[LiquidityProgramWeeklyResult](ctx, c, "/weekly-result", dateMS)
}

func liquidityByDate[T any](ctx context.Context, c *Client, path string, dateMS int64) ([]T, error) {
	if dateMS < 0 {
		return nil, errors.New("binance VIP Service: date must not be negative")
	}
	p := url.Values{}
	if dateMS != 0 {
		p.Set("dt", strconv.FormatInt(dateMS, 10))
	}
	return wrapped[[]T](ctx, c, liquidityPath+path, p)
}

// SymbolCommission returns the commission for a symbol; userID=0 omits the optional user filter.
func (c *Client) SymbolCommission(ctx context.Context, symbol string, userID int64) (*Commission, error) {
	if strings.TrimSpace(symbol) == "" || userID < 0 {
		return nil, errors.New("binance VIP Service: symbol is required and user ID must not be negative")
	}
	params := url.Values{"symbol": {symbol}}
	if userID != 0 {
		params.Set("userId", strconv.FormatInt(userID, 10))
	}
	return get[*Commission](ctx, c, "/sapi/v1/commission/queryCommissionFee", params)
}
