package portfoliomargin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// CMAlgoOrderRequest defines a Portfolio Margin COIN-M algo order. The
// numeric parameters are exact decimal text; empty values are omitted.
// AlgoType, Symbol, Side, and Type are required.
type CMAlgoOrderRequest struct {
	AlgoType, Symbol, Side, Type                                                     string
	PositionSide, TimeInForce                                                        string
	Quantity, Price, TriggerPrice, ActivatePrice, CallbackRate                       json.Number
	WorkingType, PriceMatch, ClientAlgoID, NewOrderRespType, SelfTradePreventionMode string
	ClosePosition, PriceProtect, ReduceOnly                                          *bool
}

// CMAlgoOrderCreated is the exchange's response to creating an algo order.
type CMAlgoOrderCreated struct {
	CMAlgoOrder
	ActivatePrice *string `json:"activatePrice,omitempty"`
	CallbackRate  *string `json:"callbackRate,omitempty"`
}

// CMAlgoOrderCancelled is the exchange's response to a single cancellation.
type CMAlgoOrderCancelled struct {
	Complete *bool `json:"complete,omitempty"`
}

// CMAlgoOrdersCancelled is the exchange's response to cancellation by symbol.
type CMAlgoOrdersCancelled struct {
	Code *int32  `json:"code,omitempty"`
	Msg  *string `json:"msg,omitempty"`
}

// CreateCMAlgoOrder sends a signed request to create an algo order. Use a
// client configured for Portfolio Margin (https://papi.binance.com). A
// transport error does not establish whether the order was accepted.
func CreateCMAlgoOrder(ctx context.Context, c *binance.Client, p CMAlgoOrderRequest) (*CMAlgoOrderCreated, error) {
	if p.AlgoType != "CONDITIONAL" || strings.TrimSpace(p.Symbol) == "" || strings.TrimSpace(p.Side) == "" || strings.TrimSpace(p.Type) == "" {
		return nil, errors.New("binance portfolio margin: CONDITIONAL algoType, symbol, side, and type are required")
	}
	if p.Price != "" && p.PriceMatch != "" {
		return nil, errors.New("binance portfolio margin: price and priceMatch cannot be used together")
	}
	if p.ClosePosition != nil && *p.ClosePosition {
		if p.Quantity != "" || p.ReduceOnly != nil {
			return nil, errors.New("binance portfolio margin: closePosition=true cannot be used with quantity or reduceOnly")
		}
		if p.Type != "STOP_MARKET" && p.Type != "TAKE_PROFIT_MARKET" {
			return nil, errors.New("binance portfolio margin: closePosition=true requires STOP_MARKET or TAKE_PROFIT_MARKET")
		}
	}
	if p.ReduceOnly != nil && (p.PositionSide == "LONG" || p.PositionSide == "SHORT") {
		return nil, errors.New("binance portfolio margin: reduceOnly cannot be used in Hedge Mode")
	}

	req := (&binance.Request{Method: http.MethodPost, Path: cmAlgoBase + "order"}).SetNeedSign(true)
	for _, v := range []struct{ key, value string }{
		{"algoType", p.AlgoType}, {"symbol", p.Symbol}, {"side", p.Side}, {"type", p.Type},
		{"positionSide", p.PositionSide}, {"timeInForce", p.TimeInForce}, {"workingType", p.WorkingType},
		{"priceMatch", p.PriceMatch}, {"clientAlgoId", p.ClientAlgoID}, {"newOrderRespType", p.NewOrderRespType},
		{"selfTradePreventionMode", p.SelfTradePreventionMode},
	} {
		if v.value != "" {
			req.SetParam(v.key, v.value)
		}
	}
	for _, v := range []struct {
		key   string
		value json.Number
	}{
		{"quantity", p.Quantity}, {"price", p.Price}, {"triggerPrice", p.TriggerPrice}, {"activatePrice", p.ActivatePrice}, {"callbackRate", p.CallbackRate},
	} {
		if v.value == "" {
			continue
		}
		if _, e := json.Marshal(v.value); e != nil {
			return nil, fmt.Errorf("binance portfolio margin: invalid decimal %s", v.key)
		}
		req.SetParam(v.key, v.value.String())
	}
	for _, v := range []struct {
		key   string
		value *bool
	}{
		{"closePosition", p.ClosePosition}, {"priceProtect", p.PriceProtect}, {"reduceOnly", p.ReduceOnly},
	} {
		if v.value != nil {
			req.SetParam(v.key, *v.value)
		}
	}
	return doCMAlgoQuery[*CMAlgoOrderCreated](ctx, c, req)
}

// CancelCMAlgoOrder sends a signed cancellation for the supplied algo order
// identity. The SDK does not retry when the outcome is unknown.
func CancelCMAlgoOrder(ctx context.Context, c *binance.Client, q CMAlgoOrderQuery) (*CMAlgoOrderCancelled, error) {
	if q.AlgoID == nil && strings.TrimSpace(q.ClientAlgoID) == "" {
		return nil, errors.New("binance portfolio margin: algoId or clientAlgoId is required")
	}
	req := (&binance.Request{Method: http.MethodDelete, Path: cmAlgoBase + "order"}).SetNeedSign(true)
	setCMAlgoInt(req, "algoId", q.AlgoID)
	if q.ClientAlgoID != "" {
		req.SetParam("clientAlgoId", q.ClientAlgoID)
	}
	return doCMAlgoQuery[*CMAlgoOrderCancelled](ctx, c, req)
}

// CancelAllCMAlgoOrders sends a signed cancellation for all open algo orders
// on the supplied symbol.
func CancelAllCMAlgoOrders(ctx context.Context, c *binance.Client, symbol string) (*CMAlgoOrdersCancelled, error) {
	if strings.TrimSpace(symbol) == "" {
		return nil, errors.New("binance portfolio margin: symbol is required")
	}
	req := (&binance.Request{Method: http.MethodDelete, Path: cmAlgoBase + "allOpenOrders"}).SetNeedSign(true)
	req.SetParam("symbol", symbol)
	return doCMAlgoQuery[*CMAlgoOrdersCancelled](ctx, c, req)
}
