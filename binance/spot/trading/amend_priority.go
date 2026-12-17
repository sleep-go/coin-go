package trading

import (
	"context"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/wsjson"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// AmendKeepPriorityParams selects an order by OrderID or OrigClientOrderID.
// NewQty must be positive and smaller than the current quantity.
type AmendKeepPriorityParams struct {
	Symbol            string
	OrderID           *int64
	OrigClientOrderID string
	NewClientOrderID  string
	NewQty            string
}

// OrderReference identifies one order within a Spot order list.
type OrderReference struct {
	Symbol        string `json:"symbol"`
	OrderID       int64  `json:"orderId"`
	ClientOrderID string `json:"clientOrderId"`
}

// ListStatus describes the order list accompanying an amendment.
type ListStatus struct {
	OrderListID       int64            `json:"orderListId"`
	ContingencyType   string           `json:"contingencyType"`
	ListOrderStatus   string           `json:"listOrderStatus"`
	ListClientOrderID string           `json:"listClientOrderId"`
	Symbol            string           `json:"symbol"`
	Orders            []OrderReference `json:"orders"`
}

// AmendedOrder reports the current state of the reduced order.
type AmendedOrder struct {
	Symbol                  string                `json:"symbol"`
	OrderID                 int64                 `json:"orderId"`
	OrderListID             int64                 `json:"orderListId"`
	OrigClientOrderID       string                `json:"origClientOrderId"`
	ClientOrderID           string                `json:"clientOrderId"`
	Price                   string                `json:"price"`
	Qty                     string                `json:"qty"`
	ExecutedQty             string                `json:"executedQty"`
	PreventedQty            string                `json:"preventedQty"`
	QuoteOrderQty           string                `json:"quoteOrderQty"`
	CumulativeQuoteQty      string                `json:"cumulativeQuoteQty"`
	Status                  enums.OrderStatusType `json:"status"`
	TimeInForce             enums.TimeInForceType `json:"timeInForce"`
	Type                    enums.OrderType       `json:"type"`
	Side                    enums.SideType        `json:"side"`
	WorkingTime             int64                 `json:"workingTime"`
	SelfTradePreventionMode enums.StpModeType     `json:"selfTradePreventionMode"`
	OrderDetails
}

// OrderDetails holds conditional fields shared by Spot order responses.
type OrderDetails struct {
	IcebergQty        string `json:"icebergQty,omitempty"`
	PreventedMatchID  *int64 `json:"preventedMatchId,omitempty"`
	PreventedQuantity string `json:"preventedQuantity,omitempty"`
	StopPrice         string `json:"stopPrice,omitempty"`
	StrategyID        *int64 `json:"strategyId,omitempty"`
	StrategyType      *int64 `json:"strategyType,omitempty"`
	TrailingDelta     *int64 `json:"trailingDelta,omitempty"`
	TrailingTime      *int64 `json:"trailingTime,omitempty"`
	UsedSOR           *bool  `json:"usedSor,omitempty"`
	WorkingFloor      string `json:"workingFloor,omitempty"`
	PegPriceType      string `json:"pegPriceType,omitempty"`
	PegOffsetType     string `json:"pegOffsetType,omitempty"`
	PegOffsetValue    *int64 `json:"pegOffsetValue,omitempty"`
	PeggedPrice       string `json:"peggedPrice,omitempty"`
	ExpiryReason      string `json:"expiryReason,omitempty"`
}

// AmendKeepPriorityResponse contains the amendment and, for list orders, list status.
type AmendKeepPriorityResponse struct {
	TransactTime int64        `json:"transactTime"`
	ExecutionID  int64        `json:"executionId"`
	AmendedOrder AmendedOrder `json:"amendedOrder"`
	ListStatus   *ListStatus  `json:"listStatus,omitempty"`
}

// AmendKeepPriority reduces an open Spot order without losing queue priority.
// This submits a live amendment when used with a production client.
func AmendKeepPriority(ctx context.Context, client *binance.Client, p AmendKeepPriorityParams) (*AmendKeepPriorityResponse, error) {
	req, err := p.request(&binance.Request{Method: http.MethodPut, Path: "/api/v3/order/amend/keepPriority"})
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*AmendKeepPriorityResponse](resp)
}

// WSAmendKeepPriority reduces an open Spot order via the JSON WebSocket API.
// On production clients it submits a live amendment; an interrupted request
// is not retried because the outcome may be unknown.
func WSAmendKeepPriority(ctx context.Context, client *binance.Client, p AmendKeepPriorityParams) (*AmendKeepPriorityResponse, error) {
	req, err := p.request(&binance.Request{Path: "order.amend.keepPriority"})
	if err != nil {
		return nil, err
	}
	return wsjson.Result[*AmendKeepPriorityResponse](ctx, client, req)
}

func (p AmendKeepPriorityParams) request(req *binance.Request) (*binance.Request, error) {
	if p.Symbol == "" || p.NewQty == "" || (p.OrderID == nil && p.OrigClientOrderID == "") {
		return nil, errors.New("binance: amendment requires symbol, order identifier, and new quantity")
	}
	req.SetNeedSign(true).SetParam("symbol", p.Symbol).SetParam("newQty", p.NewQty)
	req.SetOptionalParam("orderId", p.OrderID).SetOptionalParam("origClientOrderId", p.OrigClientOrderID).SetOptionalParam("newClientOrderId", p.NewClientOrderID)
	return req, nil
}
