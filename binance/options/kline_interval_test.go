package options_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/options"
)

func TestOptionsWSKlineRejectsRESTOnlyIntervalsBeforeHandshake(t *testing.T) {
	ctx := context.Background()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "unexpected upgrade", http.StatusBadRequest)
	}))
	defer server.Close()
	streams := options.MarketStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	for _, interval := range []string{"8h", "1M"} {
		err := streams.Klines(ctx, "BTC-270123-126000-C", interval, func(options.KlineEvent) error {
			t.Error("invalid interval delivered a candle")
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), "unsupported interval") {
			t.Errorf("interval %q error = %v; want local validation error", interval, err)
		}
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("unsupported intervals initiated %d handshake(s)", got)
	}
}

func TestOptionsRESTKlineRetainsItsDocumentedIntervals(t *testing.T) {
	for _, interval := range []string{"8h", "1M"} {
		t.Run(interval, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/eapi/v1/klines" || r.URL.Query().Get("interval") != interval {
					t.Errorf("wrong REST route: %s %s", r.Method, r.URL.RequestURI())
				}
				fmt.Fprint(w, `[[1797501805000,"1.23000000000000001","2","1","1.23","3",1797501850000,"4",5,"2","3","0"]]`)
			}))
			defer server.Close()
			c := options.NewClient(binance.NewClient("", "", server.URL))
			got, err := c.Klines(context.Background(), options.KlinesParams{Symbol: "BTC-270123-126000-C", Interval: interval})
			if err != nil || len(got) != 1 || got[0].Open != "1.23000000000000001" {
				t.Fatalf("REST kline for %s = %+v, %v", interval, got, err)
			}
		})
	}
}
