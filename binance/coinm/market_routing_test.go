package coinm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance/internal/derivtest"
)

func TestCOINMAllTickersDoesNotDiscardUSDMSymbols(t *testing.T) {
	// The CM/UM integration notice states that all-market ticker snapshots
	// can include both markets, even when connected to dstream.
	derivtest.CheckStream(t, "/ws/!ticker@arr",
		`[{"e":"24hrTicker","s":"BTCUSDT","ps":"BTCUSDT","c":"65321.1200","st":1},{"e":"24hrTicker","s":"BTCUSD_PERP","ps":"BTCUSD","c":"65322.123456789012345000","st":2}]`,
		func(ctx context.Context, base string, handle func([]TickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllTickers(ctx, handle)
		},
		func(events []TickerEvent) bool {
			return len(events) == 2 &&
				events[0].Symbol == "BTCUSDT" && events[0].SymbolType == 1 &&
				events[1].Symbol == "BTCUSD_PERP" && events[1].SymbolType == 2 &&
				events[1].LastPrice == "65322.123456789012345000"
		})
}

func TestCOINMFixedCombinedRespectsStreamCount(t *testing.T) {
	// Exercise the client's documented 1,024-name limit without contacting
	// Binance. Reaching a real venue at that cap is not part of this test.
	names := make([]string, 1024)
	for i := range names {
		names[i] = fmt.Sprintf("fixture%04dusd_perp@bookTicker", i)
	}
	derivtest.CheckStream(t, "/stream?streams="+strings.Join(names, "/"),
		`{"stream":"fixture1023usd_perp@bookTicker","data":{"e":"bookTicker","s":"FIXTURE1023USD_PERP","u":9007199254740993}}`,
		func(ctx context.Context, base string, handle func(CombinedMarketEvent) error) error {
			return (MarketStreams{BaseURL: base}).Combined(ctx, names, handle)
		},
		func(event CombinedMarketEvent) bool {
			return event.Stream == names[len(names)-1] && strings.Contains(string(event.Data), `"u":9007199254740993`)
		})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid static subscription reached HTTP handshake")
		http.Error(w, "unexpected", http.StatusBadRequest)
	}))
	defer server.Close()
	streams := MarketStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	for _, invalid := range [][]string{
		nil,
		append(names, "fixture1024usd_perp@bookTicker"),
		{"btcusd_perp@bookTicker/ethusd_perp@bookTicker"},
		{"btcusd_perp@bookTicker&listenKey=fixture"},
	} {
		err := streams.Combined(context.Background(), invalid, func(CombinedMarketEvent) error {
			t.Error("invalid static subscription delivered an event")
			return nil
		})
		if err == nil || !strings.Contains(err.Error(), "stream name") {
			t.Errorf("accepted invalid stream list with %d names: %v", len(invalid), err)
		}
	}
}

func TestCOINMAllMarkPricesMixedMarkets(t *testing.T) {
	// Independent synthetic D.6 fixture: dstream can carry both markets.
	// Price and settlement estimates must not round-trip through float64.
	const snapshot = `[
		{"e":"markPriceUpdate","s":"BTCUSDT","st":1,"p":"65321.1200","i":"65320.8500","r":"-0.00001000","T":1810000000000},
		{"e":"markPriceUpdate","s":"BTCUSD_PERP","st":2,"p":"65322.123456789012345000","P":"65325.000000000000000001","r":"0.00001000","T":1810000000000}
	]`
	for _, tc := range []struct {
		path string
		fast bool
	}{
		{"/ws/!markPrice@arr", false},
		{"/ws/!markPrice@arr@1s", true},
	} {
		t.Run(tc.path, func(t *testing.T) {
			derivtest.CheckStream(t, tc.path, snapshot,
				func(ctx context.Context, base string, handle func([]MarkPriceEvent) error) error {
					return (MarketStreams{BaseURL: base}).AllMarkPrices(ctx, tc.fast, handle)
				},
				func(events []MarkPriceEvent) bool {
					return len(events) == 2 &&
						events[0].Symbol == "BTCUSDT" && events[0].SymbolType == 1 &&
						events[0].MarkPrice == "65321.1200" && events[0].IndexPrice == "65320.8500" &&
						events[0].FundingRate == "-0.00001000" && events[0].NextFundingTime == 1810000000000 &&
						events[1].Symbol == "BTCUSD_PERP" && events[1].SymbolType == 2 &&
						events[1].MarkPrice == "65322.123456789012345000" &&
						events[1].EstimatedSettlementPrice == "65325.000000000000000001"
				})
		})
	}
}
