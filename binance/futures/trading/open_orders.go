package trading

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// OpenOrder contains the USDⓈ-M open order result.
type OpenOrder struct {
	AvgPrice                string `json:"avgPrice"`
	ClientOrderID           string `json:"clientOrderId"`
	CumQuote                string `json:"cumQuote"`
	ExecutedQty             string `json:"executedQty"`
	OrderID                 int64  `json:"orderId"`
	OrigQty                 string `json:"origQty"`
	OrigType                string `json:"origType"`
	Price                   string `json:"price"`
	ReduceOnly              bool   `json:"reduceOnly"`
	Side                    string `json:"side"`
	Status                  string `json:"status"`
	PositionSide            string `json:"positionSide"`
	StopPrice               string `json:"stopPrice"`
	ClosePosition           bool   `json:"closePosition"`
	Symbol                  string `json:"symbol"`
	Time                    int64  `json:"time"`
	TimeInForce             string `json:"timeInForce"`
	Type                    string `json:"type"`
	ActivatePrice           string `json:"activatePrice"`
	PriceRate               string `json:"priceRate"`
	UpdateTime              int64  `json:"updateTime"`
	WorkingType             string `json:"workingType"`
	PriceProtect            bool   `json:"priceProtect"`
	PriceMatch              string `json:"priceMatch"`
	SelfTradePreventionMode string `json:"selfTradePreventionMode"`
	GoodTillDate            int64  `json:"goodTillDate"`
}

// ForceOrder contains the USDⓈ-M force order result.
type ForceOrder struct {
	OrderID       int64  `json:"orderId"`
	Symbol        string `json:"symbol"`
	Pair          string `json:"pair"`
	Status        string `json:"status"`
	ClientOrderID string `json:"clientOrderId"`
	Price         string `json:"price"`
	AvgPrice      string `json:"avgPrice"`
	OrigQty       string `json:"origQty"`
	ExecutedQty   string `json:"executedQty"`
	CumQuote      string `json:"cumQuote"`
	CumBase       string `json:"cumBase"`
	TimeInForce   string `json:"timeInForce"`
	Type          string `json:"type"`
	ReduceOnly    bool   `json:"reduceOnly"`
	ClosePosition bool   `json:"closePosition"`
	Side          string `json:"side"`
	PositionSide  string `json:"positionSide"`
	StopPrice     string `json:"stopPrice"`
	WorkingType   string `json:"workingType"`
	OrigType      string `json:"origType"`
	Time          int64  `json:"time"`
	UpdateTime    int64  `json:"updateTime"`
}

// GetOpenOrders returns all open orders when symbol is empty.
func GetOpenOrders(ctx context.Context, c *binance.Client, symbol string) ([]OpenOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/openOrders"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]OpenOrder](resp)
}

// GetOpenOrder calls GET /fapi/v1/openOrder.
func GetOpenOrder(ctx context.Context, c *binance.Client, symbol string, orderId int64) (*OpenOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/openOrder"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetParam("orderId", orderId)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*OpenOrder](resp)
}

// GetOpenOrderByClientID calls GET /fapi/v1/openOrder.
func GetOpenOrderByClientID(ctx context.Context, c *binance.Client, symbol string, origClientOrderId string) (*OpenOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/openOrder"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetParam("origClientOrderId", origClientOrderId)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*OpenOrder](resp)
}

// GetForceOrders calls GET /fapi/v1/forceOrders.
func GetForceOrders(ctx context.Context, c *binance.Client, symbol string, autoCloseType string, startTime int64, endTime int64, limit int64) ([]ForceOrder, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/forceOrders"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	req.SetOptionalParam("autoCloseType", autoCloseType)
	req.SetOptionalParam("startTime", startTime)
	req.SetOptionalParam("endTime", endTime)
	req.SetOptionalParam("limit", limit)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]ForceOrder](resp)
}
