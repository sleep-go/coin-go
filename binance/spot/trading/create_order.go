package trading

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/consts"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/pkg/utils"
)

type CreateOrder interface {
	SetSymbol(symbol string) *createOrderRequest
	SetSide(side enums.SideType) *createOrderRequest
	SetType(orderType enums.OrderType) *createOrderRequest
	SetTimeInForce(timeInForce enums.TimeInForceType) *createOrderRequest
	SetQuantity(quantity string) *createOrderRequest
	SetQuoteOrderQty(quoteOrderQty string) *createOrderRequest
	SetPrice(price string) *createOrderRequest
	SetNewClientOrderId(newClientOrderId string) *createOrderRequest
	SetStrategyId(strategyId int64) *createOrderRequest
	SetStrategyType(strategyType int64) *createOrderRequest
	SetStopPrice(stopPrice string) *createOrderRequest
	SetTrailingDelta(trailingDelta int64) *createOrderRequest
	SetIcebergQty(icebergQty string) *createOrderRequest
	SetNewOrderRespType(newOrderRespType enums.NewOrderRespType) *createOrderRequest
	SetSelfTradePreventionMode(selfTradePreventionMode enums.StpModeType) *createOrderRequest
	Call(ctx context.Context) (body *createOrderResponse, err error)
	CallTest(ctx context.Context, computeCommissionRates bool) (body *createOrderTestResponse, err error)
}

// OrderOptions adds optional price pegging and a BUY-side quote notional limit
// to Spot new-order and test-order requests.
type OrderOptions struct {
	PegPriceType  string
	PegOffsetType string
	// PegOffsetValue is nil when omitted. An explicit zero selects the best price.
	PegOffsetValue *int64
	// QuoteNotionalLimit is an exact decimal string in the quote asset.
	QuoteNotionalLimit string
}

type createOrderRequest struct {
	*binance.Client
	symbol                  string
	options                 OrderOptions
	side                    enums.SideType        //订单方向
	_type                   enums.OrderType       //订单类型
	timeInForce             enums.TimeInForceType //生效时间
	quantity                *string
	quoteOrderQty           *string
	price                   *string
	newClientOrderId        *string                //用户自定义的orderId，如空缺系统会自动赋值。
	strategyId              *int64                 //策略ID
	strategyType            *int64                 //策略类型，不能低于 1000000
	stopPrice               *string                //仅 STOP_LOSS, STOP_LOSS_LIMIT, TAKE_PROFIT, TAKE_PROFIT_LIMIT 需要此参数。
	trailingDelta           *int64                 //用于 STOP_LOSS, STOP_LOSS_LIMIT, TAKE_PROFIT, 和 TAKE_PROFIT_LIMIT 类型的订单。
	icebergQty              *string                //仅有限价单(包括条件限价单与限价做事单)可以使用该参数，含义为创建冰山订单并指定冰山订单的数量。
	newOrderRespType        enums.NewOrderRespType //指定响应类型 ACK, RESULT, or FULL; MARKET 与 LIMIT 订单默认为FULL, 其他默认为ACK。
	selfTradePreventionMode enums.StpModeType      //允许的 ENUM 取决于交易对的配置。
}
type createOrderResponse struct {
	Symbol                  string `json:"symbol"`
	OrderId                 int    `json:"orderId"`
	OrderListId             int    `json:"orderListId"`
	ClientOrderId           string `json:"clientOrderId"`
	TransactTime            int64  `json:"transactTime"`
	Price                   string `json:"price"`
	OrigQty                 string `json:"origQty"`
	ExecutedQty             string `json:"executedQty"`
	OrigQuoteOrderQty       string `json:"origQuoteOrderQty,omitempty"`
	QuoteNotionalLimit      string `json:"quoteNotionalLimit,omitempty"`
	PegPriceType            string `json:"pegPriceType,omitempty"`
	PegOffsetType           string `json:"pegOffsetType,omitempty"`
	PegOffsetValue          *int64 `json:"pegOffsetValue,omitempty"`
	PeggedPrice             string `json:"peggedPrice,omitempty"`
	ExpiryReason            string `json:"expiryReason,omitempty"`
	CummulativeQuoteQty     string `json:"cummulativeQuoteQty"`
	Status                  string `json:"status"`
	TimeInForce             string `json:"timeInForce"`
	Type                    string `json:"type"`
	Side                    string `json:"side"`
	WorkingTime             int64  `json:"workingTime"`
	SelfTradePreventionMode string `json:"selfTradePreventionMode"`
	Fills                   []struct {
		Price           string `json:"price"`
		Qty             string `json:"qty"`
		Commission      string `json:"commission"`
		CommissionAsset string `json:"commissionAsset"`
		TradeId         int    `json:"tradeId"`
	} `json:"fills"`
}

