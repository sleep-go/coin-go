package hkstocks

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// OrderHistoryParams requests one page. StartTime and EndTime are required
// Unix milliseconds and are sent even if zero. Other zero values omit the
// corresponding filter or use the exchange's default page (1) and size (20).
// The server truncates ranges longer than 180 days.
type OrderHistoryParams struct {
	StartTime     int64
	EndTime       int64
	Symbol        string
	OrderType     string
	Side          string
	OrderStatuses []string
	Current       int
	Size          int
}

// OrderDetailParams requires at least one identifier. When both are present,
// the exchange uses OrderID and verifies that ClientOrderID matches it.
type OrderDetailParams struct {
	OrderID       string
	ClientOrderID string
}

// OrderRecord contains fields shared by HK order history and detail. Amounts
// and quantities retain exchange decimal strings. TotalAmount and Fee are in
// HKD; TotalAmountQuote (wallet spend including fees) and FeeQuote are in USDC.
type OrderRecord struct {
	OrderID          string  `json:"orderId"`
	ClientOrderID    string  `json:"clientOrderId"`
	Symbol           string  `json:"symbol"`
	QuoteAsset       string  `json:"quote"`
	Side             string  `json:"side"`
	OrderType        string  `json:"orderType"`
	StopPrice        *string `json:"stopPrice"`
	Triggered        *bool   `json:"triggered"` // nil for non-stop orders.
	Qty              string  `json:"qty"`
	FilledQty        string  `json:"filledQty"`
	TotalAmount      string  `json:"totalAmount"`
	TotalAmountQuote string  `json:"totalAmountQuote"`
	Fee              string  `json:"fee"`
	FeeQuote         string  `json:"feeQuote"`
	Session          *string `json:"session"`
	Status           string  `json:"status"`
	IsOddLot         bool    `json:"isOddLot"`
	Tokenize         bool    `json:"tokenize"`
	Source           string  `json:"source"`
	Cancelable       bool    `json:"cancelable"`
	CreatedAt        int64   `json:"createdAt"`
	UpdatedAt        int64   `json:"updatedAt"`
}

// OrderHistoryRow is one history record. Its limit price uses the wire key
// "price", unlike the details endpoint.
type OrderHistoryRow struct {
	OrderRecord
	Price *string `json:"price"`
}

// OrderHistoryPage is one page of order history, not an iterator.
type OrderHistoryPage struct {
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
	Rows  []OrderHistoryRow `json:"rows"`
}

// OrderDetailResponse includes details for a single existing HK order and
// the executions returned by Binance. Nullable timestamps are Unix milliseconds.
type OrderDetailResponse struct {
	OrderRecord
	SymbolName     string           `json:"symbolName"`
	LimitPrice     *string          `json:"limitPrice"`
	FilledAvgPrice string           `json:"filledAvgPrice"`
	FilledPercent  string           `json:"filledPercent"`
	TimeInForce    string           `json:"timeInForce"`
	TradeValue     string           `json:"tradeValue"`
	Commission     string           `json:"commission"`
	PlatformFee    string           `json:"platformFee"`
	FillFXRate     string           `json:"fillFxRate"`
	FilledAt       *int64           `json:"filledAt"`
	CanceledAt     *int64           `json:"canceledAt"`
	ExpiredAt      *int64           `json:"expiredAt"`
	SettlementDate int64            `json:"settlementDate"`
	Trades         []OrderExecution `json:"trades"`
}

// OrderExecution records a single fill; its identifier is opaque and its
// amounts and exchange rate retain decimal precision.
type OrderExecution struct {
	ExecutionID string `json:"executionId"`
	ExecutionAt int64  `json:"executionAt"`
	Price       string `json:"price"`
	Qty         string `json:"qty"`
	Fee         string `json:"fee"`
	FillFXRate  string `json:"fillFxRate"`
}

// OrderHistory queries /sapi/v1/equity-hk/order/history (signed USER_DATA).
// See https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#order-history.
func OrderHistory(ctx context.Context, c *binance.Client, p OrderHistoryParams) (*OrderHistoryPage, error) {
	if p.StartTime > p.EndTime {
		return nil, errors.New("binance hkstocks: startTime must not exceed endTime")
	}
	if p.Symbol != "" && !validSymbol(p.Symbol) {
		return nil, errors.New("binance hkstocks: expected a five-digit HKEX ticker")
	}
	if p.Current < 0 || p.Size < 0 || p.Size > 100 {
		return nil, errors.New("binance hkstocks: invalid order history pagination")
	}
	switch p.OrderType {
	case "", "LIMIT", "STOP_LOSS_LIMIT", "TAKE_PROFIT_LIMIT", "MARKET":
	default:
		return nil, errors.New("binance hkstocks: invalid orderType filter")
	}
	switch p.Side {
	case "", "BUY", "SELL":
	default:
		return nil, errors.New("binance hkstocks: invalid side filter")
	}
	for _, status := range p.OrderStatuses {
		switch status {
		case "FILLED", "PARTIALLY_FILLED", "CANCELED", "EXPIRED", "REJECTED":
		default:
			return nil, errors.New("binance hkstocks: invalid orderStatus filter")
		}
	}
	req := signedOrderQuery("history").SetParam("startTime", p.StartTime).SetParam("endTime", p.EndTime).
		SetOptionalParam("symbol", p.Symbol).SetOptionalParam("orderType", p.OrderType).
		SetOptionalParam("side", p.Side).SetOptionalParam("orderStatus", strings.Join(p.OrderStatuses, ",")).
		SetOptionalParam("current", p.Current).SetOptionalParam("size", p.Size)
	return readOrderQuery[OrderHistoryPage](ctx, c, req)
}

// OrderDetail queries /sapi/v1/equity-hk/order/detail (signed USER_DATA).
// See https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#order-detail.
func OrderDetail(ctx context.Context, c *binance.Client, p OrderDetailParams) (*OrderDetailResponse, error) {
	if p.OrderID == "" && p.ClientOrderID == "" {
		return nil, errors.New("binance hkstocks: supply orderId or clientOrderId")
	}
	req := signedOrderQuery("detail").SetOptionalParam("orderId", p.OrderID).
		SetOptionalParam("clientOrderId", p.ClientOrderID)
	return readOrderQuery[OrderDetailResponse](ctx, c, req)
}

func signedOrderQuery(path string) *binance.Request {
	return (&binance.Request{Method: http.MethodGet, Path: marketPrefix + "order/" + path}).SetNeedSign(true)
}

func readOrderQuery[T any](ctx context.Context, c *binance.Client, req *binance.Request) (*T, error) {
	if c == nil || c.APIKey == "" {
		return nil, errors.New("binance hkstocks: API key is required")
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	value, err := utils.ParseHttpResponse[T](resp)
	if err != nil {
		return nil, err
	}
	return &value, nil
}
