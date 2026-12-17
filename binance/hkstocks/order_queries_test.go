package hkstocks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func orderQueryFixture(t *testing.T, path string, query url.Values, status int, body string) *binance.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sapi/v1/equity-hk/order/"+path || r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		mac.Write([]byte(q.Encode()))
		ts, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
		if sig != hex.EncodeToString(mac.Sum(nil)) || err != nil || ts <= 0 || q.Get("recvWindow") != "5000" {
			t.Error("invalid signed query")
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		if q.Encode() != query.Encode() {
			t.Errorf("query = %s; want %s", q.Encode(), query.Encode())
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	c.TimeOffset = 5000
	return c
}

func TestHKStockOrderHistory(t *testing.T) {
	c := orderQueryFixture(t, "history", url.Values{
		"startTime": {"1"}, "endTime": {"1790000000000"}, "symbol": {"00700"}, "orderType": {"STOP_LOSS_LIMIT"}, "side": {"BUY"},
		"orderStatus": {"FILLED,CANCELED"}, "current": {"2"}, "size": {"100"},
	}, http.StatusOK, `{"total":101,"page":2,"size":100,"rows":[{"orderId":"fixture-id","clientOrderId":"fixture-client",
		"symbol":"00700","quote":"USDC","side":"BUY","orderType":"STOP_LOSS_LIMIT","price":"320.400000001",
		"stopPrice":"320.4100","triggered":false,"qty":"100","filledQty":"25","totalAmount":"8100.00000000",
		"totalAmountQuote":"1035.8044000000000001","fee":"5.40000","feeQuote":"0.6900","session":null,
		"status":"CANCELED","isOddLot":true,"tokenize":false,"source":"sapi","cancelable":false,
		"createdAt":1790000000000,"updatedAt":1790000120000}]}`)
	got, err := OrderHistory(context.Background(), c, OrderHistoryParams{
		StartTime: 1, EndTime: 1790000000000, Symbol: "00700", OrderType: "STOP_LOSS_LIMIT", Side: "BUY",
		OrderStatuses: []string{"FILLED", "CANCELED"}, Current: 2, Size: 100,
	})
	if err != nil || got == nil || len(got.Rows) != 1 || got.Total != 101 || got.Page != 2 || got.Size != 100 {
		t.Fatalf("history = %+v, %v", got, err)
	}
	row := got.Rows[0]
	if row.OrderID != "fixture-id" || row.ClientOrderID != "fixture-client" || row.Symbol != "00700" || row.QuoteAsset != "USDC" ||
		row.Price == nil || *row.Price != "320.400000001" || row.StopPrice == nil || *row.StopPrice != "320.4100" ||
		row.Triggered == nil || *row.Triggered || row.Session != nil || !row.IsOddLot || row.UpdatedAt != 1790000120000 ||
		row.TotalAmount != "8100.00000000" || row.TotalAmountQuote != "1035.8044000000000001" || row.Fee != "5.40000" || row.FeeQuote != "0.6900" {
		t.Fatalf("history row lost wire values: %+v", row)
	}
	c = orderQueryFixture(t, "history", url.Values{"startTime": {"0"}, "endTime": {"0"}}, http.StatusOK, `{"total":0,"page":1,"size":20,"rows":[]}`)
	got, err = OrderHistory(context.Background(), c, OrderHistoryParams{})
	if err != nil || got == nil || got.Rows == nil || len(got.Rows) != 0 || got.Size != 20 {
		t.Fatalf("empty history = %+v, %v", got, err)
	}
}

func TestHKStockOrderDetail(t *testing.T) {
	c := orderQueryFixture(t, "detail", url.Values{"orderId": {"fixture-id"}, "clientOrderId": {"fixture+a&b"}}, http.StatusOK, `{
		"orderId":"fixture-id","clientOrderId":"fixture+a&b","symbol":"00700","quote":"USDC","status":"FILLED","orderType":"LIMIT",
		"side":"SELL","qty":"100","filledQty":"100","totalAmount":"32038.00000","totalAmountQuote":"4104.8300000","fee":"57.02",
		"feeQuote":"7.29","session":"HK_CTS","stopPrice":null,"triggered":null,"createdAt":1790000000000,"updatedAt":1790000120000,
		"symbolName":"TENCENT","limitPrice":"320.400","filledAvgPrice":"320.38","filledPercent":"100.0000","timeInForce":"DAY",
		"tradeValue":"32038.00","commission":"16.02","platformFee":"0.00","fillFxRate":"7.8200",
		"filledAt":1790000115000,"canceledAt":null,"expiredAt":null,"settlementDate":1790200000000,
		"trades":[{"executionId":"opaque-exec","executionAt":1790000115000,"price":"320.380000001","qty":"100.00","fee":"57.0200","fillFxRate":"7.82000000001"}]
	}`)
	got, err := OrderDetail(context.Background(), c, OrderDetailParams{OrderID: "fixture-id", ClientOrderID: "fixture+a&b"})
	if err != nil || got == nil {
		t.Fatalf("detail = %+v, %v", got, err)
	}
	if got.OrderID != "fixture-id" || got.ClientOrderID != "fixture+a&b" || got.QuoteAsset != "USDC" || got.FeeQuote != "7.29" ||
		got.LimitPrice == nil || *got.LimitPrice != "320.400" || got.SymbolName != "TENCENT" || got.Triggered != nil || got.StopPrice != nil ||
		got.FilledAt == nil || *got.FilledAt != 1790000115000 || got.CanceledAt != nil || got.ExpiredAt != nil || got.SettlementDate != 1790200000000 ||
		len(got.Trades) != 1 || got.Trades[0] != (OrderExecution{ExecutionID: "opaque-exec", ExecutionAt: 1790000115000, Price: "320.380000001", Qty: "100.00", Fee: "57.0200", FillFXRate: "7.82000000001"}) {
		t.Fatalf("detail lost wire values: %+v", got)
	}
	for _, p := range []OrderDetailParams{{OrderID: "oid"}, {ClientOrderID: "cid"}} {
		q := make(url.Values)
		if p.OrderID != "" {
			q.Set("orderId", p.OrderID)
		} else {
			q.Set("clientOrderId", p.ClientOrderID)
		}
		c = orderQueryFixture(t, "detail", q, http.StatusForbidden, `{"code":-2015,"msg":"fixture refusal"}`)
		if _, err := OrderDetail(context.Background(), c, p); err == nil {
			t.Fatal("missing API error")
		} else {
			var apiErr *apierrors.Error
			if !errors.As(err, &apiErr) || apiErr.Code != -2015 {
				t.Fatalf("wrong API error: %v", err)
			}
		}
	}
}

func TestHKStockOrderQueryValidationNoRequest(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid input reached transport")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer s.Close()
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	for _, p := range []OrderHistoryParams{{StartTime: 2, EndTime: 1}, {Symbol: "700"}, {OrderType: "BAD"}, {Side: "BAD"}, {OrderStatuses: []string{"BAD"}}, {Current: -1}, {Size: 101}, {Size: -1}} {
		if _, err := OrderHistory(context.Background(), c, p); err == nil {
			t.Fatalf("accepted invalid query %+v", p)
		}
	}
	if _, err := OrderDetail(context.Background(), c, OrderDetailParams{}); err == nil {
		t.Fatal("accepted missing IDs")
	}
	if _, err := OrderDetail(context.Background(), nil, OrderDetailParams{OrderID: "oid"}); err == nil {
		t.Fatal("accepted missing credentials")
	}
}
