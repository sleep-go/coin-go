package coinm

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/internal/derivtest"
)

func TestCOINMMarketStreams(t *testing.T) {
	const symbol = "BTCUSD_PERP"
	const pair = "BTCUSD"
	t.Run("agg trade", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@aggTrade", `{"e":"aggTrade","s":"BTCUSD_PERP","a":424951,"p":"9643.50000000","q":"2","m":true,"st":2}`, func(ctx context.Context, base string, f func(AggTradeEvent) error) error {
			return (MarketStreams{BaseURL: base}).AggTrades(ctx, symbol, f)
		}, func(e AggTradeEvent) bool {
			return e.Symbol == symbol && e.AggregateTradeID == 424951 && e.Price == "9643.50000000" && e.BuyerIsMaker && e.SymbolType == 2
		})
	})
	t.Run("book ticker", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@bookTicker", `{"e":"bookTicker","E":1591268628166,"s":"BTCUSD_PERP","ps":"BTCUSD","b":"9548.1","B":"52","a":"9548.5","A":"11","u":17242169,"st":2}`, func(ctx context.Context, base string, f func(BookTickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).BookTicker(ctx, symbol, f)
		}, func(e BookTickerEvent) bool {
			return e.Pair == pair && e.BidPrice == "9548.1" && e.BidQuantity == "52" && e.AskPrice == "9548.5" && e.UpdateID == 17242169 && e.SymbolType == 2
		})
	})
	t.Run("diff-depth", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@depth@100ms", `{"e":"depthUpdate","s":"BTCUSD_PERP","ps":"BTCUSD","U":17285681,"u":17285702,"pu":17285675,"b":[["9517.6000","10"]],"a":[["9518.5","0"]],"st":2}`, func(ctx context.Context, base string, f func(DepthEvent) error) error {
			return (MarketStreams{BaseURL: base}).Depth(ctx, symbol, 0, "100ms", f)
		}, func(e DepthEvent) bool {
			return e.SymbolType == 2 && e.FirstUpdateID == 17285681 && e.FinalUpdateID == 17285702 && e.PreviousUpdateID == 17285675 && len(e.Bids) == 1 && len(e.Bids[0]) == 2 && e.Bids[0][0] == "9517.6000" && e.Asks[0][1] == "0"
		})
	})
	t.Run("partial-depth default", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@depth5", `{"e":"depthUpdate","s":"BTCUSD_PERP","ps":"BTCUSD","b":[["9523.0"]],"a":[["9524.6"]],"st":2}`, func(ctx context.Context, base string, f func(DepthEvent) error) error {
			return (MarketStreams{BaseURL: base}).Depth(ctx, symbol, 5, "", f)
		}, func(e DepthEvent) bool {
			return e.SymbolType == 2 && len(e.Bids) == 1 && len(e.Bids[0]) == 1 && e.Bids[0][0] == "9523.0"
		})
	})
	t.Run("ticker", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@ticker", `{"e":"24hrTicker","s":"BTCUSD_PERP","ps":"BTCUSD","p":"-43.4","P":"-0.452","c":"9548.5","n":103272,"st":2}`, func(ctx context.Context, base string, f func(TickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).Ticker(ctx, symbol, f)
		}, func(e TickerEvent) bool {
			return e.Symbol == symbol && e.Pair == pair && e.PriceChangePercent == "-0.452" && e.TradeCount == 103272
		})
	})
	t.Run("mini ticker", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@miniTicker", `{"e":"24hrMiniTicker","s":"BTCUSD_PERP","ps":"BTCUSD","c":"9561.7","q":"33264343847.22378500","st":2}`, func(ctx context.Context, base string, f func(MiniTickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).MiniTicker(ctx, symbol, f)
		}, func(e MiniTickerEvent) bool { return e.Close == "9561.7" && e.QuoteVolume == "33264343847.22378500" })
	})
	t.Run("mark price", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@markPrice", `{"e":"markPriceUpdate","s":"BTCUSD_PERP","p":"10934.62615417","P":"10962.17178236","i":"10933.62615417","r":"0.001","T":1923099,"st":2}`, func(ctx context.Context, base string, f func(MarkPriceEvent) error) error {
			return (MarketStreams{BaseURL: base}).MarkPrice(ctx, symbol, false, f)
		}, func(e MarkPriceEvent) bool {
			return e.MarkPrice == "10934.62615417" && e.FundingRate == "0.001" && e.SymbolType == 2
		})
	})
	t.Run("pair mark prices", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd@markPrice@1s", `[{"e":"markPriceUpdate","s":"BTCUSD_PERP","p":"10934.62615417","P":"10962.17178236","i":"10933.62615417","r":"0.001","T":1923099,"st":2}]`, func(ctx context.Context, base string, f func([]MarkPriceEvent) error) error {
			return (MarketStreams{BaseURL: base}).PairMarkPrices(ctx, pair, true, f)
		}, func(e []MarkPriceEvent) bool {
			return len(e) == 1 && func(e MarkPriceEvent) bool {
				return e.MarkPrice == "10934.62615417" && e.FundingRate == "0.001" && e.SymbolType == 2
			}(e[0])
		})
	})
	t.Run("all mark prices", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!markPrice@arr@1s", `[{"e":"markPriceUpdate","s":"BTCUSD_PERP","p":"10934.62615417","P":"10962.17178236","i":"10933.62615417","r":"0.001","T":1923099,"st":2}]`, func(ctx context.Context, base string, f func([]MarkPriceEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllMarkPrices(ctx, true, f)
		}, func(e []MarkPriceEvent) bool {
			return len(e) == 1 && func(e MarkPriceEvent) bool {
				return e.MarkPrice == "10934.62615417" && e.FundingRate == "0.001" && e.SymbolType == 2
			}(e[0])
		})
	})
	for _, tc := range []struct {
		name, event, data string
		fast              bool
	}{
		{"index price current", "IndexUpdate", `{"e":"IndexUpdate","E":1797480000001,"s":"BTCUSD","p":"9636.578600000000000001"}`, false},
		{"index price legacy field and fast argument", "indexPriceUpdate", `{"e":"indexPriceUpdate","E":1797480000001,"i":"BTCUSD","p":"9636.578600000000000001"}`, true},
		{"index price current field wins", "indexPriceUpdate", `{"e":"indexPriceUpdate","E":1797480000001,"i":"ETHUSD","s":"BTCUSD","p":"9636.578600000000000001"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			derivtest.CheckStream(t, "/ws/btcusd@indexPrice", tc.data, func(ctx context.Context, base string, f func(IndexPriceEvent) error) error {
				return (MarketStreams{BaseURL: base}).IndexPrice(ctx, pair, tc.fast, f)
			}, func(e IndexPriceEvent) bool {
				return e.Event == tc.event && e.EventTime == 1797480000001 && e.Pair == pair && e.IndexPrice == "9636.578600000000000001"
			})
		})
	}
	t.Run("all book tickers", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!bookTicker", `{"e":"bookTicker","E":1591268628166,"s":"BTCUSD_PERP","ps":"BTCUSD","b":"9548.1","B":"52","a":"9548.5","A":"11","u":17242169,"st":2}`, func(ctx context.Context, base string, f func(BookTickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllBookTickers(ctx, f)
		}, func(e BookTickerEvent) bool {
			return e.Pair == pair && e.BidPrice == "9548.1" && e.BidQuantity == "52" && e.AskPrice == "9548.5" && e.UpdateID == 17242169 && e.SymbolType == 2
		})
	})
	t.Run("all tickers", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!ticker@arr", `[{"e":"24hrTicker","s":"BTCUSD_PERP","ps":"BTCUSD","p":"-43.4","P":"-0.452","c":"9548.5","n":103272,"st":2}]`, func(ctx context.Context, base string, f func([]TickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllTickers(ctx, f)
		}, func(e []TickerEvent) bool {
			return len(e) == 1 && func(e TickerEvent) bool {
				return e.Symbol == symbol && e.Pair == pair && e.PriceChangePercent == "-0.452" && e.TradeCount == 103272
			}(e[0])
		})
	})
	t.Run("all mini tickers", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!miniTicker@arr", `[{"e":"24hrMiniTicker","s":"BTCUSD_PERP","ps":"BTCUSD","c":"9561.7","q":"33264343847.22378500","st":2}]`, func(ctx context.Context, base string, f func([]MiniTickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllMiniTickers(ctx, f)
		}, func(e []MiniTickerEvent) bool {
			return len(e) == 1 && func(e MiniTickerEvent) bool { return e.Close == "9561.7" && e.QuoteVolume == "33264343847.22378500" }(e[0])
		})
	})
	t.Run("liquidations", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@forceOrder", `{"e":"forceOrder","E":1591154240950,"o":{"s":"BTCUSD_PERP","ps":"BTCUSD","S":"SELL","o":"LIMIT","q":"1","p":"9425.5","ap":"9496.5","z":"1","T":1591154240949},"st":2}`, func(ctx context.Context, base string, f func(LiquidationEvent) error) error {
			return (MarketStreams{BaseURL: base}).Liquidations(ctx, symbol, f)
		}, func(e LiquidationEvent) bool {
			return e.Order.AveragePrice == "9496.5" && e.Order.Symbol == symbol && e.Order.TradeTime == 1591154240949 && e.SymbolType == 2
		})
	})
	t.Run("all liquidations", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!forceOrder@arr", `{"e":"forceOrder","E":1591154240950,"o":{"s":"BTCUSD_PERP","ps":"BTCUSD","S":"SELL","o":"LIMIT","q":"1","p":"9425.5","ap":"9496.5","z":"1","T":1591154240949},"st":2}`, func(ctx context.Context, base string, f func(LiquidationEvent) error) error {
			return (MarketStreams{BaseURL: base}).AllLiquidations(ctx, f)
		}, func(e LiquidationEvent) bool {
			return e.Order.AveragePrice == "9496.5" && e.Order.Symbol == symbol && e.Order.TradeTime == 1591154240949 && e.SymbolType == 2
		})
	})
	t.Run("contract info", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/!contractInfo", `{"e":"contractInfo","s":"BTCUSD_PERP","ps":"BTCUSD","bks":[{"bs":1,"bnf":0,"bnc":500000,"mmr":0.006500,"mi":51,"ma":75}],"st":2}`, func(ctx context.Context, base string, f func(ContractInfoEvent) error) error {
			return (MarketStreams{BaseURL: base}).ContractInfo(ctx, f)
		}, func(e ContractInfoEvent) bool {
			return e.Symbol == symbol && e.SymbolType == 2 && len(e.Brackets) == 1 && e.Brackets[0].MaintenanceMarginRate == "0.006500"
		})
	})
	t.Run("kline", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@kline_1M", `{"e":"kline","s":"BTCUSD_PERP","k":{"o":"9638.9","c":"9639.8","i":"1M","x":true,"L":606430}}`, func(ctx context.Context, base string, f func(KlineEvent) error) error {
			return (MarketStreams{BaseURL: base}).Klines(ctx, symbol, "1M", f)
		}, func(e KlineEvent) bool {
			return e.Kline.Close == "9639.8" && e.Kline.Closed && e.Kline.LastTradeID == 606430 && e.Kline.Interval == "1M"
		})
	})
	t.Run("index kline", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd@indexPriceKline_1M", `{"e":"kline","s":"BTCUSD_PERP","k":{"o":"9638.9","c":"9639.8","i":"1M","x":true,"L":606430}}`, func(ctx context.Context, base string, f func(KlineEvent) error) error {
			return (MarketStreams{BaseURL: base}).IndexPriceKlines(ctx, pair, "1M", f)
		}, func(e KlineEvent) bool {
			return e.Kline.Close == "9639.8" && e.Kline.Closed && e.Kline.LastTradeID == 606430 && e.Kline.Interval == "1M"
		})
	})
	t.Run("mark kline", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_perp@markPriceKline_1M", `{"e":"kline","s":"BTCUSD_PERP","k":{"o":"9638.9","c":"9639.8","i":"1M","x":true,"L":606430}}`, func(ctx context.Context, base string, f func(KlineEvent) error) error {
			return (MarketStreams{BaseURL: base}).MarkPriceKlines(ctx, symbol, "1M", f)
		}, func(e KlineEvent) bool {
			return e.Kline.Close == "9639.8" && e.Kline.Closed && e.Kline.LastTradeID == 606430 && e.Kline.Interval == "1M"
		})
	})
	t.Run("continuous", func(t *testing.T) {
		derivtest.CheckStream(t, "/ws/btcusd_next_quarter@continuousKline_1M", `{"e":"kline","s":"BTCUSD_PERP","k":{"o":"9638.9","c":"9639.8","i":"1M","x":true,"L":606430}}`, func(ctx context.Context, base string, f func(KlineEvent) error) error {
			return (MarketStreams{BaseURL: base}).ContinuousKlines(ctx, pair, "NEXT_QUARTER", "1M", f)
		}, func(e KlineEvent) bool {
			return e.Kline.Close == "9639.8" && e.Kline.Closed && e.Kline.LastTradeID == 606430 && e.Kline.Interval == "1M"
		})
	})
	t.Run("combined", func(t *testing.T) {
		derivtest.CheckStream(t, "/stream?streams=btcusd_perp@markPrice/!bookTicker", `{"stream":"btcusd_perp@markPrice","data":{"p":"17.50"}}`, func(ctx context.Context, base string, f func(CombinedMarketEvent) error) error {
			return (MarketStreams{BaseURL: base}).Combined(ctx, []string{"btcusd_perp@markPrice", "!bookTicker"}, f)
		}, func(e CombinedMarketEvent) bool {
			return e.Stream == "btcusd_perp@markPrice" && string(e.Data) == `{"p":"17.50"}`
		})
	})
}
