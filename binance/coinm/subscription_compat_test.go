package coinm_test

import (
	"testing"

	"github.com/sleep-go/coin-go/binance/coinm"
	usdstream "github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestPublicMarketEventTypesStayDistinct(t *testing.T) {
	product := func(event any) string {
		switch event.(type) {
		case coinm.CombinedMarketEvent:
			return "COIN-M"
		case usdstream.CombinedEvent:
			return "USD-M"
		}
		return ""
	}
	if product(coinm.CombinedMarketEvent{}) != "COIN-M" || product(usdstream.CombinedEvent{}) != "USD-M" {
		t.Fatal("public market event types must remain distinct")
	}
	var _ func(*coinm.SubscriptionSession) <-chan coinm.CombinedMarketEvent = (*coinm.SubscriptionSession).Events
	var _ func(*usdstream.SubscriptionSession) <-chan usdstream.CombinedEvent = (*usdstream.SubscriptionSession).Events
}
