package trading

import (
	"context"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// WorkingOrder contains the shared working-leg price and execution options.
type WorkingOrder struct {
	Type           enums.OrderType
	ClientOrderID  string
	Price          string
	IcebergQty     string
	TimeInForce    enums.TimeInForceType
	StrategyID     *int64
	StrategyType   *int64
	PegPriceType   string
	PegOffsetType  string
	PegOffsetValue *int64
}

// PendingOrder represents a pending leg. Its quantity is determined by the
// execution of the working order, not supplied separately by the caller.
type PendingOrder struct {
	Type           enums.OrderType
	ClientOrderID  string
	Price          string
	StopPrice      string
	TrailingDelta  string
	IcebergQty     string
	TimeInForce    enums.TimeInForceType
	StrategyID     *int64
	StrategyType   *int64
	PegPriceType   string
	PegOffsetType  string
	PegOffsetValue *int64
}

// OPOBase holds fields shared by OPO and OPOCO order lists.
type OPOBase struct {
	Symbol                    string
	ListClientOrderID         string
	NewOrderRespType          enums.NewOrderRespType
	SelfTradePreventionMode   enums.StpModeType
	WorkingSide               enums.SideType
	Working                   WorkingOrder
	WorkingQuantity           string
	WorkingQuoteNotionalLimit string
	PendingSide               enums.SideType
}

// OPOParams defines a working order and one pending order.
type OPOParams struct {
	OPOBase
	Pending PendingOrder
}

// OPOCOParams defines a working order and the two pending OCO legs.
type OPOCOParams struct {
	OPOBase
	PendingAbove PendingOrder
	PendingBelow PendingOrder
}

// OPOResponse is the result of placing an OPO or OPOCO list.
type OPOResponse struct {
	OrderListID       int64            `json:"orderListId"`
	ContingencyType   string           `json:"contingencyType"`
	ListStatusType    string           `json:"listStatusType"`
	ListOrderStatus   string           `json:"listOrderStatus"`
	ListClientOrderID string           `json:"listClientOrderId"`
	TransactionTime   int64            `json:"transactionTime"`
	Symbol            string           `json:"symbol"`
	Orders            []OrderReference `json:"orders"`
	OrderReports      []OPOOrderReport `json:"orderReports"`
}

// OPOOrderReport describes a leg at order placement.
type OPOOrderReport struct {
	Symbol                  string                `json:"symbol"`
	OrderID                 int64                 `json:"orderId"`
	OrderListID             int64                 `json:"orderListId"`
	ClientOrderID           string                `json:"clientOrderId"`
	TransactTime            int64                 `json:"transactTime"`
	Price                   string                `json:"price"`
	OrigQty                 string                `json:"origQty"`
	ExecutedQty             string                `json:"executedQty"`
	OrigQuoteOrderQty       string                `json:"origQuoteOrderQty"`
	CumulativeQuoteQty      string                `json:"cummulativeQuoteQty"`
	Status                  enums.OrderStatusType `json:"status"`
	TimeInForce             enums.TimeInForceType `json:"timeInForce"`
	Type                    enums.OrderType       `json:"type"`
	Side                    enums.SideType        `json:"side"`
	WorkingTime             int64                 `json:"workingTime"`
	SelfTradePreventionMode enums.StpModeType     `json:"selfTradePreventionMode"`
	Fills                   []OPOFill             `json:"fills,omitempty"`
	OrderDetails
}

// OPOFill describes a fill in a FULL order response.
type OPOFill struct {
	Price           string `json:"price"`
	Qty             string `json:"qty"`
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	TradeID         int64  `json:"tradeId"`
}

func (p OPOBase) request(path string) (*binance.Request, error) {
	if p.Symbol == "" || p.WorkingSide == "" || p.Working.Price == "" || p.WorkingQuantity == "" || p.PendingSide == "" {
		return nil, errors.New("binance: missing OPO working order, symbol, or side")
	}
	if p.Working.Type != enums.OrderTypeLimit && p.Working.Type != enums.OrderTypeLimitMaker {
		return nil, errors.New("binance: OPO working type must be LIMIT or LIMIT_MAKER")
	}
	req := &binance.Request{Method: http.MethodPost, Path: path}
	req.SetNeedSign(true).SetParam("symbol", p.Symbol)
	req.SetOptionalParam("listClientOrderId", p.ListClientOrderID)
	req.SetOptionalParam("newOrderRespType", p.NewOrderRespType)
	req.SetOptionalParam("selfTradePreventionMode", p.SelfTradePreventionMode)
	req.SetParam("workingSide", p.WorkingSide)
	req.SetParam("workingQuantity", p.WorkingQuantity)
	req.SetOptionalParam("workingQuoteNotionalLimit", p.WorkingQuoteNotionalLimit)
	req.SetParam("pendingSide", p.PendingSide)
	p.Working.write(req, "working")
	return req, nil
}

func (w WorkingOrder) write(req *binance.Request, prefix string) {
	req.SetOptionalParam(prefix+"Type", w.Type)
	req.SetOptionalParam(prefix+"ClientOrderId", w.ClientOrderID)
	req.SetOptionalParam(prefix+"Price", w.Price)
	req.SetOptionalParam(prefix+"IcebergQty", w.IcebergQty)
	req.SetOptionalParam(prefix+"TimeInForce", w.TimeInForce)
	req.SetOptionalParam(prefix+"StrategyId", w.StrategyID)
	req.SetOptionalParam(prefix+"StrategyType", w.StrategyType)
	req.SetOptionalParam(prefix+"PegPriceType", w.PegPriceType)
	req.SetOptionalParam(prefix+"PegOffsetType", w.PegOffsetType)
	req.SetOptionalParam(prefix+"PegOffsetValue", w.PegOffsetValue)
}

func (p PendingOrder) write(req *binance.Request, prefix string) {
	w := WorkingOrder{Type: p.Type, ClientOrderID: p.ClientOrderID, Price: p.Price, IcebergQty: p.IcebergQty, TimeInForce: p.TimeInForce, StrategyID: p.StrategyID, StrategyType: p.StrategyType, PegPriceType: p.PegPriceType, PegOffsetType: p.PegOffsetType, PegOffsetValue: p.PegOffsetValue}
	w.write(req, prefix)
	req.SetOptionalParam(prefix+"StopPrice", p.StopPrice)
	req.SetOptionalParam(prefix+"TrailingDelta", p.TrailingDelta)
}

func submitOPO(ctx context.Context, c *binance.Client, req *binance.Request) (*OPOResponse, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*OPOResponse](resp)
}

// PlaceOPO submits a signed Spot OPO order list. A production client places real orders.
func PlaceOPO(ctx context.Context, c *binance.Client, p OPOParams) (*OPOResponse, error) {
	req, err := p.OPOBase.request("/api/v3/orderList/opo")
	if err != nil {
		return nil, err
	}
	if p.Pending.Type == "" {
		return nil, errors.New("binance: OPO requires pending type")
	}
	p.Pending.write(req, "pending")
	return submitOPO(ctx, c, req)
}

// PlaceOPOCO submits a signed Spot OPOCO order list. A production client places real orders.
func PlaceOPOCO(ctx context.Context, c *binance.Client, p OPOCOParams) (*OPOResponse, error) {
	req, err := p.OPOBase.request("/api/v3/orderList/opoco")
	if err != nil {
		return nil, err
	}
	if p.PendingAbove.Type == "" {
		return nil, errors.New("binance: OPOCO requires pending above type")
	}
	p.PendingAbove.write(req, "pendingAbove")
	p.PendingBelow.write(req, "pendingBelow")
	return submitOPO(ctx, c, req)
}
