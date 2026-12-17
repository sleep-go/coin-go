package wsapi

import (
	"context"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/trading"
)

// OrderRef identifies an order by exchange-assigned or client-assigned ID.
type OrderRef struct {
	Symbol        string
	OrderID       int64
	ClientOrderID string
}

func (id OrderRef) validate() error {
	if id.Symbol == "" {
		return fmt.Errorf("wsapi: symbol is required")
	}
	if id.OrderID < 0 || (id.OrderID == 0 && id.ClientOrderID == "") {
		return fmt.Errorf("wsapi: positive orderId or origClientOrderId required")
	}
	return nil
}

func (id OrderRef) params(r *binance.Request) {
	r.SetParam("symbol", id.Symbol).SetOptionalParam("orderId", id.OrderID).SetOptionalParam("origClientOrderId", id.ClientOrderID)
}

// Order is the returned USD-M regular order state.
type Order struct {
	trading.OpenOrder
	CumQty   string `json:"cumQty"`
	ModifyID *int64 `json:"modifyId"`
}

// OrderStatus locates a regular order.
func (c *Client) OrderStatus(ctx context.Context, id OrderRef) (*Response[Order], error) {
	if err := id.validate(); err != nil {
		return nil, err
	}
	return send[Order](ctx, c, "order.status", signed, id.params)
}

// CancelOrder asks the exchange to cancel a regular order.
func (c *Client) CancelOrder(ctx context.Context, id OrderRef) (*Response[Order], error) {
	if err := id.validate(); err != nil {
		return nil, err
	}
	return send[Order](ctx, c, "order.cancel", signed, id.params)
}

// ModifyOrderParams supplies the replacement price and quantity as decimal strings.
type ModifyOrderParams struct {
	OrderRef
	Side, Quantity, Price, PriceMatch string
	ModifyID                          *int64
	ReduceOnly                        *bool
}

// ModifyOrder requests an amendment to a regular limit order.
func (c *Client) ModifyOrder(ctx context.Context, p ModifyOrderParams) (*Response[Order], error) {
	if err := p.OrderRef.validate(); err != nil {
		return nil, err
	}
	if !validSide(p.Side) || p.Quantity == "" || p.Price == "" {
		return nil, fmt.Errorf("wsapi: side, quantity and price required")
	}
	return send[Order](ctx, c, "order.modify", signed, func(r *binance.Request) {
		p.OrderRef.params(r)
		r.SetParam("side", p.Side).SetParam("quantity", p.Quantity).SetParam("price", p.Price)
		r.SetOptionalParam("priceMatch", p.PriceMatch).SetOptionalParam("reduceOnly", p.ReduceOnly)
		if p.ModifyID != nil {
			r.SetParam("modifyId", *p.ModifyID)
		}
	})
}

// OrderParams describes a regular USD-M order. Decimal values are strings.
// Explicit false is distinct from omitted for ReduceOnly.
type OrderParams struct {
	Symbol, Side, Type                                       string
	PositionSide, TimeInForce, PriceMatch                    string
	Price, Quantity                                          string
	ClientOrderID, NewOrderRespType, SelfTradePreventionMode string
	ReduceOnly                                               *bool
	GoodTillDate                                             int64
}

// PlaceOrder submits a regular order once. After timeout, check its status
// rather than resending automatically.
func (c *Client) PlaceOrder(ctx context.Context, p OrderParams) (*Response[Order], error) {
	if p.Symbol == "" || p.Type == "" || !validSide(p.Side) {
		return nil, fmt.Errorf("wsapi: symbol, order type and BUY/SELL side required")
	}
	return send[Order](ctx, c, "order.place", signed, func(r *binance.Request) {
		r.SetParam("symbol", p.Symbol).SetParam("side", p.Side).SetParam("type", p.Type)
		r.SetOptionalParam("positionSide", p.PositionSide).SetOptionalParam("timeInForce", p.TimeInForce)
		r.SetOptionalParam("price", p.Price).SetOptionalParam("quantity", p.Quantity).SetOptionalParam("priceMatch", p.PriceMatch)
		r.SetOptionalParam("newClientOrderId", p.ClientOrderID).SetOptionalParam("newOrderRespType", p.NewOrderRespType)
		r.SetOptionalParam("selfTradePreventionMode", p.SelfTradePreventionMode).SetOptionalParam("reduceOnly", p.ReduceOnly)
		r.SetOptionalParam("goodTillDate", p.GoodTillDate)
	})
}

// PlaceAlgoOrder submits one conditional order via WebSocket.
func (c *Client) PlaceAlgoOrder(ctx context.Context, p trading.AlgoOrderParams) (*Response[trading.AlgoOrder], error) {
	if p.AlgoType == "" || p.Symbol == "" || p.Type == "" || !validSide(p.Side) {
		return nil, fmt.Errorf("wsapi: algoType, symbol, order type and BUY/SELL side required")
	}
	return send[trading.AlgoOrder](ctx, c, "algoOrder.place", signed, func(r *binance.Request) {
		r.SetParam("algoType", p.AlgoType).SetParam("symbol", p.Symbol).SetParam("side", p.Side).SetParam("type", p.Type)
		r.SetOptionalParam("positionSide", p.PositionSide).SetOptionalParam("timeInForce", p.TimeInForce)
		r.SetOptionalParam("quantity", p.Quantity).SetOptionalParam("price", p.Price).SetOptionalParam("triggerPrice", p.TriggerPrice)
		r.SetOptionalParam("workingType", p.WorkingType).SetOptionalParam("priceMatch", p.PriceMatch)
		r.SetOptionalParam("closePosition", p.ClosePosition).SetOptionalParam("priceProtect", p.PriceProtect).SetOptionalParam("reduceOnly", p.ReduceOnly)
		r.SetOptionalParam("activatePrice", p.ActivatePrice).SetOptionalParam("callbackRate", p.CallbackRate)
		r.SetOptionalParam("clientAlgoId", p.ClientAlgoID).SetOptionalParam("newOrderRespType", p.NewOrderRespType)
		r.SetOptionalParam("selfTradePreventionMode", p.SelfTradePreventionMode).SetOptionalParam("goodTillDate", p.GoodTillDate)
	})
}

// CancelAlgoOrder cancels a conditional order identified by exactly one ID.
func (c *Client) CancelAlgoOrder(ctx context.Context, id trading.AlgoID) (*Response[trading.AlgoCancellation], error) {
	if id.ID < 0 || (id.ID == 0) == (id.ClientID == "") {
		return nil, fmt.Errorf("wsapi: supply exactly one algoId or clientAlgoId")
	}
	return send[trading.AlgoCancellation](ctx, c, "algoOrder.cancel", signed, func(r *binance.Request) {
		r.SetOptionalParam("algoId", id.ID).SetOptionalParam("clientAlgoId", id.ClientID)
	})
}
func validSide(side string) bool { return side == "BUY" || side == "SELL" }
