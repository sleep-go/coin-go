package account

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// DownloadJob contains the USDⓈ-M download job result.
type DownloadJob struct {
	AvgCostTimestampOfLast30d int64  `json:"avgCostTimestampOfLast30d"`
	DownloadID                string `json:"downloadId"`
}

// DownloadLink contains the USDⓈ-M download link result.
type DownloadLink struct {
	DownloadID          string `json:"downloadId"`
	Status              string `json:"status"`
	URL                 string `json:"url"`
	Notified            bool   `json:"notified"`
	ExpirationTimestamp int64  `json:"expirationTimestamp"`
	IsExpired           string `json:"isExpired"`
}

// Income contains the USDⓈ-M income result.
type Income struct {
	Symbol     string `json:"symbol"`
	IncomeType string `json:"incomeType"`
	Income     string `json:"income"`
	Asset      string `json:"asset"`
	Info       string `json:"info"`
	Time       int64  `json:"time"`
	TranID     int64  `json:"tranId"`
	TradeID    string `json:"tradeId"`
}

// Trade contains the USDⓈ-M trade result.
type Trade struct {
	Buyer           bool   `json:"buyer"`
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	ID              int64  `json:"id"`
	Maker           bool   `json:"maker"`
	OrderID         int64  `json:"orderId"`
	Price           string `json:"price"`
	Qty             string `json:"qty"`
	QuoteQty        string `json:"quoteQty"`
	BaseQty         string `json:"baseQty"`
	MarginAsset     string `json:"marginAsset"`
	RealizedPnL     string `json:"realizedPnl"`
	Side            string `json:"side"`
	PositionSide    string `json:"positionSide"`
	Symbol          string `json:"symbol"`
	Pair            string `json:"pair"`
	Time            int64  `json:"time"`
}

// RequestOrderHistoryExport calls GET /fapi/v1/order/asyn.
func RequestOrderHistoryExport(ctx context.Context, c *binance.Client, startTime int64, endTime int64) (*DownloadJob, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/order/asyn"}
	req.SetNeedSign(true)
	req.SetParam("startTime", startTime)
	req.SetParam("endTime", endTime)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadJob](resp)
}

// GetOrderHistoryLink calls GET /fapi/v1/order/asyn/id.
func GetOrderHistoryLink(ctx context.Context, c *binance.Client, downloadId string) (*DownloadLink, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/order/asyn/id"}
	req.SetNeedSign(true)
	req.SetParam("downloadId", downloadId)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadLink](resp)
}

// RequestTradeHistoryExport calls GET /fapi/v1/trade/asyn.
func RequestTradeHistoryExport(ctx context.Context, c *binance.Client, startTime int64, endTime int64) (*DownloadJob, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/trade/asyn"}
	req.SetNeedSign(true)
	req.SetParam("startTime", startTime)
	req.SetParam("endTime", endTime)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadJob](resp)
}

// GetTradeHistoryLink calls GET /fapi/v1/trade/asyn/id.
func GetTradeHistoryLink(ctx context.Context, c *binance.Client, downloadId string) (*DownloadLink, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/trade/asyn/id"}
	req.SetNeedSign(true)
	req.SetParam("downloadId", downloadId)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadLink](resp)
}

// RequestIncomeHistoryExport calls GET /fapi/v1/income/asyn.
func RequestIncomeHistoryExport(ctx context.Context, c *binance.Client, startTime int64, endTime int64) (*DownloadJob, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/income/asyn"}
	req.SetNeedSign(true)
	req.SetParam("startTime", startTime)
	req.SetParam("endTime", endTime)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadJob](resp)
}

// GetIncomeHistoryLink calls GET /fapi/v1/income/asyn/id.
func GetIncomeHistoryLink(ctx context.Context, c *binance.Client, downloadId string) (*DownloadLink, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/income/asyn/id"}
	req.SetNeedSign(true)
	req.SetParam("downloadId", downloadId)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*DownloadLink](resp)
}

// GetIncomeHistory calls GET /fapi/v1/income.
func GetIncomeHistory(ctx context.Context, c *binance.Client, symbol string, incomeType string, startTime int64, endTime int64, limit int64) ([]Income, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/income"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	req.SetOptionalParam("incomeType", incomeType)
	req.SetOptionalParam("startTime", startTime)
	req.SetOptionalParam("endTime", endTime)
	req.SetOptionalParam("limit", limit)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]Income](resp)
}
