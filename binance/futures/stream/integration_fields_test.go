package stream_test

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestAllTickersPreservesPairInMixedFuturesBatch(t *testing.T) {
	// The CM/UM architecture notice documents st and ps on !ticker@arr.
	assertStream(t, "/market/ws/!ticker@arr", `[
	  {"e":"24hrTicker","s":"BTCUSDT","ps":"BTCUSDT","st":1,"c":"100.00000001"},
	  {"e":"24hrTicker","s":"BTCUSD_PERP","ps":"BTCUSD","st":2,"c":"100.00000002"}
	]`, func(ctx context.Context, c stream.Client, handle func([]stream.Ticker) error) error {
		return c.AllTickers(ctx, handle)
	}, func(batch []stream.Ticker) {
		if len(batch) != 2 || batch[0].Pair != "BTCUSDT" || batch[0].SymbolType != 1 ||
			batch[1].Pair != "BTCUSD" || batch[1].SymbolType != 2 || batch[1].LastPrice != "100.00000002" {
			t.Fatalf("unexpected combined market ticker payload: %+v", batch)
		}
	})
}

func TestContractInfoPreservesMergedMarketIdentity(t *testing.T) {
	// D.4 merges both markets on !contractInfo. The COIN-M Contract Info
	// schema includes ps; the USD-M example omits it. Each frame is one object.
	for _, tc := range []struct {
		symbol, pair, payload string
		symbolType            int
	}{
		{"BTCUSD_PERP", "BTCUSD", `{"e":"contractInfo","s":"BTCUSD_PERP","ps":"BTCUSD","ct":"PERPETUAL","st":2}`, 2},
		{"BTCUSDT", "", `{"e":"contractInfo","s":"BTCUSDT","ct":"PERPETUAL","st":1}`, 1},
	} {
		t.Run(tc.symbol, func(t *testing.T) {
			assertStream(t, "/market/ws/!contractInfo", tc.payload, func(ctx context.Context, c stream.Client, handle func(stream.ContractInfo) error) error {
				return c.ContractInfo(ctx, handle)
			}, func(event stream.ContractInfo) {
				if event.Symbol != tc.symbol || event.Pair != tc.pair || event.SymbolType != tc.symbolType {
					t.Fatalf("unexpected contract identity: %+v", event)
				}
			})
		})
	}
}
