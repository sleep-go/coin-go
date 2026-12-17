package stream_test

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestDepthStreams(t *testing.T) {
	type depth func(context.Context, stream.Client, func(stream.Depth) error) error
	for _, tc := range []struct {
		path string
		call depth
	}{
		{"/public/ws/btcusdt@depth@100ms", func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.DiffDepth(ctx, "BTCUSDT", stream.Depth100ms, h)
		}},
		{"/public/ws/ethusdt@depth20@500ms", func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.PartialDepth(ctx, "ETHUSDT", 20, stream.Depth500ms, h)
		}},
		{"/public/ws/btcusdt@rpiDepth@500ms", func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.RPIDepth(ctx, "BTCUSDT", h)
		}},
	} {
		assertStream(t, tc.path, `{"e":"depthUpdate","U":100,"u":123,"pu":99,"b":[["1.001","0"]],"a":[["2","3.555"]],"ps":"BTCUSDT","st":1}`, tc.call, func(e stream.Depth) {
			if e.FirstUpdateID != 100 || e.FinalUpdateID != 123 || e.PreviousFinalUpdateID != 99 || e.Bids[0].Quantity != "0" || e.Asks[0].Price != "2" {
				t.Errorf("depth: %+v", e)
			}
		})
	}
	if err := (stream.Client{}).PartialDepth(context.Background(), "BTCUSDT", 1, stream.Depth100ms, func(stream.Depth) error { return nil }); err == nil {
		t.Fatal("invalid level accepted")
	}
}
