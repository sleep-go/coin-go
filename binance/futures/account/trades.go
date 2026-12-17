package account

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// TradeFilter selects a symbol's fills. Nil IDs are omitted; a non-nil FromID
// can explicitly request the first trade. Do not combine FromID with times.
type TradeFilter struct {
	Symbol             string
	OrderID, FromID    *int64
	StartTime, EndTime int64
	Limit              int64
}

// GetUserTrades returns the user's USDⓈ-M fills, including realized PnL.
func GetUserTrades(ctx context.Context, c *binance.Client, filter TradeFilter) ([]Trade, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/userTrades"}
	req.SetNeedSign(true).SetParam("symbol", filter.Symbol)
	req.SetOptionalParam("orderId", filter.OrderID)
	req.SetOptionalParam("fromId", filter.FromID)
	req.SetOptionalParam("startTime", filter.StartTime)
	req.SetOptionalParam("endTime", filter.EndTime)
	req.SetOptionalParam("limit", filter.Limit)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]Trade](resp)
}
