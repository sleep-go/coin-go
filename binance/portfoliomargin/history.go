// Package portfoliomargin exposes selected Binance Portfolio Margin REST APIs.
package portfoliomargin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const cmHistoryBase = "/papi/v1/cm/"

// HistoryExportJob is the export request result. DownloadID is an opaque string.
type HistoryExportJob struct {
	AvgCostTimestampOfLast30d int64  `json:"avgCostTimestampOfLast30d"`
	DownloadID                string `json:"downloadId"`
}

// HistoryExportLink is the status of a requested export. Binance can return
// an empty URL while processing. The SDK does not follow or download any link.
type HistoryExportLink struct {
	DownloadID          string `json:"downloadId"`
	Status              string `json:"status"`
	URL                 string `json:"url"`
	S3Link              string `json:"s3Link"`
	Notified            bool   `json:"notified"`
	ExpirationTimestamp int64  `json:"expirationTimestamp"`
	IsExpired           string `json:"isExpired"`
}

// RequestCMOrderHistoryExport requests a COIN-M order-history export. Configure
// c for https://papi.binance.com and provide positive Unix millisecond bounds.
// Binance allows at most one year per request, with an IP weight of 1500 and
// a quota shared with its web UI. The client's TimeOffset sets recvWindow.
func RequestCMOrderHistoryExport(ctx context.Context, c *binance.Client, startTime, endTime int64) (*HistoryExportJob, error) {
	return requestCMHistoryExport(ctx, c, "order", startTime, endTime)
}

// RequestCMTradeHistoryExport is the trade-history counterpart of RequestCMOrderHistoryExport.
func RequestCMTradeHistoryExport(ctx context.Context, c *binance.Client, startTime, endTime int64) (*HistoryExportJob, error) {
	return requestCMHistoryExport(ctx, c, "trade", startTime, endTime)
}

// RequestCMIncomeHistoryExport is the transaction-history counterpart of RequestCMOrderHistoryExport.
func RequestCMIncomeHistoryExport(ctx context.Context, c *binance.Client, startTime, endTime int64) (*HistoryExportJob, error) {
	return requestCMHistoryExport(ctx, c, "income", startTime, endTime)
}

// GetCMOrderHistoryLink looks up an order export using its original download
// ID. The IP weight is 10, and Binance's link expires after seven days.
// Use the same Portfolio Margin client as for the export request.
func GetCMOrderHistoryLink(ctx context.Context, c *binance.Client, downloadID string) (*HistoryExportLink, error) {
	return getCMHistoryLink(ctx, c, "order", downloadID)
}

// GetCMTradeHistoryLink is the trade-history counterpart of GetCMOrderHistoryLink.
func GetCMTradeHistoryLink(ctx context.Context, c *binance.Client, downloadID string) (*HistoryExportLink, error) {
	return getCMHistoryLink(ctx, c, "trade", downloadID)
}

// GetCMIncomeHistoryLink is the transaction-history counterpart of GetCMOrderHistoryLink.
func GetCMIncomeHistoryLink(ctx context.Context, c *binance.Client, downloadID string) (*HistoryExportLink, error) {
	return getCMHistoryLink(ctx, c, "income", downloadID)
}

func requestCMHistoryExport(ctx context.Context, c *binance.Client, kind string, startTime, endTime int64) (*HistoryExportJob, error) {
	if startTime <= 0 || endTime <= 0 || endTime < startTime {
		return nil, errors.New("binance portfolio margin: ordered positive startTime and endTime are required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: cmHistoryBase + kind + "/asyn"}).SetNeedSign(true)
	req.SetParam("startTime", startTime)
	req.SetParam("endTime", endTime)
	return doCMHistoryRequest[HistoryExportJob](ctx, c, req)
}

func getCMHistoryLink(ctx context.Context, c *binance.Client, kind, downloadID string) (*HistoryExportLink, error) {
	if strings.TrimSpace(downloadID) == "" {
		return nil, errors.New("binance portfolio margin: downloadId is required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: cmHistoryBase + kind + "/asyn/id"}).SetNeedSign(true)
	req.SetParam("downloadId", downloadID)
	return doCMHistoryRequest[HistoryExportLink](ctx, c, req)
}

func doCMHistoryRequest[T any](ctx context.Context, c *binance.Client, req *binance.Request) (*T, error) {
	if c == nil {
		return nil, errors.New("binance portfolio margin: REST client is required")
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	result, err := utils.ParseHttpResponse[T](resp)
	if err != nil {
		return nil, err
	}
	return &result, nil
}
