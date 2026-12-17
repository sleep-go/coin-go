package account

import (
	"context"
	"errors"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/wsjson"
)

// WSOrderAmendments queries signed Spot order amendment history.
func WSOrderAmendments(ctx context.Context, c *binance.Client, q OrderAmendmentsQuery) ([]OrderAmendment, error) {
	if q.Symbol == "" || q.OrderID < 0 || q.Limit < 0 || q.Limit > 1000 || q.FromExecutionID != nil && *q.FromExecutionID < 0 {
		return nil, errors.New("binance: invalid order amendment query")
	}
	req := (&binance.Request{Path: "order.amendments"}).SetNeedSign(true).SetParam("symbol", q.Symbol).SetParam("orderId", q.OrderID).SetOptionalParam("fromExecutionId", q.FromExecutionID).SetOptionalParam("limit", q.Limit)
	return wsjson.Result[[]OrderAmendment](ctx, c, req)
}

// WSMyFilters queries filters relevant to the signed Spot account and symbol.
func WSMyFilters(ctx context.Context, c *binance.Client, symbol string) (*MyFiltersResponse, error) {
	if symbol == "" {
		return nil, errors.New("binance: missing symbol for account filters")
	}
	return wsjson.Result[*MyFiltersResponse](ctx, c, (&binance.Request{Path: "myFilters"}).SetNeedSign(true).SetParam("symbol", symbol))
}
