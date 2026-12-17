package trading

import (
	"context"
	"fmt"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// AlgoID identifies one algorithmic order. Supply exactly one ID.
type AlgoID struct {
	ID       int64
	ClientID string
}

// AlgoOrderParams describes a conditional order. Use decimal strings rather
// than floats and optional booleans to distinguish explicit false from absent.
type AlgoOrderParams struct {
	AlgoType, Symbol, Side, Type                            string
	PositionSide, TimeInForce                               string
	Quantity, Price, TriggerPrice                           string
	WorkingType, PriceMatch                                 string
	ClosePosition, PriceProtect, ReduceOnly                 *bool
	ActivatePrice, CallbackRate                             string
	ClientAlgoID, NewOrderRespType, SelfTradePreventionMode string
	GoodTillDate                                            int64
}

// PlaceAlgoOrder sends a new conditional order. It does not retry.
func PlaceAlgoOrder(ctx context.Context, c *binance.Client, p AlgoOrderParams) (*AlgoOrder, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/algoOrder"}
	req.SetParam("algoType", p.AlgoType).SetParam("symbol", p.Symbol)
	req.SetParam("side", p.Side).SetParam("type", p.Type)
	req.SetOptionalParam("positionSide", p.PositionSide)
	req.SetOptionalParam("timeInForce", p.TimeInForce)
	req.SetOptionalParam("quantity", p.Quantity)
	req.SetOptionalParam("price", p.Price)
	req.SetOptionalParam("triggerPrice", p.TriggerPrice)
	req.SetOptionalParam("workingType", p.WorkingType)
	req.SetOptionalParam("priceMatch", p.PriceMatch)
	req.SetOptionalParam("closePosition", p.ClosePosition)
	req.SetOptionalParam("priceProtect", p.PriceProtect)
	req.SetOptionalParam("reduceOnly", p.ReduceOnly)
	req.SetOptionalParam("activatePrice", p.ActivatePrice)
	req.SetOptionalParam("callbackRate", p.CallbackRate)
	req.SetOptionalParam("clientAlgoId", p.ClientAlgoID)
	req.SetOptionalParam("newOrderRespType", p.NewOrderRespType)
	req.SetOptionalParam("selfTradePreventionMode", p.SelfTradePreventionMode)
	req.SetOptionalParam("goodTillDate", p.GoodTillDate)
	return doTrade[*AlgoOrder](ctx, c, req)
}

func doTrade[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	resp, err := c.Do(ctx, req.SetNeedSign(true))
	if err != nil {
		var zero T
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

func byAlgoID[T any](ctx context.Context, c *binance.Client, method string, id AlgoID) (*T, error) {
	if id.ID < 0 || (id.ID == 0) == (id.ClientID == "") {
		return nil, fmt.Errorf("binance: supply exactly one algoId or clientAlgoId")
	}
	req := &binance.Request{Method: method, Path: "/fapi/v1/algoOrder"}
	req.SetOptionalParam("algoId", id.ID).SetOptionalParam("clientAlgoId", id.ClientID)
	return doTrade[*T](ctx, c, req)
}

// GetAlgoOrder looks up one conditional order by exchange or client ID.
func GetAlgoOrder(ctx context.Context, c *binance.Client, id AlgoID) (*AlgoOrder, error) {
	return byAlgoID[AlgoOrder](ctx, c, http.MethodGet, id)
}

// CancelAlgoOrder cancels a single conditional order.
func CancelAlgoOrder(ctx context.Context, c *binance.Client, id AlgoID) (*AlgoCancellation, error) {
	return byAlgoID[AlgoCancellation](ctx, c, http.MethodDelete, id)
}

// CancelOpenAlgoOrders cancels the symbol's open conditional orders.
func CancelOpenAlgoOrders(ctx context.Context, c *binance.Client, symbol string) (*TradeResult, error) {
	req := &binance.Request{Method: http.MethodDelete, Path: "/fapi/v1/algoOpenOrders"}
	return doTrade[*TradeResult](ctx, c, req.SetParam("symbol", symbol))
}

// OpenAlgoFilter selects open conditional orders; zero values are omitted.
type OpenAlgoFilter struct {
	Symbol, AlgoType string
	AlgoID           int64
}

// GetOpenAlgoOrders queries active conditional orders.
func GetOpenAlgoOrders(ctx context.Context, c *binance.Client, f OpenAlgoFilter) ([]AlgoOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/openAlgoOrders"}
	req.SetOptionalParam("symbol", f.Symbol).SetOptionalParam("algoType", f.AlgoType).SetOptionalParam("algoId", f.AlgoID)
	return doTrade[[]AlgoOrder](ctx, c, req)
}

// AlgoHistoryFilter specifies the required symbol and optional history bounds.
type AlgoHistoryFilter struct {
	Symbol                            string
	AlgoID, StartTime, EndTime, Limit int64
}

// GetAlgoOrders reads conditional order history.
func GetAlgoOrders(ctx context.Context, c *binance.Client, f AlgoHistoryFilter) ([]AlgoOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/allAlgoOrders"}
	req.SetParam("symbol", f.Symbol).SetOptionalParam("algoId", f.AlgoID)
	req.SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime).SetOptionalParam("limit", f.Limit)
	return doTrade[[]AlgoOrder](ctx, c, req)
}

// SignTradFiPerpsAgreement accepts the TradFi perpetual futures agreement for
// the account. This is a state-changing request, not a contract status query.
func SignTradFiPerpsAgreement(ctx context.Context, c *binance.Client) (*TradeResult, error) {
	return doTrade[*TradeResult](ctx, c, &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/stock/contract"})
}

// TradeResult contains the status of a trade configuration request.
type TradeResult struct {
	Code int64  `json:"code"`
	Msg  string `json:"msg"`
}

// AlgoCancellation is returned after cancelling one conditional order.
type AlgoCancellation struct {
	AlgoID       int64  `json:"algoId"`
	ClientAlgoID string `json:"clientAlgoId"`
	Code         string `json:"code"`
	Msg          string `json:"msg"`
}

// AlgoOrder is an order snapshot. Execution fields are only present once an
// actual order has been triggered.
type AlgoOrder struct {
	AlgoID                  int64  `json:"algoId"`
	ClientAlgoID            string `json:"clientAlgoId"`
	AlgoType                string `json:"algoType"`
	OrderType               string `json:"orderType"`
	Symbol                  string `json:"symbol"`
	Side                    string `json:"side"`
	PositionSide            string `json:"positionSide"`
	TimeInForce             string `json:"timeInForce"`
	Quantity                string `json:"quantity"`
	AlgoStatus              string `json:"algoStatus"`
	TriggerPrice            string `json:"triggerPrice"`
	Price                   string `json:"price"`
	IcebergQuantity         string `json:"icebergQuantity"`
	SelfTradePreventionMode string `json:"selfTradePreventionMode"`
	WorkingType             string `json:"workingType"`
	PriceMatch              string `json:"priceMatch"`
	ClosePosition           bool   `json:"closePosition"`
	PriceProtect            bool   `json:"priceProtect"`
	ReduceOnly              bool   `json:"reduceOnly"`
	ActivatePrice           string `json:"activatePrice"`
	CallbackRate            string `json:"callbackRate"`
	CreateTime              int64  `json:"createTime"`
	UpdateTime              int64  `json:"updateTime"`
	TriggerTime             int64  `json:"triggerTime"`
	GoodTillDate            int64  `json:"goodTillDate"`
	ActualOrderID           string `json:"actualOrderId"`
	ActualPrice             string `json:"actualPrice"`
	ActualType              string `json:"actualType"`
	ActualQty               string `json:"actualQty"`
	TPOrderType             string `json:"tpOrderType"`
	TPTriggerPrice          string `json:"tpTriggerPrice"`
	TPPrice                 string `json:"tpPrice"`
	SLTriggerPrice          string `json:"slTriggerPrice"`
	SLPrice                 string `json:"slPrice"`
}
