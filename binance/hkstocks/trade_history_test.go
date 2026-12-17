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

func tradeHistoryFixture(t *testing.T, query url.Values, status int, body string) *binance.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sapi/v1/equity-hk/trade/history" ||
			r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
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
	t.Cleanup(server.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	c.TimeOffset = 5000
	return c
}

func TestHKTradeHistorySignedFiltersAndExactExecution(t *testing.T) {
	p := TradeHistoryParams{
		StartTime: 1789000000000, EndTime: 1790000000000, Symbol: "00700", Side: "SELL",
		OrderID: "fixture+id&2", Current: 3, Size: 100,
	}
	c := tradeHistoryFixture(t, url.Values{
		"startTime": {"1789000000000"}, "endTime": {"1790000000000"}, "symbol": {"00700"}, "side": {"SELL"},
		"orderId": {"fixture+id&2"}, "current": {"3"}, "size": {"100"},
	}, http.StatusOK, `{"total":201,"page":3,"size":100,"rows":[
		{"executionId":"exec-9007199254740993","orderId":"fixture+id&2","clientOrderId":"fixture-client","symbol":"00700",
		"quote":"USDC","side":"SELL","orderType":"LIMIT","price":"320.3800000000000003","qty":"100",
		"fee":"57.02000000","total":"32038.0000000000000001","fillFxRate":"7.8200000000000001",
		"executionAt":1789999995000,"updatedAt":1790000005000,"settlementDate":1790200000000}
	]}`)
	got, err := TradeHistory(context.Background(), c, p)
	if err != nil || got == nil || got.Total != 201 || got.Page != 3 || got.Size != 100 || len(got.Rows) != 1 {
		t.Fatalf("history = %+v, %v", got, err)
	}
	want := TradeHistoryRow{
		ExecutionID: "exec-9007199254740993", OrderID: "fixture+id&2", ClientOrderID: "fixture-client",
		Symbol: "00700", QuoteAsset: "USDC", Side: "SELL", OrderType: "LIMIT", Price: "320.3800000000000003", Qty: "100",
		Fee: "57.02000000", Total: "32038.0000000000000001", FillFXRate: "7.8200000000000001",
		ExecutionAt: 1789999995000, UpdatedAt: 1790000005000, SettlementDate: 1790200000000,
	}
	if got.Rows[0] != want {
		t.Fatalf("execution = %+v; want %+v", got.Rows[0], want)
	}
}

func TestHKTradeHistoryDefaultFiltersAndErrors(t *testing.T) {
	ctx := context.Background()
	q := url.Values{"startTime": {"0"}, "endTime": {"0"}}
	c := tradeHistoryFixture(t, q, http.StatusOK, `{"total":0,"page":1,"size":20,"rows":[]}`)
	got, err := TradeHistory(ctx, c, TradeHistoryParams{})
	if err != nil || got == nil || got.Total != 0 || got.Page != 1 || got.Size != 20 || got.Rows == nil || len(got.Rows) != 0 {
		t.Fatalf("empty history = %+v, %v", got, err)
	}
	c = tradeHistoryFixture(t, q, http.StatusForbidden, `{"code":-2015,"msg":"fixture refusal"}`)
	_, err = TradeHistory(ctx, c, TradeHistoryParams{})
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -2015 {
		t.Fatalf("expected typed API refusal; got %v", err)
	}
	if _, err := TradeHistory(ctx, nil, TradeHistoryParams{}); err == nil {
		t.Fatal("expected missing key error")
	}
}

func TestHKTradeHistoryInvalidDoesNotReachTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid input reached transport")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	c := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	for _, p := range []TradeHistoryParams{{StartTime: 2, EndTime: 1}, {Symbol: "700"}, {Side: "buy"}, {Current: -1}, {Size: -1}, {Size: 101}} {
		if _, err := TradeHistory(context.Background(), c, p); err == nil {
			t.Fatalf("accepted invalid params: %+v", p)
		}
	}
}
