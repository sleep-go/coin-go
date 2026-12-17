package margin

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"net/http"
	"strings"
)

// OrderScope selects the margin pair and account. Isolated margin requires
// the symbol even when cross margin allows a query of all symbols.
type OrderScope struct {
	Symbol   string
	Isolated bool
}

func (s OrderScope) apply(req *binance.Request, required bool) error {
	if (required || s.Isolated) && strings.TrimSpace(s.Symbol) == "" {
		return fmt.Errorf("binance margin: symbol is required")
	}
	req.SetOptionalParam("symbol", s.Symbol)
	if s.Isolated {
		req.SetParam("isIsolated", "TRUE")
	}
	return nil
}

// OrderReference identifies exactly one order in a given margin account.
// Binance requires at least a numeric order ID or original client order ID.
type OrderReference struct {
	OrderScope
	OrderID           int64
	OrigClientOrderID string
}

func (o OrderReference) apply(req *binance.Request) error {
	if err := o.OrderScope.apply(req, true); err != nil {
		return err
	}
	if o.OrderID <= 0 && strings.TrimSpace(o.OrigClientOrderID) == "" {
		return fmt.Errorf("binance margin: order ID or original client order ID is required")
	}
	req.SetOptionalParam("orderId", o.OrderID).SetOptionalParam("origClientOrderId", o.OrigClientOrderID)
	return nil
}

// NewOrderOptions carries Binance's new order fields. Decimal values are
// transmitted as strings. Required prices and quantities depend on order type.
type NewOrderOptions struct {
	OrderScope
	Side, Type, TimeInForce                                              string
	Quantity, QuoteOrderQuantity, Price, StopPrice, IcebergQuantity      string
	ClientOrderID, ResponseType, SideEffectType, SelfTradePreventionMode string
	TrailingDelta                                                        int64
	AutoRepayAtCancel                                                    *bool
}

// SubmitOrder sends one signed margin order. The SDK does not retry ambiguous
// submissions; reconcile by client order ID before submitting another order.
func SubmitOrder(ctx context.Context, c *binance.Client, o NewOrderOptions) (*Order, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/order"}
	if err := o.OrderScope.apply(req, true); err != nil {
		return nil, err
	}
	if (o.Side != "BUY" && o.Side != "SELL") || strings.TrimSpace(o.Type) == "" {
		return nil, fmt.Errorf("binance margin: side must be BUY or SELL and order type is required")
	}
	req.SetParam("side", o.Side).SetParam("type", o.Type).SetOptionalParam("timeInForce", o.TimeInForce)
	req.SetOptionalParam("quantity", o.Quantity).SetOptionalParam("quoteOrderQty", o.QuoteOrderQuantity).SetOptionalParam("price", o.Price).SetOptionalParam("stopPrice", o.StopPrice).SetOptionalParam("icebergQty", o.IcebergQuantity)
	req.SetOptionalParam("newClientOrderId", o.ClientOrderID).SetOptionalParam("newOrderRespType", o.ResponseType).SetOptionalParam("sideEffectType", o.SideEffectType).SetOptionalParam("selfTradePreventionMode", o.SelfTradePreventionMode).SetOptionalParam("trailingDelta", o.TrailingDelta)
	if o.AutoRepayAtCancel != nil {
		req.SetParam("autoRepayAtCancel", *o.AutoRepayAtCancel)
	}
	return query[*Order](ctx, c, req.SetNeedSign(true))
}

// GetOrder returns one margin order. A negative cumulative quote quantity
// means Binance no longer has that data for the historical order.
func GetOrder(ctx context.Context, c *binance.Client, o OrderReference) (*Order, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/order"}
	if err := o.apply(req); err != nil {
		return nil, err
	}
	return query[*Order](ctx, c, req.SetNeedSign(true))
}

// CancelOrder requests cancellation of a specific margin order. The new
// client order ID is optional and identifies the cancellation request.
func CancelOrder(ctx context.Context, c *binance.Client, o OrderReference, newClientOrderID string) (*Order, error) {
	req := &binance.Request{Method: http.MethodDelete, Path: "/sapi/v1/margin/order"}
	if err := o.apply(req); err != nil {
		return nil, err
	}
	req.SetOptionalParam("newClientOrderId", newClientOrderID)
	return query[*Order](ctx, c, req.SetNeedSign(true))
}

