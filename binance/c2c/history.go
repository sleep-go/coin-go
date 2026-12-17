// Package c2c provides the Binance C2C transaction-history endpoint.
package c2c

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// HistoryFilter selects account records. Zero values leave the defaults up to Binance.
type HistoryFilter struct {
	TradeType      string
	StartTimestamp int64
	EndTimestamp   int64
	Page           int64
	Rows           int64
}
type Record struct {
	OrderNumber          string `json:"orderNumber"`
	AdvertisementNumber  string `json:"advNo"`
	TradeType            string `json:"tradeType"`
	Asset                string `json:"asset"`
	Fiat                 string `json:"fiat"`
	FiatSymbol           string `json:"fiatSymbol"`
	Amount               string `json:"amount"`
	TotalPrice           string `json:"totalPrice"`
	UnitPrice            string `json:"unitPrice"`
	OrderStatus          string `json:"orderStatus"`
	CreateTime           int64  `json:"createTime"`
	Commission           string `json:"commission"`
	CounterpartyNickname string `json:"counterPartNickName"`
	PayMethodName        string `json:"payMethodName"`
	AdditionalKYCVerify  int64  `json:"additionalKycVerify"`
	TakerCommissionRate  string `json:"takerCommissionRate"`
}

type HistoryResponse struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Success *bool    `json:"success"`
	Data    []Record `json:"data"`
	Total   int64    `json:"total"`
}

// History fetches signed account history without initiating a transaction.
func History(ctx context.Context, client *binance.Client, filter HistoryFilter) (*HistoryResponse, error) {
	req := (&binance.Request{Method: http.MethodGet, Path: "/sapi/v1/c2c/orderMatch/listUserOrderHistory"}).SetNeedSign(true)
	req.SetOptionalParam("tradeType", filter.TradeType)
	req.SetOptionalParam("startTimestamp", filter.StartTimestamp)
	req.SetOptionalParam("endTimestamp", filter.EndTimestamp)
	req.SetOptionalParam("page", filter.Page)
	req.SetOptionalParam("rows", filter.Rows)
	response, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	out, err := utils.ParseHttpResponse[*HistoryResponse](response)
	if err != nil {
		return nil, err
	}
	if out.Success != nil && !*out.Success {
		return nil, fmt.Errorf("binance c2c: history rejected (code %q)", out.Code)
	}
	return out, nil
}
