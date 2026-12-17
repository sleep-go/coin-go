package market_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/binance/spot/market"
	"github.com/sleep-go/coin-go/binance/spot/market/ticker"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func newPublicMarketStub(t *testing.T, path string, query url.Values, status int, body string) (*binance.Client, context.Context) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != path || !reflect.DeepEqual(r.URL.Query(), query) {
			t.Errorf("unexpected request: %s %s; want GET %s?%s", r.Method, r.URL, path, query.Encode())
		}
		if r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("public market data must not require credentials")
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	t.Cleanup(cancel)
	client := binance.NewClient("", "", server.URL)
	client.HTTPClient = server.Client()
	return client, ctx
}

func TestDepthOffline(t *testing.T) {
	client, ctx := newPublicMarketStub(t, "/api/v3/depth", url.Values{"symbol": {"BTCUSDT"}}, 200,
		`{"lastUpdateId":1027024,"bids":[["4.00000000","431.00000000"]],"asks":[["4.00000200","12.00000000"]]}`)
	got, err := market.NewDepth(client, "BTCUSDT", 0).Call(ctx)
	if err != nil || got == nil || got.LastUpdateId != 1027024 ||
		!reflect.DeepEqual(got.Bids, [][]string{{"4.00000000", "431.00000000"}}) ||
		!reflect.DeepEqual(got.Asks, [][]string{{"4.00000200", "12.00000000"}}) {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestKlinesOffline(t *testing.T) {
	for _, tc := range []struct {
		path string
		ui   bool
	}{
		{"/api/v3/klines", false}, {"/api/v3/uiKlines", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			client, ctx := newPublicMarketStub(t, tc.path,
				url.Values{"symbol": {"BTCUSDT"}, "interval": {"1h"}, "startTime": {"1499040000000"}, "timeZone": {"+05:45"}},
				200, `[[1499040000000,"1.0","2.0","0.5","1.50","23.4",1499043599999,"4.5",308,"12.3","1.2","0"]]`)
			req := market.NewKlines(client, "BTCUSDT", 0).SetInterval("1h").SetStartTime(1499040000000).SetTimeZone("+05:45")
			call := req.Call
			if tc.ui {
				call = req.CallUI
			}
			got, err := call(ctx)
			if err != nil || len(got) != 1 || got[0] == nil ||
				(*got[0])[0] != float64(1499040000000) || (*got[0])[4] != "1.50" {
				t.Fatalf("got %v, err %v", got, err)
			}
		})
	}
}

func TestPriceOffline(t *testing.T) {
	client, ctx := newPublicMarketStub(t, "/api/v3/ticker/price",
		url.Values{"symbols": {`["BTCUSDT","ETHUSDT"]`}}, 200,
		`[{"symbol":"BTCUSDT","price":"58771.01234567"},{"symbol":"ETHUSDT","price":"3123.00"}]`)
	got, err := ticker.NewPrice(client, []string{"BTCUSDT", "ETHUSDT"}).Call(ctx)
	if err != nil || len(got) != 2 || got[0] == nil || got[1] == nil ||
		got[0].Symbol != "BTCUSDT" || got[0].Price != "58771.01234567" || got[1].Price != "3123.00" {
		t.Fatalf("got %v, err %v", got, err)
	}
}

func TestReferencePriceOffline(t *testing.T) {
	for _, tt := range []struct {
		name      string
		status    int
		body      string
		wantPrice string
	}{
		{"set", 200, `{"symbol":"BAZUSD","referencePrice":"10.00","timestamp":1770736694138}`, "10.00"},
		{"unset", 200, `{"symbol":"BAZUSD","referencePrice":null,"timestamp":1770736694138}`, ""},
		{"never set", 400, `{"code":-2043,"msg":"This symbol doesn't have a reference price."}`, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client, ctx := newPublicMarketStub(t, "/api/v3/referencePrice", url.Values{"symbol": {"BAZUSD"}}, tt.status, tt.body)
			got, err := market.NewReferencePrice(client, "BAZUSD").Call(ctx)
			if tt.status != 200 {
				var apiErr *apierrors.Error
				if got != nil || !errors.As(err, &apiErr) || apiErr.Code != -2043 {
					t.Fatalf("got %+v, err %v", got, err)
				}
				return
			}
			if err != nil || got == nil || got.Symbol != "BAZUSD" || got.Timestamp != 1770736694138 {
				t.Fatalf("got %+v, err %v", got, err)
			}
			if tt.wantPrice == "" {
				if got.ReferencePrice != nil {
					t.Fatalf("expected nil reference price, got %v", *got.ReferencePrice)
				}
			} else if got.ReferencePrice == nil || *got.ReferencePrice != tt.wantPrice {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestReferencePriceCalculationOffline(t *testing.T) {
	t.Run("arithmetic mean", func(t *testing.T) {
		client, ctx := newPublicMarketStub(t, "/api/v3/referencePrice/calculation",
			url.Values{"symbol": {"BAZUSD"}, "symbolStatus": {"TRADING"}}, 200,
			`{"symbol":"BAZUSD","calculationType":"ARITHMETIC_MEAN","bucketCount":10,"bucketWidthMs":1000}`)
		got, err := market.NewReferencePriceCalculation(client, "BAZUSD").SetSymbolStatus("TRADING").Call(ctx)
		if err != nil || got == nil || got.Symbol != "BAZUSD" || got.CalculationType != "ARITHMETIC_MEAN" ||
			got.BucketCount == nil || *got.BucketCount != 10 || got.BucketWidthMs == nil || *got.BucketWidthMs != 1000 ||
			got.ExternalCalculationID != nil {
			t.Fatalf("got %+v, err %v", got, err)
		}
	})
	t.Run("external", func(t *testing.T) {
		client, ctx := newPublicMarketStub(t, "/api/v3/referencePrice/calculation", url.Values{"symbol": {"BAZUSD"}}, 200,
			`{"symbol":"BAZUSD","calculationType":"EXTERNAL","externalCalculationId":42}`)
		got, err := market.NewReferencePriceCalculation(client, "BAZUSD").Call(ctx)
		if err != nil || got == nil || got.CalculationType != "EXTERNAL" ||
			got.ExternalCalculationID == nil || *got.ExternalCalculationID != 42 ||
			got.BucketCount != nil || got.BucketWidthMs != nil {
			t.Fatalf("got %+v, err %v", got, err)
		}
	})
}

func TestDepthSymbolStatusOffline(t *testing.T) {
	client, ctx := newPublicMarketStub(t, "/api/v3/depth", url.Values{"symbol": {"BTCUSDT"}, "limit": {"7500"}, "symbolStatus": {"TRADING"}}, 400,
		`{"code":-1220,"msg":"Symbol does not match status."}`)
	_, err := market.NewDepthWithOptions(client, "BTCUSDT", market.DepthOptions{Limit: enums.Limit7500, SymbolStatus: "TRADING"}).Call(ctx)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1220 {
		t.Fatalf("got %v; want API error -1220", err)
	}
}