// GetOpenOrders returns open margin orders. Omitting a cross margin symbol
// incurs request weight for every currently trading symbol.
func GetOpenOrders(ctx context.Context, c *binance.Client, s OrderScope) ([]Order, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/openOrders"}
	if err := s.apply(req, false); err != nil {
		return nil, err
	}
	return query[[]Order](ctx, c, req.SetNeedSign(true))
}

// CancelOpenOrders requests cancellation of all open orders on one symbol.
// A response entry can represent either a single order or a linked order list.
func CancelOpenOrders(ctx context.Context, c *binance.Client, s OrderScope) ([]CancelOpenOrdersEntry, error) {
	req := &binance.Request{Method: http.MethodDelete, Path: "/sapi/v1/margin/openOrders"}
	if err := s.apply(req, true); err != nil {
		return nil, err
	}
	return query[[]CancelOpenOrdersEntry](ctx, c, req.SetNeedSign(true))
}

// OrdersFilter selects one historical orders page. If OrderID is supplied,
// Binance returns orders at or above it. The time interval must be under 24h.
type OrdersFilter struct {
	OrderScope
	OrderID, StartTime, EndTime, Limit int64
}

// GetAllOrders returns historical margin orders for one symbol.
func GetAllOrders(ctx context.Context, c *binance.Client, f OrdersFilter) ([]Order, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/allOrders"}
	if err := f.OrderScope.apply(req, true); err != nil {
		return nil, err
	}
	req.SetOptionalParam("orderId", f.OrderID)
	addTradeWindow(req, f.StartTime, f.EndTime, f.Limit)
	return query[[]Order](ctx, c, req.SetNeedSign(true))
}

func addTradeWindow(req *binance.Request, start, end, limit int64) {
	req.SetOptionalParam("startTime", start).SetOptionalParam("endTime", end).SetOptionalParam("limit", limit)
}

// TradesFilter selects one trade page. Binance requires intervals under 24h.
type TradesFilter struct {
	OrderScope
	OrderID, FromID, StartTime, EndTime, Limit int64
}

// GetTrades returns recorded margin fills for one symbol.
func GetTrades(ctx context.Context, c *binance.Client, f TradesFilter) ([]Trade, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/myTrades"}
	if err := f.OrderScope.apply(req, true); err != nil {
		return nil, err
	}
	req.SetOptionalParam("orderId", f.OrderID).SetOptionalParam("fromId", f.FromID)
	addTradeWindow(req, f.StartTime, f.EndTime, f.Limit)
	return query[[]Trade](ctx, c, req.SetNeedSign(true))
}

// GetOrderRateLimits returns the account's margin order counts and limits.
func GetOrderRateLimits(ctx context.Context, c *binance.Client, s OrderScope) ([]OrderRateLimit, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/rateLimit/order"}
	if err := s.apply(req, false); err != nil {
		return nil, err
	}
	return query[[]OrderRateLimit](ctx, c, req.SetNeedSign(true))
}

// PreventedMatchesFilter requires either PreventedMatchID or OrderID. Only an
// OrderID query can paginate using FromPreventedMatchID (500 records per call).
// Pointers preserve valid zero match IDs.
type PreventedMatchesFilter struct {
	OrderScope
	PreventedMatchID, FromPreventedMatchID *int64
	OrderID                                int64
}

// GetPreventedMatches returns margin self-trade-prevention events for a symbol.
func GetPreventedMatches(ctx context.Context, c *binance.Client, f PreventedMatchesFilter) ([]PreventedMatch, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/myPreventedMatches"}
	if err := f.OrderScope.apply(req, true); err != nil {
		return nil, err
	}
	if f.PreventedMatchID != nil {
		if *f.PreventedMatchID < 0 || f.OrderID != 0 || f.FromPreventedMatchID != nil {
			return nil, fmt.Errorf("binance margin: prevented match ID cannot be combined with order ID or pagination")
		}
		req.SetParam("preventedMatchId", *f.PreventedMatchID)
	} else {
		if f.OrderID <= 0 {
			return nil, fmt.Errorf("binance margin: order ID or prevented match ID is required")
		}
		req.SetParam("orderId", f.OrderID)
		if f.FromPreventedMatchID != nil {
			req.SetParam("fromPreventedMatchId", *f.FromPreventedMatchID)
		}
	}
	return query[[]PreventedMatch](ctx, c, req.SetNeedSign(true))
}

