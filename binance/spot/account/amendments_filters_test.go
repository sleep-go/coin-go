package account_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/account"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountAmendmentsAndFilters(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "offline" {
			t.Error("expected signed GET")
		}
		if q.Get("symbol") == "UNKNOWN" {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"code":-1121,"msg":"Invalid symbol"}`)
			return
		}
		if q.Get("symbol") != "BTCUSDT" {
			t.Error("wrong symbol")
		}
		switch r.URL.Path {
		case "/api/v3/order/amendments":
			if q.Get("orderId") != "12345678901" || q.Get("fromExecutionId") != "0" || q.Get("limit") != "10" {
				t.Error("bad amendment filters")
			}
			fmt.Fprint(w, `[{"symbol":"BTCUSDT","orderId":12345678901,"executionId":13,"origQty":"0.30000","newQty":"0.20000","time":1741669661670}]`)
		case "/api/v3/myFilters":
			fmt.Fprint(w, `{"exchangeFilters":[{"filterType":"EXCHANGE_MAX_NUM_ORDERS","maxNumOrders":1000}],"symbolFilters":[{"filterType":"PRICE_FILTER","tickSize":"0.000100"}],"assetFilters":[{"filterType":"MAX_ASSET","limit":"100.0000","asset":"BNB"}],"rateLimits":[{"rateLimitType":"REQUEST_WEIGHT","interval":"MINUTE","intervalNum":1,"limit":6000,"count":321}]}`)
		default:
			t.Error("unknown path")
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	c := binance.NewClient("offline", "test-only", s.URL)
	ctx := context.Background()
	from := int64(0)
	records, err := account.GetOrderAmendments(ctx, c, account.OrderAmendmentsQuery{Symbol: "BTCUSDT", OrderID: 12345678901, FromExecutionID: &from, Limit: 10})
	if err != nil || len(records) != 1 || records[0].OrderID != 12345678901 || records[0].NewQty != "0.20000" {
		t.Fatalf("amendments: %+v %v", records, err)
	}
	f, err := account.GetMyFilters(ctx, c, "BTCUSDT")
	if err != nil || len(f.SymbolFilters) != 1 || string(f.SymbolFilters[0]["tickSize"]) != `"0.000100"` || len(f.AssetFilters) != 1 || string(f.AssetFilters[0]["asset"]) != `"BNB"` || len(f.ExchangeFilters) != 1 || len(f.RateLimits) != 1 || f.RateLimits[0].Count != 321 {
		t.Fatalf("filters: %+v %v", f, err)
	}
	_, err = account.GetMyFilters(ctx, c, "UNKNOWN")
	var api *apierrors.Error
	if !errors.As(err, &api) || api.Code != -1121 {
		t.Fatalf("wrong error: %v", err)
	}
}
