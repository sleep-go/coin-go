package stream_test

import (
	"context"
	"github.com/sleep-go/coin-go/binance/futures/stream"
	"testing"
)

func TestMetadataStreams(t *testing.T) {
	assertStream(t, "/market/ws/!miniTicker@arr", `[{"s":"BTCUSDT","st":1,"v":"55.001"}]`, func(ctx context.Context, c stream.Client, h func([]stream.MiniTicker) error) error {
		return c.AllMiniTickers(ctx, h)
	}, func(e []stream.MiniTicker) {
		if e[0].BaseVolume != "55.001" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/defiusdt@compositeIndex", `{"s":"DEFIUSDT","C":"baseAsset","c":[{"b":"BAL","W":"0.01457800"}]}`, func(ctx context.Context, c stream.Client, h func(stream.CompositeIndex) error) error {
		return c.CompositeIndex(ctx, "DEFIUSDT", h)
	}, func(e stream.CompositeIndex) {
		if e.Components[0].WeightProportion != "0.01457800" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/!contractInfo", `{"s":"IOTAUSDT","bks":[{"bs":1,"bnc":5000,"mmr":0.01}]}`, func(ctx context.Context, c stream.Client, h func(stream.ContractInfo) error) error {
		return c.ContractInfo(ctx, h)
	}, func(e stream.ContractInfo) {
		if e.Brackets[0].MaintenanceRatio.String() != "0.01" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/!assetIndex@arr", `[{"s":"ADAUSD","i":"0.27564"}]`, func(ctx context.Context, c stream.Client, h func([]stream.AssetIndex) error) error {
		return c.AllAssetIndexes(ctx, h)
	}, func(e []stream.AssetIndex) {
		if e[0].IndexPrice != "0.27564" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/adausd@assetIndex", `{"s":"ADAUSD","i":"0.27564"}`, func(ctx context.Context, c stream.Client, h func(stream.AssetIndex) error) error {
		return c.AssetIndex(ctx, "ADAUSD", h)
	}, func(e stream.AssetIndex) {
		if e.IndexPrice != "0.27564" {
			t.Errorf("%+v", e)
		}
	})
	assertStream(t, "/market/ws/tradingSession", `{"e":"EquityUpdate","t":55,"T":57,"S":"OVERNIGHT"}`, func(ctx context.Context, c stream.Client, h func(stream.TradingSession) error) error {
		return c.TradingSession(ctx, h)
	}, func(e stream.TradingSession) {
		if e.Session != "OVERNIGHT" || e.EndTime != 57 {
			t.Errorf("%+v", e)
		}
	})
}
