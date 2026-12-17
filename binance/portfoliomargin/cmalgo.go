package portfoliomargin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const cmAlgoBase = "/papi/v1/cm/algo/"

// CMAlgoOrder is the common query result for Portfolio Margin COIN-M algo
// orders. Optional fields use pointers to distinguish omitted and zero
// values. Prices, quantities and the resulting order ID are wire strings.
type CMAlgoOrder struct {
	AlgoID                  *int64  `json:"algoId,omitempty"`
	ClientAlgoID            *string `json:"clientAlgoId,omitempty"`
	AlgoType                *string `json:"algoType,omitempty"`
	OrderType               *string `json:"orderType,omitempty"`
	Symbol                  *string `json:"symbol,omitempty"`
	Side                    *string `json:"side,omitempty"`
	PositionSide            *string `json:"positionSide,omitempty"`
	TimeInForce             *string `json:"timeInForce,omitempty"`
	Quantity                *string `json:"quantity,omitempty"`
	AlgoStatus              *string `json:"algoStatus,omitempty"`
	ActualOrderID           *string `json:"actualOrderId,omitempty"`
	ActualPrice             *string `json:"actualPrice,omitempty"`
	TriggerPrice            *string `json:"triggerPrice,omitempty"`
	Price                   *string `json:"price,omitempty"`
	SelfTradePreventionMode *string `json:"selfTradePreventionMode,omitempty"`
	WorkingType             *string `json:"workingType,omitempty"`
	PriceMatch              *string `json:"priceMatch,omitempty"`
	ClosePosition           *bool   `json:"closePosition,omitempty"`
	PriceProtect            *bool   `json:"priceProtect,omitempty"`
	ReduceOnly              *bool   `json:"reduceOnly,omitempty"`
	CreateTime              *int64  `json:"createTime,omitempty"`
	UpdateTime              *int64  `json:"updateTime,omitempty"`
	TriggerTime             *int64  `json:"triggerTime,omitempty"`
	GoodTillDate            *int64  `json:"goodTillDate,omitempty"`
}

// CMAlgoOrderQuery identifies an individual COIN-M algo order.
type CMAlgoOrderQuery struct {
	AlgoID       *int64
	ClientAlgoID string
}

// CMOpenAlgoOrdersQuery filters open COIN-M algo orders. All filters are optional.
type CMOpenAlgoOrdersQuery struct {
	AlgoType string
	Symbol   string
	AlgoID   *int64
}

// CMAlgoOrderHistoryQuery filters COIN-M algo order history. Symbol is
// required. StartTime and EndTime are Unix milliseconds.
type CMAlgoOrderHistoryQuery struct {
	Symbol    string
	AlgoID    *int64
	StartTime *int64
	EndTime   *int64
	Limit     *int64
}

// GetCMAlgoOrder queries the individual order using the signed Portfolio
// Margin transport. Configure c for https://papi.binance.com.
func GetCMAlgoOrder(ctx context.Context, c *binance.Client, q CMAlgoOrderQuery) (*CMAlgoOrder, error) {
	req := newCMAlgoQuery("algoOrder")
	setCMAlgoInt(req, "algoId", q.AlgoID)
	if q.ClientAlgoID != "" {
		req.SetParam("clientAlgoId", q.ClientAlgoID)
	}
	return doCMAlgoQuery[*CMAlgoOrder](ctx, c, req)
}

// ListOpenCMAlgoOrders returns the current open orders matching the given filters.
func ListOpenCMAlgoOrders(ctx context.Context, c *binance.Client, q CMOpenAlgoOrdersQuery) ([]CMAlgoOrder, error) {
	req := newCMAlgoQuery("openAlgoOrders")
	if q.AlgoType != "" {
		req.SetParam("algoType", q.AlgoType)
	}
	if q.Symbol != "" {
		req.SetParam("symbol", q.Symbol)
	}
	setCMAlgoInt(req, "algoId", q.AlgoID)
	return doCMAlgoQuery[[]CMAlgoOrder](ctx, c, req)
}

// ListCMAlgoOrderHistory returns the orders matching the specified history filter.
func ListCMAlgoOrderHistory(ctx context.Context, c *binance.Client, q CMAlgoOrderHistoryQuery) ([]CMAlgoOrder, error) {
	if strings.TrimSpace(q.Symbol) == "" {
		return nil, errors.New("binance portfolio margin: symbol is required")
	}
	req := newCMAlgoQuery("allAlgoOrders")
	req.SetParam("symbol", q.Symbol)
	setCMAlgoInt(req, "algoId", q.AlgoID)
	setCMAlgoInt(req, "startTime", q.StartTime)
	setCMAlgoInt(req, "endTime", q.EndTime)
	setCMAlgoInt(req, "limit", q.Limit)
	return doCMAlgoQuery[[]CMAlgoOrder](ctx, c, req)
}

func newCMAlgoQuery(path string) *binance.Request {
	return (&binance.Request{Method: http.MethodGet, Path: cmAlgoBase + path}).SetNeedSign(true)
}

func setCMAlgoInt(r *binance.Request, key string, value *int64) {
	if value != nil {
		r.SetParam(key, *value)
	}
}

func doCMAlgoQuery[T any](ctx context.Context, c *binance.Client, r *binance.Request) (T, error) {
	var zero T
	if c == nil {
		return zero, errors.New("binance portfolio margin: REST client is required")
	}
	resp, err := c.Do(ctx, r)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}
