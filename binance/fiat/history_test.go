package fiat

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestSignedFiatQueries(t *testing.T) {
	type fixture struct {
		path  string
		query map[string]string
		json  string
	}
	fixtures := []fixture{
		{"/sapi/v1/fiat/orders", map[string]string{"transactionType": "0", "beginTime": "1641782889000", "endTime": "1641782889010", "page": "2", "rows": "40"}, `{"code":"000000","total":945,"success":true,"data":[{"orderNo":"09007199254740993","fiatCurrency":"EUR","indicatedAmount":"123.45000000","amount":"123.44","totalFee":"0.01","method":"Bank Transfer","status":"Successful","createTime":1641782889000,"updateTime":1641782889010}]}`},
		{"/sapi/v1/fiat/payments", map[string]string{"transactionType": "1"}, `{"code":"000000","total":1,"success":true,"data":[{"orderNo":"PAY-1","sourceAmount":"0.015","fiatCurrency":"USD","obtainAmount":"43.02","cryptoCurrency":"USDT","totalFee":"0.01","price":"2868.00","status":"Completed","paymentMethod":"Card","createTime":42,"updateTime":43}]}`},
		{"/sapi/v1/fiat/get-order-detail", map[string]string{"orderNo": "ID/one + two"}, `{"code":"000000","success":true,"data":{"orderId":"09007199254740993","orderStatus":"SUCCESS","fiatCurrency":"BRL","amount":"35.00","fee":"0.01","errorCode":"","errorMessage":"","ext":{"providerId":9007199254740993}}}`},
	}
	calls := make(chan string, len(fixtures))
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.URL.Path
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.Header.Get("X-MBX-APIKEY") != "fixture-key" || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" {
			t.Errorf("not a signed GET with the requested window: %s %s", r.Method, r.URL)
		}
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		_, _ = mac.Write([]byte(q.Encode()))
		if sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("incorrect HMAC signature")
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		for _, f := range fixtures {
			if r.URL.Path == f.path {
				if len(q) != len(f.query) {
					t.Errorf("unexpected query fields: %v", q)
				}
				for k, v := range f.query {
					if q.Get(k) != v {
						t.Errorf("%s = %s; want %s", k, q.Get(k), v)
					}
				}
				_, _ = w.Write([]byte(f.json))
				return
			}
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	c.TimeOffset = 5000
	ctx := context.Background()

	deposits, err := GetDepositWithdrawHistory(ctx, c, Deposit, HistoryOptions{BeginTime: 1641782889000, EndTime: 1641782889010, Page: 2, Rows: 40})
	if err != nil || len(deposits.Data) != 1 || deposits.Total != 945 || deposits.Data[0].OrderNo != "09007199254740993" || deposits.Data[0].IndicatedAmount != "123.45000000" {
		t.Fatalf("deposit history = %#v, %v", deposits, err)
	}
	payments, err := GetPaymentsHistory(ctx, c, Sell, HistoryOptions{})
	if err != nil || len(payments.Data) != 1 || payments.Data[0].Price != "2868.00" || payments.Data[0].PaymentMethod != "Card" {
		t.Fatalf("payments history = %#v, %v", payments, err)
	}
	detail, err := GetOrderDetail(ctx, c, "ID/one + two")
	if err != nil || detail.Data == nil || detail.Data.OrderID != "09007199254740993" || string(detail.Data.Ext["providerId"]) != "9007199254740993" {
		t.Fatalf("order detail = %#v, %v", detail, err)
	}
	for _, f := range fixtures {
		if path := <-calls; path != f.path {
			t.Errorf("got %s, want %s", path, f.path)
		}
	}
}

func TestFiatBusinessError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":"820052","message":"order not found","success":false,"data":null}`))
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	out, err := GetOrderDetail(context.Background(), c, "missing")
	var businessErr *APIError
	if out != nil || !errors.As(err, &businessErr) || businessErr.Code != "820052" || businessErr.Message != "order not found" {
		t.Fatalf("detail = %#v, error = %#v", out, err)
	}
}

func TestFiatRejectsMissingRequiredParameters(t *testing.T) {
	ctx := context.Background()
	if _, err := GetDepositWithdrawHistory(ctx, nil, "", HistoryOptions{}); err == nil {
		t.Error("missing deposit/withdraw type accepted")
	}
	if _, err := GetPaymentsHistory(ctx, nil, "x", HistoryOptions{}); err == nil {
		t.Error("invalid payment type accepted")
	}
	if _, err := GetOrderDetail(ctx, nil, " "); err == nil {
		t.Error("empty order number accepted")
	}
}
