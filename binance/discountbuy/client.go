// Package discountbuy implements the Binance Advanced Earn Discount Buy REST API.
package discountbuy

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

const basePath = "/sapi/v1/accumulator/product"

type Client struct{ rest *binance.Client }

// NewClient uses the supplied Binance Spot REST client's transport and signing configuration.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

type PageParams struct {
	PageIndex int64
	PageSize  int64
}

type Page[T any] struct {
	Total int64 `json:"total"`
	List  []T   `json:"list"`
}

func (p PageParams) query() (url.Values, error) {
	if p.PageIndex < 1 || p.PageSize < 10 || p.PageSize > 100 {
		return nil, errors.New("binance discount buy: pageIndex must be positive and pageSize must be in 10..100")
	}
	return url.Values{"pageIndex": {strconv.FormatInt(p.PageIndex, 10)}, "pageSize": {strconv.FormatInt(p.PageSize, 10)}}, nil
}

type ProductParams struct {
	PageParams
	TargetAsset string
	InvestAsset string
	RecvWindow  int64 // Optional, in milliseconds.
}

func query[T any](ctx context.Context, c *Client, path string, signed bool, values url.Values) (*T, error) {
	req := (&binance.Request{Method: http.MethodGet, Path: basePath + path}).SetNeedSign(signed)
	for key := range values {
		req.SetParam(key, values.Get(key))
	}
	return call[T](ctx, c, req)
}

func call[T any](ctx context.Context, c *Client, req *binance.Request) (*T, error) {
	if c == nil || c.rest == nil {
		return nil, errors.New("binance discount buy: REST client is required")
	}
	resp, err := c.rest.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	body, err := utils.ParseHttpResponse[T](resp)
	if err != nil {
		return nil, err
	}
	return &body, nil
}

// Products lists available Discount Buy products. This endpoint does not require signing.
func (c *Client) Products(ctx context.Context, p ProductParams) (*Page[Product], error) {
	v, err := p.PageParams.query()
	if err != nil {
		return nil, err
	}
	if p.RecvWindow < 0 || p.RecvWindow > 60000 {
		return nil, errors.New("binance discount buy: recvWindow must be in 0..60000 milliseconds")
	}
	if p.RecvWindow > 0 {
		v.Set("recvWindow", strconv.FormatInt(p.RecvWindow, 10))
	}
	if p.TargetAsset != "" {
		v.Set("targetAsset", p.TargetAsset)
	}
	if p.InvestAsset != "" {
		v.Set("investAsset", p.InvestAsset)
	}
	return query[Page[Product]](ctx, c, "/list", false, v)
}

// Holdings returns the aggregate value held in Discount Buy positions.
func (c *Client) Holdings(ctx context.Context) (*Holdings, error) {
	return query[Holdings](ctx, c, "/sum-holding", true, nil)
}

type PositionParams struct {
	PageParams
	Status string // Optional purchase status; leave empty for all statuses.
}

// Positions lists Discount Buy positions for the authenticated account.
func (c *Client) Positions(ctx context.Context, p PositionParams) (*Page[Position], error) {
	v, err := p.PageParams.query()
	if err != nil {
		return nil, err
	}
	if p.Status != "" {
		v.Set("status", p.Status)
	}
	return query[Page[Position]](ctx, c, "/position/list", true, v)
}

type SubscribeParams struct {
	ProjectID     int64  // Numeric representation of Product.ID.
	OrderID       string // Decimal representation of Product.OrderID.
	DepositAmount string // Positive decimal text, not a floating-point number.
}

var decimal = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// Subscribe places a Discount Buy subscription without application-level retries.
// Verify the position before attempting another subscription after a timeout.
func (c *Client) Subscribe(ctx context.Context, p SubscribeParams) (*Subscription, error) {
	if p.ProjectID <= 0 || strings.TrimSpace(p.OrderID) == "" || !decimal.MatchString(p.DepositAmount) || strings.Trim(p.DepositAmount, "0.") == "" {
		return nil, errors.New("binance discount buy: positive project ID, order ID and positive decimal deposit are required")
	}
	req := (&binance.Request{Method: http.MethodPost, Path: basePath + "/subscribe"}).SetNeedFormSign().
		SetFormParam("projectId", strconv.FormatInt(p.ProjectID, 10)).
		SetFormParam("orderId", p.OrderID).
		SetFormParam("depositAmount", p.DepositAmount)
	return call[Subscription](ctx, c, req)
}
