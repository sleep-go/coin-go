// Package linkplus provides signed read-only Binance Link Plus reports.
package linkplus

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

type Client struct{ rest *binance.Client }

// NewClient uses the Link Plus master account's Spot REST credentials.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

const liquidity = "liquidity-programs/subgroups/"

type envelope[T any] struct {
	Status string `json:"status"`
	Code   string `json:"code"`
	Data   *T     `json:"data"`
}

func read[T any](ctx context.Context, c *Client, path string, date int64, ids []int64) (T, error) {
	var zero T
	if c == nil || c.rest == nil {
		return zero, errors.New("binance Link Plus: REST client is required")
	}
	if len(ids) > 50 {
		return zero, errors.New("binance Link Plus: at most 50 group IDs")
	}
	if date < 0 {
		return zero, errors.New("binance Link Plus: negative date")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: "/sapi/v1/vip/" + path}).SetNeedSign(true)
	for _, id := range ids {
		if id <= 0 {
			return zero, errors.New("binance Link Plus: group IDs must be positive")
		}
		req.AddQueryParam("groupId", strconv.FormatInt(id, 10))
	}
	if date != 0 {
		req.SetParam("date", date)
	}
	resp, err := c.rest.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	v, err := utils.ParseHttpResponse[envelope[T]](resp)
	if err != nil {
		return zero, err
	}
	if v.Status != "OK" || v.Code != "000000000" {
		return zero, fmt.Errorf("binance Link Plus: unexpected status %q, code %q", v.Status, v.Code)
	}
	if v.Data == nil {
		return zero, errors.New("binance Link Plus: missing response data")
	}
	return *v.Data, nil
}

// Overview returns the master account summary across all sub-groups.
func (c *Client) Overview(ctx context.Context) (Summary, error) {
	return read[Summary](ctx, c, "link-plus/overview", 0, nil)
}

// Groups returns group and sub-account details, defaulting to all active groups.
func (c *Client) Groups(ctx context.Context, ids ...int64) ([]Group, error) {
	return read[[]Group](ctx, c, "link-plus/subgroups/detail", 0, ids)
}

// LiquidityOverview returns tiers and rebates for the requested groups.
func (c *Client) LiquidityOverview(ctx context.Context, ids ...int64) ([]TierReport, error) {
	return read[[]TierReport](ctx, c, liquidity+"overview", 0, ids)
}

// Performance queries a date in Unix milliseconds. Zero requests the exchange default (yesterday).
func (c *Client) Performance(ctx context.Context, date int64, ids ...int64) ([]PerformanceReport, error) {
	return read[[]PerformanceReport](ctx, c, liquidity+"performance", date, ids)
}

// WeeklyResults queries the week containing date (Unix milliseconds). Zero requests the previous week.
func (c *Client) WeeklyResults(ctx context.Context, date int64, ids ...int64) ([]WeeklyReport, error) {
	return read[[]WeeklyReport](ctx, c, liquidity+"weekly-result", date, ids)
}