func NewOrder(client *binance.Client, symbol string) CreateOrder {
	return NewOrderWithOptions(client, symbol, OrderOptions{})
}

// NewOrderWithOptions builds a single Spot order with optional price pegging
// and a buy-side quote notional limit. Response format remains selectable via
// SetNewOrderRespType; CallTest always validates without placing the order.
func NewOrderWithOptions(client *binance.Client, symbol string, options OrderOptions) CreateOrder {
	return &createOrderRequest{Client: client, symbol: symbol, options: options}
}
func (c *createOrderRequest) SetSymbol(symbol string) *createOrderRequest {
	c.symbol = symbol
	return c
}
func (c *createOrderRequest) SetSide(side enums.SideType) *createOrderRequest {
	c.side = side
	return c
}
func (c *createOrderRequest) SetType(_type enums.OrderType) *createOrderRequest {
	c._type = _type
	return c
}
func (c *createOrderRequest) SetTimeInForce(timeInForce enums.TimeInForceType) *createOrderRequest {
	c.timeInForce = timeInForce
	return c
}
func (c *createOrderRequest) SetQuantity(quantity string) *createOrderRequest {
	c.quantity = &quantity
	return c
}
func (c *createOrderRequest) SetQuoteOrderQty(quoteOrderQty string) *createOrderRequest {
	c.quoteOrderQty = &quoteOrderQty
	return c
}
func (c *createOrderRequest) SetPrice(price string) *createOrderRequest {
	c.price = &price
	return c
}
func (c *createOrderRequest) SetNewClientOrderId(newClientOrderId string) *createOrderRequest {
	c.newClientOrderId = &newClientOrderId
	return c
}
func (c *createOrderRequest) SetStrategyId(strategyId int64) *createOrderRequest {
	c.strategyId = &strategyId
	return c
}
func (c *createOrderRequest) SetStrategyType(strategyType int64) *createOrderRequest {
	c.strategyType = &strategyType
	return c
}
func (c *createOrderRequest) SetStopPrice(stopPrice string) *createOrderRequest {
	c.stopPrice = &stopPrice
	return c
}
func (c *createOrderRequest) SetTrailingDelta(trailingDelta int64) *createOrderRequest {
	c.trailingDelta = &trailingDelta
	return c
}
func (c *createOrderRequest) SetIcebergQty(icebergQty string) *createOrderRequest {
	c.icebergQty = &icebergQty
	return c
}
func (c *createOrderRequest) SetNewOrderRespType(newOrderRespType enums.NewOrderRespType) *createOrderRequest {
	c.newOrderRespType = newOrderRespType
	return c
}
func (c *createOrderRequest) SetSelfTradePreventionMode(selfTradePreventionMode enums.StpModeType) *createOrderRequest {
	c.selfTradePreventionMode = selfTradePreventionMode
	return c
}

func (c *createOrderRequest) setOrderParams(req *binance.Request) {
	req.SetNeedSign(true)
	req.SetParam("symbol", c.symbol)
	req.SetParam("side", c.side)
	req.SetParam("type", c._type)
	req.SetOptionalParam("quantity", c.quantity)
	req.SetOptionalParam("timeInForce", c.timeInForce)
	req.SetOptionalParam("quoteOrderQty", c.quoteOrderQty)
	req.SetOptionalParam("price", c.price)
	req.SetOptionalParam("newClientOrderId", c.newClientOrderId)
	req.SetOptionalParam("strategyId", c.strategyId)
	req.SetOptionalParam("strategyType", c.strategyType)
	req.SetOptionalParam("stopPrice", c.stopPrice)
	req.SetOptionalParam("trailingDelta", c.trailingDelta)
	req.SetOptionalParam("icebergQty", c.icebergQty)
	req.SetOptionalParam("newOrderRespType", c.newOrderRespType)
	req.SetOptionalParam("selfTradePreventionMode", c.selfTradePreventionMode)
}

func (c *createOrderRequest) setSingleOrderParams(req *binance.Request) error {
	c.setOrderParams(req)
	p := c.options
	if (p.PegOffsetValue == nil) != (p.PegOffsetType == "") {
		return errors.New("binance: peg offset value and type must be sent together")
	}
	req.SetOptionalParam("pegPriceType", p.PegPriceType).
		SetOptionalParam("pegOffsetType", p.PegOffsetType).
		SetOptionalParam("quoteNotionalLimit", p.QuoteNotionalLimit)
	if p.PegOffsetValue == nil {
		return nil
	}
	if *p.PegOffsetValue < 0 || *p.PegOffsetValue > 100 {
		return errors.New("binance: peg offset value must be between 0 and 100")
	}
	return req.SetWSNumberParam("pegOffsetValue", json.Number(strconv.FormatInt(*p.PegOffsetValue, 10)))
}

