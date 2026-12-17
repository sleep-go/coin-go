//go:build integration

package coinm_test

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance/coinm"
)

func TestCoinMDynamicMarketDemo(t *testing.T) {
	if os.Getenv("COIN_GO_COINM_DEMO_MARKET_WS") != "1" {
		t.Skip("set COIN_GO_COINM_DEMO_MARKET_WS=1 for public, credential-free Demo")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	m := coinm.MarketStreams{BaseURL: "wss://demo-dstream.binance.com"}
	s, err := m.OpenSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	const name = "btcusd_perp@markPrice@1s"
	check := func(want bool) {
		t.Helper()
		names, err := s.Subscriptions(ctx)
		if err != nil || slices.Contains(names, name) != want {
			t.Fatalf("subscriptions %v, want %q present=%v: %v", names, name, want, err)
		}
	}
	check(false)
	if err := s.Subscribe(ctx, name); err != nil {
		t.Fatal(err)
	}
	check(true)
	select {
	case e, ok := <-s.Events():
		if !ok {
			t.Fatalf("market stream ended: %v", s.Err())
		}
		var mark coinm.MarkPriceEvent
		if err := json.Unmarshal(e.Data, &mark); err != nil || e.Stream != name || mark.Symbol != "BTCUSD_PERP" || mark.MarkPrice == "" {
			t.Fatalf("invalid mark price event for %q: %v", e.Stream, err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := s.Unsubscribe(ctx, name); err != nil {
		t.Fatal(err)
	}
	check(false)
}
