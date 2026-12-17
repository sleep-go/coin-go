// Package pay provides the Binance PAY transaction-history endpoint.
package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// HistoryFilter selects account records. Zero values leave the defaults up to Binance.
type HistoryFilter struct {
	StartTime int64
	EndTime   int64
	Limit     int64
}
type Record struct {
	TransactionID   string        `json:"transactionId"`
	OrderType       string        `json:"orderType"`
	TransactionTime int64         `json:"transactionTime"`
	Amount          string        `json:"amount"`
	Currency        string        `json:"currency"`
	WalletType      int64         `json:"walletType"`
	WalletTypes     []int64       `json:"walletTypes"`
	FundsDetail     []FundsDetail `json:"fundsDetail"`
	PayerInfo       *Party        `json:"payerInfo"`
	ReceiverInfo    *Party        `json:"receiverInfo"`
}
type FundsDetail struct {
	Currency        string            `json:"currency"`
	Amount          string            `json:"amount"`
	WalletAssetCost map[string]string `json:"walletAssetCost"`
}
type Party struct {
	Name        string          `json:"name"`
	Type        string          `json:"type"`
	BinanceID   string          `json:"binanceId"`
	AccountID   string          `json:"accountId"`
	Email       string          `json:"email"`
	CountryCode string          `json:"countryCode"`
	PhoneNumber string          `json:"phoneNumber"`
	MobileCode  string          `json:"mobileCode"`
	Extend      json.RawMessage `json:"extend"`
}
type HistoryResponse struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Success *bool    `json:"success"`
	Data    []Record `json:"data"`
}

// History fetches signed account history without initiating a transaction.
func History(ctx context.Context, client *binance.Client, filter HistoryFilter) (*HistoryResponse, error) {
	req := (&binance.Request{Method: http.MethodGet, Path: "/sapi/v1/pay/transactions"}).SetNeedSign(true)
	req.SetOptionalParam("startTime", filter.StartTime)
	req.SetOptionalParam("endTime", filter.EndTime)
	req.SetOptionalParam("limit", filter.Limit)
	response, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	out, err := utils.ParseHttpResponse[*HistoryResponse](response)
	if err != nil {
		return nil, err
	}
	if out.Success != nil && !*out.Success {
		return nil, fmt.Errorf("binance pay: history rejected (code %q)", out.Code)
	}
	return out, nil
}
