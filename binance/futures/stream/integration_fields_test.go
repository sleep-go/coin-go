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