// Order describes a Binance order.
type Order struct {
	Symbol                  string      `json:"symbol"`
	OrderID                 int64       `json:"orderId"`
	OrderListID             int64       `json:"orderListId"`
	ClientOrderID           string      `json:"clientOrderId"`
	OrigClientOrderID       string      `json:"origClientOrderId"`
	IsIsolated              bool        `json:"isIsolated"`
	TransactTime            int64       `json:"transactTime"`
	Time                    int64       `json:"time"`
	UpdateTime              int64       `json:"updateTime"`
	Price                   string      `json:"price"`
	OrigQty                 string      `json:"origQty"`
	ExecutedQty             string      `json:"executedQty"`
	CumulativeQuoteQty      string      `json:"cummulativeQuoteQty"`
	OrigQuoteOrderQty       string      `json:"origQuoteOrderQty"`
	StopPrice               string      `json:"stopPrice"`
	IcebergQty              string      `json:"icebergQty"`
	IsWorking               bool        `json:"isWorking"`
	Status                  string      `json:"status"`
	TimeInForce             string      `json:"timeInForce"`
	Type                    string      `json:"type"`
	Side                    string      `json:"side"`
	SelfTradePreventionMode string      `json:"selfTradePreventionMode"`
	MarginBuyBorrowAmount   string      `json:"marginBuyBorrowAmount"`
	MarginBuyBorrowAsset    string      `json:"marginBuyBorrowAsset"`
	Fills                   []OrderFill `json:"fills"`
}

// OrderFill describes a Binance order fill.
type OrderFill struct {
	Price           string `json:"price"`
	Qty             string `json:"qty"`
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	TradeID         int64  `json:"tradeId"`
}

// Trade describes a Binance trade.
type Trade struct {
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	ID              int64  `json:"id"`
	IsBestMatch     bool   `json:"isBestMatch"`
	IsBuyer         bool   `json:"isBuyer"`
	IsMaker         bool   `json:"isMaker"`
	OrderID         int64  `json:"orderId"`
	Price           string `json:"price"`
	Qty             string `json:"qty"`
	Symbol          string `json:"symbol"`
	IsIsolated      bool   `json:"isIsolated"`
	Time            int64  `json:"time"`
}

// OrderRateLimit describes a Binance order rate limit.
type OrderRateLimit struct {
	RateLimitType string `json:"rateLimitType"`
	Interval      string `json:"interval"`
	IntervalNum   int64  `json:"intervalNum"`
	Limit         int64  `json:"limit"`
	Count         int64  `json:"count"`
}

// PreventedMatch describes a Binance prevented match.
type PreventedMatch struct {
	Symbol                  string `json:"symbol"`
	PreventedMatchID        int64  `json:"preventedMatchId"`
	TakerOrderID            int64  `json:"takerOrderId"`
	MakerSymbol             string `json:"makerSymbol"`
	MakerOrderID            int64  `json:"makerOrderId"`
	TradeGroupID            int64  `json:"tradeGroupId"`
	SelfTradePreventionMode string `json:"selfTradePreventionMode"`
	Price                   string `json:"price"`
	MakerPreventedQuantity  string `json:"makerPreventedQuantity"`
	TransactTime            int64  `json:"transactTime"`
}

// OrderListMember describes a Binance order list member.
type OrderListMember struct {
	Status        string `json:"status"`
	Symbol        string `json:"symbol"`
	OrderID       int64  `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
}

// CancelOpenOrdersEntry is a union of single-order and linked-list fields.
// ContingencyType is nonempty when the entry represents a list.
type CancelOpenOrdersEntry struct {
	Order
	ContingencyType   string            `json:"contingencyType"`
	ListStatusType    string            `json:"listStatusType"`
	ListOrderStatus   string            `json:"listOrderStatus"`
	ListClientOrderID string            `json:"listClientOrderId"`
	TransactionTime   int64             `json:"transactionTime"`
	Orders            []OrderListMember `json:"orders"`
	OrderReports      []Order           `json:"orderReports"`
}
