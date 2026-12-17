package margin

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// OrderList is a linked order list and its member orders. Reports are present
// only for endpoints and response types that return detailed order data.
type OrderList struct {
	OrderListID       int64             `json:"orderListId"`
	ContingencyType   string            `json:"contingencyType"`
	ListStatusType    string            `json:"listStatusType"`
	ListOrderStatus   string            `json:"listOrderStatus"`
	ListClientOrderID string            `json:"listClientOrderId"`
	TransactionTime   int64             `json:"transactionTime"`
	Symbol            string            `json:"symbol"`
	IsIsolated        bool              `json:"isIsolated"`
	Orders            []OrderListMember `json:"orders"`
	OrderReports      []Order           `json:"orderReports"`
}

// OrderListOptions are the options common to submitting OCO, OTO and OTOCO lists.
type OrderListOptions struct {
	OrderScope
	ListClientOrderID, ResponseType, SideEffectType, SelfTradePreventionMode string
	AutoRepayAtCancel                                                        *bool
}

func (o OrderListOptions) apply(req *binance.Request) error {
	if err := o.OrderScope.apply(req, true); err != nil {
		return err
	}
	req.SetOptionalParam("listClientOrderId", o.ListClientOrderID).SetOptionalParam("newOrderRespType", o.ResponseType).SetOptionalParam("sideEffectType", o.SideEffectType).SetOptionalParam("selfTradePreventionMode", o.SelfTradePreventionMode)
	if o.AutoRepayAtCancel != nil {
		req.SetParam("autoRepayAtCancel", *o.AutoRepayAtCancel)
	}
	return nil
}

func validOrderSide(side string) bool { return side == "BUY" || side == "SELL" }

func missing(fields ...string) bool {
	for _, f := range fields {
		if strings.TrimSpace(f) == "" {
			return true
		}
	}
	return false
}

// OCOOptions describes a limit leg and a contingent stop leg. Prices and
// quantities are decimal strings; Binance validates their relationship.
type OCOOptions struct {
	OrderListOptions
	Side, Quantity, Price, StopPrice                                             string
	LimitClientOrderID, LimitIcebergQuantity                                     string
	StopClientOrderID, StopLimitPrice, StopIcebergQuantity, StopLimitTimeInForce string
}

// SubmitOCO submits a linked pair of one-cancels-the-other orders.
func SubmitOCO(ctx context.Context, c *binance.Client, o OCOOptions) (*OrderList, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/order/oco"}
	if err := o.OrderListOptions.apply(req); err != nil {
		return nil, err
	}
	if !validOrderSide(o.Side) || missing(o.Quantity, o.Price, o.StopPrice) {
		return nil, fmt.Errorf("binance margin: OCO needs side, quantity, price and stop price")
	}
	req.SetParam("side", o.Side).SetParam("quantity", o.Quantity).SetParam("price", o.Price).SetParam("stopPrice", o.StopPrice)
	req.SetOptionalParam("limitClientOrderId", o.LimitClientOrderID).SetOptionalParam("limitIcebergQty", o.LimitIcebergQuantity).SetOptionalParam("stopClientOrderId", o.StopClientOrderID).SetOptionalParam("stopLimitPrice", o.StopLimitPrice).SetOptionalParam("stopIcebergQty", o.StopIcebergQuantity).SetOptionalParam("stopLimitTimeInForce", o.StopLimitTimeInForce)
	return query[*OrderList](ctx, c, req.SetNeedSign(true))
}

// WorkingLeg is the triggering limit order of an OTO or OTOCO list.
type WorkingLeg struct {
	Type, Side, Price, Quantity, ClientOrderID, IcebergQuantity, TimeInForce string
}

func (w WorkingLeg) apply(req *binance.Request) error {
	if !validOrderSide(w.Side) || missing(w.Type, w.Price, w.Quantity) {
		return fmt.Errorf("binance margin: working order needs type, side, price and quantity")
	}
	req.SetParam("workingType", w.Type).SetParam("workingSide", w.Side).SetParam("workingPrice", w.Price).SetParam("workingQuantity", w.Quantity).SetOptionalParam("workingClientOrderId", w.ClientOrderID).SetOptionalParam("workingIcebergQty", w.IcebergQuantity).SetOptionalParam("workingTimeInForce", w.TimeInForce)
	return nil
}

// PendingLeg contains common details of a pending OTO/OTOCO order. Binance
// requires additional limit, stop, or trailing fields depending on its type.
type PendingLeg struct {
	Type, ClientOrderID, Price, StopPrice, IcebergQuantity, TimeInForce string
	TrailingDelta                                                       int64
}

func (p PendingLeg) apply(req *binance.Request, prefix string) {
	req.SetOptionalParam(prefix+"Type", p.Type).SetOptionalParam(prefix+"ClientOrderId", p.ClientOrderID).SetOptionalParam(prefix+"Price", p.Price).SetOptionalParam(prefix+"StopPrice", p.StopPrice).SetOptionalParam(prefix+"IcebergQty", p.IcebergQuantity).SetOptionalParam(prefix+"TimeInForce", p.TimeInForce).SetOptionalParam(prefix+"TrailingDelta", p.TrailingDelta)
}

// OTOOptions contains the working order and one pending order.
type OTOOptions struct {
	OrderListOptions
	Working                      WorkingLeg
	Pending                      PendingLeg
	PendingSide, PendingQuantity string
}

