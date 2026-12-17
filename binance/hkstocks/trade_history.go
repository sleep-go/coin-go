package hkstocks

import (
	"context"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// TradeHistoryParams requests one page of executions. StartTime and EndTime
// are Unix milliseconds and are always sent. Other zero values omit filters
// or leave the corresponding page (1) and page size (20) to Binance.
type TradeHistoryParams struct {
	StartTime int64
	EndTime   int64
	Symbol    string
	Side      string
	OrderID   string
	Current   int
	Size      int
}

// TradeHistoryRow is an execution, not an order summary. IDs are opaque.
// Price, fee and total are in HKD, and all decimals keep their wire text.
type TradeHistoryRow struct {
	ExecutionID    string `json:"executionId"`
	OrderID        string `json:"orderId"`
	ClientOrderID  string `json:"clientOrderId"`
	Symbol         string `json:"symbol"`
	QuoteAsset     string `json:"quote"`
	Side           string `json:"side"`
	OrderType      string `json:"orderType"`
	Price          string `json:"price"`
	Qty            string `json:"qty"`
	Fee            string `json:"fee"`
	Total          string `json:"total"`
	FillFXRate     string `json:"fillFxRate"`
	ExecutionAt    int64  `json:"executionAt"`
	UpdatedAt      int64  `json:"updatedAt"`
	SettlementDate int64  `json:"settlementDate"`
}

// TradeHistoryPage is the top-level pagination envelope returned by Binance.
type TradeHistoryPage struct {
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
	Rows  []TradeHistoryRow `json:"rows"`
}

// TradeHistory queries a page of HK executions via the signed USER_DATA
// endpoint /sapi/v1/equity-hk/trade/history. It does not place or change orders,
// filter by order status, or fetch additional pages.
// See https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#trade-history.
func TradeHistory(ctx context.Context, c *binance.Client, p TradeHistoryParams) (*TradeHistoryPage, error) {
	if c == nil || c.APIKey == "" {
		return nil, errors.New("binance hkstocks: API key is required")
	}
	if p.StartTime > p.EndTime {
		return nil, errors.New("binance hkstocks: startTime must not exceed endTime")
	}
	if p.Symbol != "" && !validSymbol(p.Symbol) {
		return nil, errors.New("binance hkstocks: expected a five-digit HKEX ticker")
	}
	if p.Side != "" && p.Side != "BUY" && p.Side != "SELL" {
		return nil, errors.New("binance hkstocks: invalid side filter")
	}
	if p.Current < 0 || p.Size < 0 || p.Size > 100 {
		return nil, errors.New("binance hkstocks: invalid trade history pagination")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: marketPrefix + "trade/history"}).SetNeedSign(true).
		SetParam("startTime", p.StartTime).SetParam("endTime", p.EndTime).
		SetOptionalParam("symbol", p.Symbol).SetOptionalParam("side", p.Side).SetOptionalParam("orderId", p.OrderID).
		SetOptionalParam("current", p.Current).SetOptionalParam("size", p.Size)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	got, err := utils.ParseHttpResponse[TradeHistoryPage](resp)
	if err != nil {
		return nil, err
	}
	return &got, nil
}
