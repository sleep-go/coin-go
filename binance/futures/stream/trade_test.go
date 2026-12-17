package stream_test

import (
	"context"
	"github.com/sleep-go/coin-go/binance/futures/stream"
	"testing"
)

func TestTradeAndCandleStreams(t *testing.T) {
	assertStream(t, "/market/ws/btcusdt@aggTrade", `{"e":"aggTrade","a":42,"p":"1.02","q":"17","nq":"16","m":true}`, func(ctx context.Context, c stream.Client, h func(stream.AggregateTrade) error) error {
		return c.AggTrade(ctx, "BTCUSDT", h)
	}, func(e stream.AggregateTrade) {
		if e.ID != 42 || e.NormalQuantity != "16" || !e.BuyerIsMaker {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/btcusdt@kline_1M", `{"e":"kline","k":{"i":"1M","x":true,"Q":"0.50000000001"}}`, func(ctx context.Context, c stream.Client, h func(stream.CandleEvent) error) error {
		return c.Kline(ctx, "BTCUSDT", "1M", h)
	}, func(e stream.CandleEvent) {
		if !e.Candle.Closed || e.Candle.Interval != "1M" || e.Candle.BuyQuoteVolume != "0.50000000001" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/btcusdt_perpetual@continuousKline_1m", `{"e":"continuous_kline","ps":"BTCUSDT","ct":"PERPETUAL","k":{"L":19}}`, func(ctx context.Context, c stream.Client, h func(stream.CandleEvent) error) error {
		return c.ContinuousKline(ctx, "BTCUSDT", "PERPETUAL", "1m", h)
	}, func(e stream.CandleEvent) {
		if e.Pair != "BTCUSDT" || e.Candle.LastID != 19 {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/!forceOrder@arr", `{"e":"forceOrder","o":{"s":"BTCUSDT","S":"SELL","ap":"9910"}}`, func(ctx context.Context, c stream.Client, h func(stream.Liquidation) error) error {
		return c.AllLiquidations(ctx, h)
	}, func(e stream.Liquidation) {
		if e.Order.AveragePrice != "9910" || e.Order.Side != "SELL" {
			t.Errorf("%+v", e)
		}
	})
}
