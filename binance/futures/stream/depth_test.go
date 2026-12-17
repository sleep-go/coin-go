package stream_test

import (
	"context"
	"strings"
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
			if e.FirstUpdateID != 100 || e.FinalUpdateID != 123 || e.PreviousFinalUpdateID != 99 || e.Bids[0].Quantity != "0" || e.Asks[0].Price != "2" || e.Pair != "BTCUSDT" || e.SymbolType != 1 {
				t.Errorf("depth: %+v", e)
			}
		})
	}
	if err := (stream.Client{}).PartialDepth(context.Background(), "BTCUSDT", 1, stream.Depth100ms, func(stream.Depth) error { return nil }); err == nil {
		t.Fatal("invalid level accepted")
	}
}

func TestPartialDepthPreservesDocumentedPriceOnlyLevels(t *testing.T) {
	// The USD-M Partial Book Depth example documents price-only rows after
	// the CM integration. A missing quantity must not become a zero quantity.
	assertStream(t, "/public/ws/btcusdt@depth10@100ms",
		`{"e":"depthUpdate","s":"BTCUSDT","U":796,"u":878,"pu":794,"b":[["7403.8900000000000001"],["7403.8800000000000002","0"]],"a":[["7405.9600000000000003"]],"ps":"BTCUSDT","st":1}`,
		func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.PartialDepth(ctx, "BTCUSDT", 10, stream.Depth100ms, h)
		},
		func(e stream.Depth) {
			if e.Pair != "BTCUSDT" || e.SymbolType != 1 || e.FirstUpdateID != 796 || e.FinalUpdateID != 878 || e.PreviousFinalUpdateID != 794 {
				t.Fatalf("depth metadata changed: %+v", e)
			}
			if len(e.Bids) != 2 || e.Bids[0] != (stream.PriceLevel{Price: "7403.8900000000000001"}) ||
				e.Bids[1] != (stream.PriceLevel{Price: "7403.8800000000000002", Quantity: "0"}) ||
				len(e.Asks) != 1 || e.Asks[0] != (stream.PriceLevel{Price: "7405.9600000000000003"}) {
				t.Fatalf("price levels changed: %+v", e)
			}
		})
}

func TestDiffAndRPIDepthRequireQuantity(t *testing.T) {
	for _, tc := range []struct {
		path string
		call func(context.Context, stream.Client, func(stream.Depth) error) error
	}{
		{"/public/ws/btcusdt@depth@100ms", func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.DiffDepth(ctx, "BTCUSDT", stream.Depth100ms, h)
		}},
		{"/public/ws/btcusdt@rpiDepth@500ms", func(ctx context.Context, c stream.Client, h func(stream.Depth) error) error {
			return c.RPIDepth(ctx, "BTCUSDT", h)
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			err := runStreamFixture(t, tc.path, `{"e":"depthUpdate","s":"BTCUSDT","ps":"BTCUSDT","st":1,"b":[["0.0024"]]}`, tc.call, func(stream.Depth) error {
				t.Fatal("handler received a diff without quantity")
				return nil
			})
			if err == nil || !strings.Contains(err.Error(), "price level must contain price and quantity") {
				t.Fatalf("expected a price level decode error, got %v", err)
			}
		})
	}
}
