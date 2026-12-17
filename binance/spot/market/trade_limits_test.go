package market_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/binance/spot/market"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSpotRESTTradeLimits(t *testing.T) {
	for _, limit := range []enums.LimitType{0, 50} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if limit == 0 && q.Has("limit") || limit != 0 && q.Get("limit") != "50" {
				t.Errorf("wrong limit: %s %v", r.URL.Path, q)
			}
			if r.URL.Path == "/api/v3/historicalTrades" && (q.Get("fromId") != "0") {
				t.Error("explicit fromId=0 lost")
			}
			fmt.Fprint(w, "[]")
		}))
		c := binance.NewClient("", "", s.URL)
		ctx := context.Background()
		_, recent := market.NewTrades(c, "BTCUSDT", limit).Call(ctx)
		_, hist := market.NewHistoryTrades(c, "BTCUSDT", limit).SetFromId(0).Call(ctx)
		_, agg := market.NewAggTrades(c, "BTCUSDT", limit).Call(ctx)
		s.Close()
		if recent != nil || hist != nil || agg != nil {
			t.Fatalf("trade requests: %v %v %v", recent, hist, agg)
		}
	}
}
