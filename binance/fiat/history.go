// Package fiat provides Binance's signed, read-only fiat history and order queries.
package fiat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// DepositWithdrawType distinguishes the two directions of fiat transfers.
type DepositWithdrawType string

const (
	Deposit  DepositWithdrawType = "0"
	Withdraw DepositWithdrawType = "1"
)

// PaymentType distinguishes the two directions of fiat-funded crypto trades.
type PaymentType string

const (
	Buy  PaymentType = "0"
	Sell PaymentType = "1"
)

// HistoryOptions filters a history query. BeginTime and EndTime are Unix
// milliseconds. Zero-valued fields are omitted and use Binance's defaults.
type HistoryOptions struct {
	BeginTime int64
	EndTime   int64
	Page      int64
	Rows      int64
}

// DepositWithdrawRecord describes one fiat deposit or withdrawal. Monetary
// values are represented as decimal strings, as returned by Binance.
type DepositWithdrawRecord struct {
	OrderNo         string `json:"orderNo"`
	FiatCurrency    string `json:"fiatCurrency"`
	IndicatedAmount string `json:"indicatedAmount"`
	Amount          string `json:"amount"`
	TotalFee        string `json:"totalFee"`
	Method          string `json:"method"`
	Status          string `json:"status"`
	CreateTime      int64  `json:"createTime"`
	UpdateTime      int64  `json:"updateTime"`
}

// PaymentRecord describes one payment made to buy or sell cryptocurrency.
type PaymentRecord struct {
	OrderNo        string `json:"orderNo"`
	SourceAmount   string `json:"sourceAmount"`
	FiatCurrency   string `json:"fiatCurrency"`
	ObtainAmount   string `json:"obtainAmount"`
	CryptoCurrency string `json:"cryptoCurrency"`
	TotalFee       string `json:"totalFee"`
	Price          string `json:"price"`
	Status         string `json:"status"`
	PaymentMethod  string `json:"paymentMethod"`
	CreateTime     int64  `json:"createTime"`
	UpdateTime     int64  `json:"updateTime"`
}

// OrderDetail describes an individual fiat withdrawal order.
type OrderDetail struct {
	OrderID      string                     `json:"orderId"`
	OrderStatus  string                     `json:"orderStatus"`
	Amount       string                     `json:"amount"`
	Fee          string                     `json:"fee"`
	FiatCurrency string                     `json:"fiatCurrency"`
	ErrorCode    string                     `json:"errorCode"`
	ErrorMessage string                     `json:"errorMessage"`
	Ext          map[string]json.RawMessage `json:"ext"`
}

// Response contains data and envelope metadata from a fiat query.
// Total is returned for history queries, and Success may be omitted by Binance.
type Response[T any] struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
	Total   int64  `json:"total"`
	Success *bool  `json:"success"`
}

// APIError reports a Fiat API business failure returned in a successful HTTP response.
type APIError struct {
	Code    string
	Message string
}

func (e *APIError) Error() string {
	return "binance fiat: " + e.Code + ": " + e.Message
}

// GetDepositWithdrawHistory returns the signed fiat deposit or withdrawal history.
func GetDepositWithdrawHistory(ctx context.Context, client *binance.Client, direction DepositWithdrawType, options HistoryOptions) (*Response[[]DepositWithdrawRecord], error) {
	if direction != Deposit && direction != Withdraw {
		return nil, errors.New("binance fiat: invalid deposit/withdraw transaction type")
	}
	return getHistory[DepositWithdrawRecord](ctx, client, "/sapi/v1/fiat/orders", string(direction), options)
}

// GetPaymentsHistory returns the signed fiat payment history for crypto buys or sells.
func GetPaymentsHistory(ctx context.Context, client *binance.Client, direction PaymentType, options HistoryOptions) (*Response[[]PaymentRecord], error) {
	if direction != Buy && direction != Sell {
		return nil, errors.New("binance fiat: invalid payment transaction type")
	}
	return getHistory[PaymentRecord](ctx, client, "/sapi/v1/fiat/payments", string(direction), options)
}

// GetOrderDetail returns the signed status and details for a fiat withdrawal order.
func GetOrderDetail(ctx context.Context, client *binance.Client, orderNo string) (*Response[*OrderDetail], error) {
	if strings.TrimSpace(orderNo) == "" {
		return nil, errors.New("binance fiat: order number is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/fiat/get-order-detail"}
	req.SetParam("orderNo", orderNo)
	return get[*OrderDetail](ctx, client, req)
}

func getHistory[T any](ctx context.Context, client *binance.Client, path, transactionType string, options HistoryOptions) (*Response[[]T], error) {
	if options.BeginTime < 0 || options.EndTime < 0 || options.Page < 0 || options.Rows < 0 ||
		(options.EndTime != 0 && options.BeginTime > options.EndTime) {
		return nil, errors.New("binance fiat: invalid history options")
	}
	req := &binance.Request{Method: http.MethodGet, Path: path}
	req.SetParam("transactionType", transactionType).
		SetOptionalParam("beginTime", options.BeginTime).
		SetOptionalParam("endTime", options.EndTime).
		SetOptionalParam("page", options.Page).
		SetOptionalParam("rows", options.Rows)
	return get[[]T](ctx, client, req)
}

func get[T any](ctx context.Context, client *binance.Client, req *binance.Request) (*Response[T], error) {
	res, err := client.Do(ctx, req.SetNeedSign(true))
	if err != nil {
		return nil, err
	}
	result, err := utils.ParseHttpResponse[*Response[T]](res)
	if err != nil {
		return nil, err
	}
	if result.Success != nil && !*result.Success {
		return nil, &APIError{Code: result.Code, Message: result.Message}
	}
	return result, nil
}
