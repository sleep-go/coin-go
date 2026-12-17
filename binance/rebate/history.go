// Package rebate provides the Binance REBATE transaction-history endpoint.
package rebate

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// HistoryFilter selects account records. Zero values leave the defaults up to Binance.
type HistoryFilter struct {
	StartTime int64
	EndTime   int64
	Page      int64
}
type Record struct {
	Asset      string `json:"asset"`
	Type       int64  `json:"type"`
	Amount     string `json:"amount"`
	UpdateTime int64  `json:"updateTime"`
}
type Page struct {
	Page         int64    `json:"page"`
	TotalRecords int64    `json:"totalRecords"`
	TotalPageNum int64    `json:"totalPageNum"`
	Records      []Record `json:"data"`
}
type HistoryResponse struct {
	Status string `json:"status"`
	Type   string `json:"type"`
	Code   string `json:"code"`
	Data   Page   `json:"data"`
}

// History fetches signed account history without initiating a transaction.
func History(ctx context.Context, client *binance.Client, filter HistoryFilter) (*HistoryResponse, error) {
	req := (&binance.Request{Method: http.MethodGet, Path: "/sapi/v1/rebate/taxQuery"}).SetNeedSign(true)
	req.SetOptionalParam("startTime", filter.StartTime)
	req.SetOptionalParam("endTime", filter.EndTime)
	req.SetOptionalParam("page", filter.Page)
	response, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*HistoryResponse](response)
}