func (c *createOrderRequest) Call(ctx context.Context) (body *createOrderResponse, err error) {
	req := &binance.Request{
		Method: http.MethodPost,
		Path:   consts.ApiOrder,
	}
	if err := c.setSingleOrderParams(req); err != nil {
		return nil, err
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		c.Debugf("createOrderRequest response err:%v", err)
		return nil, err
	}
	return utils.ParseHttpResponse[*createOrderResponse](resp)
}

type createOrderTestResponse struct {
	// 订单交易的标准佣金率
	StandardCommissionForOrder struct {
		Maker string `json:"maker"`
		Taker string `json:"taker"`
	} `json:"standardCommissionForOrder"`
	// SpecialCommissionForOrder contains special fees for this test order.
	SpecialCommissionForOrder struct {
		Maker string `json:"maker"`
		Taker string `json:"taker"`
	} `json:"specialCommissionForOrder"`
	// 订单交易的税率
	TaxCommissionForOrder struct {
		Maker string `json:"maker"`
		Taker string `json:"taker"`
	} `json:"taxCommissionForOrder"`
	// 以BNB支付时的标准佣金折扣。
	Discount struct {
		EnabledForAccount bool   `json:"enabledForAccount"`
		EnabledForSymbol  bool   `json:"enabledForSymbol"`
		DiscountAsset     string `json:"discountAsset"`
		Discount          string `json:"discount"` // 当用BNB支付佣金时，在标准佣金上按此比率打折
	} `json:"discount"`
}

// CallTest always submits a signed validation request to /order/test, never to
// the matching engine. Set computeCommissionRates to include fee estimates.
func (c *createOrderRequest) CallTest(ctx context.Context, computeCommissionRates bool) (body *createOrderTestResponse, err error) {
	req := &binance.Request{
		Method: http.MethodPost,
		Path:   consts.ApiTradingOrderTest,
	}
	if err := c.setSingleOrderParams(req); err != nil {
		return nil, err
	}
	if computeCommissionRates {
		req.SetParam("computeCommissionRates", true)
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		c.Debugf("createOrderRequest response err:%v", err)
		return nil, err
	}
	return utils.ParseHttpResponse[*createOrderTestResponse](resp)
}

// ****************************** Websocket Api *******************************

type WsApiCreateOrder interface {
	binance.WsApi[*WsApiCreateOrderResponse]
	CreateOrder
	SendTest(ctx context.Context, computeCommissionRates bool) (*WsApiCreateOrderTestResponse, error)
}
type WsApiCreateOrderResponse struct {
	binance.WsApiResponse
	Result *createOrderResponse `json:"result"`
}
type WsApiCreateOrderTestResponse struct {
	binance.WsApiResponse
	Result *createOrderTestResponse `json:"result"`
}

func NewWsApiCreateOrder(c *binance.Client) WsApiCreateOrder {
	return NewWsApiCreateOrderWithOptions(c, OrderOptions{})
}

// NewWsApiCreateOrderWithOptions builds a single Spot JSON WebSocket order
// with optional price pegging and a buy-side quote notional limit.
func NewWsApiCreateOrderWithOptions(c *binance.Client, options OrderOptions) WsApiCreateOrder {
	return &createOrderRequest{Client: c, options: options}
}

// Send 下新的订单 (TRADE)
func (c *createOrderRequest) Send(ctx context.Context) (*WsApiCreateOrderResponse, error) {
	req := &binance.Request{Path: "order.place"}
	if err := c.setSingleOrderParams(req); err != nil {
		return nil, err
	}
	return binance.WsApiHandler[*WsApiCreateOrderResponse](ctx, c.Client, req)
}

// SendTest 测试下单 (TRADE)
func (c *createOrderRequest) SendTest(ctx context.Context, computeCommissionRates bool) (*WsApiCreateOrderTestResponse, error) {
	req := &binance.Request{Path: "order.test"}
	if err := c.setSingleOrderParams(req); err != nil {
		return nil, err
	}
	if computeCommissionRates {
		req.SetParam("computeCommissionRates", true)
	}
	return binance.WsApiHandler[*WsApiCreateOrderTestResponse](ctx, c.Client, req)
}
