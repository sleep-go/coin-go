package hkstocks

import (
	"context"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// OpenOrder is an unfinished HK Stocks order. Decimal fields retain the
// exchange's text. The snapshot uses uppercase statuses, unlike stream reports.
type OpenOrder struct {
	OrderID        string  `json:"orderId"`
	ClientOrderID  string  `json:"clientOrderId"`
	Symbol         string  `json:"symbol"`
	QuoteAsset     string  `json:"quoteAsset"`
	Side           string  `json:"side"`
	OrderType      string  `json:"orderType"`
	LimitPrice     *string `json:"limitPrice"` // HKD; nil for market orders.
	Qty            string  `json:"qty"`
	FilledQty      string  `json:"filledQty"`
	FilledNotional string  `json:"filledNotional"` // HKD.
	TotalCost      string  `json:"totalCost"`      // USDC spent, including fees.
	FilledPercent  string  `json:"filledPercent"`
	Status         string  `json:"status"`
	Session        *string `json:"session"`   // Nil for market orders.
	CreatedAt      int64   `json:"createdAt"` // Unix milliseconds.
	UpdatedAt      int64   `json:"updatedAt"` // Unix milliseconds.
}

// OpenOrders snapshots all of the caller's unfinished HK Stocks orders. Use it
// to reconcile active orders after a gap in the order-report stream; it does
// not include orders that became terminal during the gap. It requires an
// HK Stocks API key with USER_DATA access and a signing key.
func OpenOrders(ctx context.Context, c *binance.Client) ([]OpenOrder, error) {
	if c == nil || c.APIKey == "" {
		return nil, errors.New("binance hkstocks: API key is required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: marketPrefix + "order/open-orders"}).SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]OpenOrder](resp)
}