// SubmitOTO places a pending order that is triggered after the working order fills.
func SubmitOTO(ctx context.Context, c *binance.Client, o OTOOptions) (*OrderList, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/order/oto"}
	if err := o.OrderListOptions.apply(req); err != nil {
		return nil, err
	}
	if err := o.Working.apply(req); err != nil {
		return nil, err
	}
	if !validOrderSide(o.PendingSide) || missing(o.Pending.Type, o.PendingQuantity) {
		return nil, fmt.Errorf("binance margin: pending order needs type, side and quantity")
	}
	req.SetParam("pendingSide", o.PendingSide).SetParam("pendingQuantity", o.PendingQuantity)
	o.Pending.apply(req, "pending")
	return query[*OrderList](ctx, c, req.SetNeedSign(true))
}

// OTOCOOptions places two mutually cancelling pending orders once the working
// leg fills. Both pending orders share the side and quantity.
type OTOCOOptions struct {
	OrderListOptions
	Working                      WorkingLeg
	Above, Below                 PendingLeg
	PendingSide, PendingQuantity string
}

// SubmitOTOCO submits a working leg with two triggered pending legs.
func SubmitOTOCO(ctx context.Context, c *binance.Client, o OTOCOOptions) (*OrderList, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/order/otoco"}
	if err := o.OrderListOptions.apply(req); err != nil {
		return nil, err
	}
	if err := o.Working.apply(req); err != nil {
		return nil, err
	}
	if !validOrderSide(o.PendingSide) || missing(o.Above.Type, o.PendingQuantity) {
		return nil, fmt.Errorf("binance margin: pending OCO needs above type, side and quantity")
	}
	req.SetParam("pendingSide", o.PendingSide).SetParam("pendingQuantity", o.PendingQuantity)
	o.Above.apply(req, "pendingAbove")
	o.Below.apply(req, "pendingBelow")
	return query[*OrderList](ctx, c, req.SetNeedSign(true))
}

// OrderListReference identifies a margin OCO by ID or original client list ID.
type OrderListReference struct {
	OrderScope
	OrderListID   int64
	ClientOrderID string
}

func (o OrderListReference) apply(req *binance.Request, clientParam string) error {
	if o.OrderListID <= 0 && strings.TrimSpace(o.ClientOrderID) == "" {
		return fmt.Errorf("binance margin: order list ID or client list ID is required")
	}
	req.SetOptionalParam("orderListId", o.OrderListID).SetOptionalParam(clientParam, o.ClientOrderID)
	return nil
}

func applyOCOReadScope(req *binance.Request, s OrderScope) error {
	if !s.Isolated && s.Symbol != "" {
		return fmt.Errorf("binance margin: symbol is not supported for cross margin OCO queries")
	}
	return s.apply(req, false)
}

// GetOCO reads a margin OCO. Include a symbol only when using isolated margin.
func GetOCO(ctx context.Context, c *binance.Client, o OrderListReference) (*OrderList, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/orderList"}
	if err := applyOCOReadScope(req, o.OrderScope); err != nil {
		return nil, err
	}
	if err := o.apply(req, "origClientOrderId"); err != nil {
		return nil, err
	}
	return query[*OrderList](ctx, c, req.SetNeedSign(true))
}

// CancelOCO cancels both legs of a linked margin OCO.
func CancelOCO(ctx context.Context, c *binance.Client, o OrderListReference, newClientOrderID string) (*OrderList, error) {
	req := &binance.Request{Method: http.MethodDelete, Path: "/sapi/v1/margin/orderList"}
	if err := o.OrderScope.apply(req, true); err != nil {
		return nil, err
	}
	if err := o.apply(req, "listClientOrderId"); err != nil {
		return nil, err
	}
	req.SetOptionalParam("newClientOrderId", newClientOrderID)
	return query[*OrderList](ctx, c, req.SetNeedSign(true))
}

// OCOHistoryFilter selects OCOs from a cursor or from a time window, not both.
// Limit defaults to 500; Binance accepts at most 1000.
type OCOHistoryFilter struct {
	OrderScope
	FromID                    *int64
	StartTime, EndTime, Limit int64
}

// GetAllOCO returns one page of OCO history.
func GetAllOCO(ctx context.Context, c *binance.Client, f OCOHistoryFilter) ([]OrderList, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/allOrderList"}
	if err := applyOCOReadScope(req, f.OrderScope); err != nil {
		return nil, err
	}
	if f.FromID != nil {
		if f.StartTime != 0 || f.EndTime != 0 {
			return nil, fmt.Errorf("binance margin: fromId cannot be combined with the time range")
		}
		req.SetParam("fromId", *f.FromID)
	}
	addTradeWindow(req, f.StartTime, f.EndTime, f.Limit)
	return query[[]OrderList](ctx, c, req.SetNeedSign(true))
}

// GetOpenOCO lists open OCOs. Include a symbol only when using isolated margin.
func GetOpenOCO(ctx context.Context, c *binance.Client, s OrderScope) ([]OrderList, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/openOrderList"}
	if err := applyOCOReadScope(req, s); err != nil {
		return nil, err
	}
	return query[[]OrderList](ctx, c, req.SetNeedSign(true))
}

// GetOpenOTOLists lists executing OTO and OTOCO orders. The optional symbol
// filter applies to cross margin.
func GetOpenOTOLists(ctx context.Context, c *binance.Client, symbol string) ([]OrderList, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/oto/openOrderList"}
	req.SetOptionalParam("symbol", symbol)
	return query[[]OrderList](ctx, c, req.SetNeedSign(true))
}
