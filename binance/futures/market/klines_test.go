package market_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/market"
)

func TestFuturesKlineRoutes(t *testing.T) {
	for _, tc := range []struct {
		path, query string
		call        func(market.Klines, context.Context) ([]*market.KlinesResponse, error)
	}{
		{"klines", "interval=1h&symbol=BTCUSDT", market.Klines.Call},
		{"continuousKlines", "contractType=PERPETUAL&interval=1h&pair=BTCUSDT", market.Klines.CallContinuousKlines},
		{"indexPriceKlines", "interval=1h&pair=BTCUSDT", market.Klines.CallIndexPriceKlines},
		{"markPriceKlines", "interval=1h&symbol=BTCUSDT", market.Klines.CallMarkPriceKlines},
		{"premiumIndexKlines", "interval=1h&symbol=BTCUSDT", market.Klines.CallPremiumIndexKlines},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/fapi/v1/"+tc.path || r.URL.RawQuery != tc.query {
					t.Errorf("got %s %s; want %s?%s", r.Method, r.URL, tc.path, tc.query)
				}
				io.WriteString(w, "[]")
			}))
			defer s.Close()
			k := market.NewKlines(binance.NewClient("", "", s.URL), "BTCUSDT", 0).SetInterval("1h").SetContractType("PERPETUAL").SetTimeZone("8")
			if _, err := tc.call(k, context.Background()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
