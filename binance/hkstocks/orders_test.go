package hkstocks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func openOrdersFixture(t *testing.T, body string, status int) *binance.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sapi/v1/equity-hk/order/open-orders" || r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		ts, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
		if err != nil || ts <= 0 || len(q) != 3 || q.Get("recvWindow") != "5000" || len(q["signature"]) != 1 {
			t.Errorf("expected signature and timestamp, optional recvWindow, and no business params")
		}
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		mac.Write([]byte(q.Encode()))
		if sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("signed query does not match request")
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	c.TimeOffset = 5000
	return c
}

func TestOpenOrders(t *testing.T) {
	ctx := context.Background()
	c := openOrdersFixture(t, `[
		{"orderId":"01900000-1234","clientOrderId":"fixture-a","symbol":"00700","quoteAsset":"USDC","side":"BUY","orderType":"LIMIT","limitPrice":"320.4000","qty":"100","filledQty":"25","filledNotional":"8010.00000000","totalCost":"1025.2580030000000001","filledPercent":"25.000","status":"PARTIALLY_FILLED","session":"HK_CTS","createdAt":1790000000000,"updatedAt":1790000015000},
		{"orderId":"01900000-5678","clientOrderId":"fixture-b","symbol":"00941","quoteAsset":"USDC","side":"SELL","orderType":"MARKET","limitPrice":null,"qty":"200","filledQty":"0","filledNotional":"0","totalCost":"0","filledPercent":"0","status":"PENDING_NEW","session":null,"createdAt":1790000001000,"updatedAt":1790000001000}
	]`, http.StatusOK)
	price, session := "320.4000", "HK_CTS"
	want := []OpenOrder{
		{
			OrderID: "01900000-1234", ClientOrderID: "fixture-a", Symbol: "00700", QuoteAsset: "USDC",
			Side: "BUY", OrderType: "LIMIT", LimitPrice: &price, Qty: "100", FilledQty: "25",
			FilledNotional: "8010.00000000", TotalCost: "1025.2580030000000001", FilledPercent: "25.000",
			Status: "PARTIALLY_FILLED", Session: &session, CreatedAt: 1790000000000, UpdatedAt: 1790000015000,
		},
		{
			OrderID: "01900000-5678", ClientOrderID: "fixture-b", Symbol: "00941", QuoteAsset: "USDC",
			Side: "SELL", OrderType: "MARKET", Qty: "200", FilledQty: "0", FilledNotional: "0", TotalCost: "0",
			FilledPercent: "0", Status: "PENDING_NEW", CreatedAt: 1790000001000, UpdatedAt: 1790000001000,
		},
	}
	got, err := OpenOrders(ctx, c)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("OpenOrders = %+v, %v; want %+v", got, err, want)
	}
}

func TestOpenOrdersEmptyAndErrors(t *testing.T) {
	ctx := context.Background()
	got, err := OpenOrders(ctx, openOrdersFixture(t, `[]`, http.StatusOK))
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("expected empty array, got %+v, %v", got, err)
	}
	if _, err := OpenOrders(ctx, nil); err == nil {
		t.Fatal("nil client should return an error")
	}
	c := openOrdersFixture(t, `{"code":-2015,"msg":"fixture rejection"}`, http.StatusForbidden)
	if _, err := OpenOrders(ctx, c); err == nil {
		t.Fatal("HTTP rejection should return an error")
	}
}
