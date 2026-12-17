package account

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// OrderAmendmentsQuery selects amendments for a single order.
// Leave FromExecutionID nil to omit it, or pass a pointer to include zero.
type OrderAmendmentsQuery struct {
	Symbol          string
	OrderID         int64
	FromExecutionID *int64
	Limit           int // Zero selects Binance's default.
}

// OrderAmendment records one change to an order's quantity or client identifier.
type OrderAmendment struct {
	Symbol            string `json:"symbol"`
	OrderID           int64  `json:"orderId"`
	ExecutionID       int64  `json:"executionId"`
	OrigClientOrderID string `json:"origClientOrderId"`
	NewClientOrderID  string `json:"newClientOrderId"`
	OrigQty           string `json:"origQty"`
	NewQty            string `json:"newQty"`
	Time              int64  `json:"time"`
}

// GetOrderAmendments returns the signed Spot amendment history for one order.
func GetOrderAmendments(ctx context.Context, client *binance.Client, q OrderAmendmentsQuery) ([]OrderAmendment, error) {
	if q.Symbol == "" || q.OrderID < 0 || q.Limit < 0 || q.Limit > 1000 || (q.FromExecutionID != nil && *q.FromExecutionID < 0) {
		return nil, errors.New("binance: invalid order amendment query")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/order/amendments"}
	req.SetNeedSign(true).SetParam("symbol", q.Symbol).SetParam("orderId", q.OrderID)
	req.SetOptionalParam("fromExecutionId", q.FromExecutionID).SetOptionalParam("limit", q.Limit)
	resp, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]OrderAmendment](resp)
}

// AccountFilter keeps the original numeric and decimal-string values of each
// filter variant, including fields introduced after this SDK was built.
type AccountFilter map[string]json.RawMessage

// FilterRateLimit describes a rate limit returned with the account filters.
type FilterRateLimit struct {
	RateLimitType string `json:"rateLimitType"`
	Interval      string `json:"interval"`
	IntervalNum   int64  `json:"intervalNum"`
	Limit         int64  `json:"limit"`
	Count         int64  `json:"count"`
}

// MyFiltersResponse contains all filters relevant to the account for one symbol.
type MyFiltersResponse struct {
	ExchangeFilters []AccountFilter   `json:"exchangeFilters"`
	SymbolFilters   []AccountFilter   `json:"symbolFilters"`
	AssetFilters    []AccountFilter   `json:"assetFilters"`
	RateLimits      []FilterRateLimit `json:"rateLimits"`
}

// GetMyFilters returns Spot account filters, including MAX_ASSET when present.
func GetMyFilters(ctx context.Context, client *binance.Client, symbol string) (*MyFiltersResponse, error) {
	if symbol == "" {
		return nil, errors.New("binance: missing symbol for account filters")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/myFilters"}
	req.SetNeedSign(true).SetParam("symbol", symbol)
	resp, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*MyFiltersResponse](resp)
}
