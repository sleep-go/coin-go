package options

import (
	"context"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance/internal/derivtest"
)

func TestOptionsMarketStreams(t *testing.T) {
	const symbol = "BTC-270123-126000-C"
	const underlying = "BTCUSDT"
	t.Run("trade", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btc-270123-126000-c@optionTrade", `{"e":"trade","E":1762856064204,"T":1762856064203,"s":"BTC-270123-126000-C","t":4,"p":"1300.000","q":"0.1000","X":"MARKET","S":"BUY","m":false}`, func(ctx context.Context, base string, f func(TradeEvent) error) error {
			return (MarketStreams{BaseURL: base}).Trades(ctx, symbol, f)
		}, func(e TradeEvent) bool {
			return e.Symbol == symbol && e.Price == "1300.000" && e.Quantity == "0.1000" && e.TradeID == 4 && e.Side == "BUY"
		})
	})
	t.Run("bookTicker", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btc-270123-126000-c@bookTicker", `{"e":"bookTicker","u":2472,"s":"BTC-270123-126000-C","b":"5000.000","B":"0.2000","a":"5100.000","A":"0.1000","T":1763041762942,"E":1763041762942}`, func(ctx context.Context, base string, f func(BookTickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).BookTicker(ctx, symbol, f)
		}, func(e BookTickerEvent) bool {
			return e.Symbol == symbol && e.UpdateID == 2472 && e.BidPrice == "5000.000" && e.BidQuantity == "0.2000"
		})
	})
	t.Run("diff-depth", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btc-270123-126000-c@depth@100ms", `{"e":"depthUpdate","s":"BTC-270123-126000-C","U":465,"u":465,"pu":464,"b":[["1100.000","0.6000"]],"a":[["1300.000","0"]]}`, func(ctx context.Context, base string, f func(DepthEvent) error) error {
			return (MarketStreams{BaseURL: base}).Depth(ctx, symbol, 0, "100ms", f)
		}, func(e DepthEvent) bool {
			return e.Symbol == symbol && e.PreviousUpdateID == 464 && len(e.Bids) == 1 && len(e.Bids[0]) == 2 && e.Bids[0][1] == "0.6000" && e.Asks[0][1] == "0"
		})
	})
	t.Run("partial-depth", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btc-270123-126000-c@depth10@500ms", `{"e":"depthUpdate","s":"BTC-270123-126000-C","b":[["1100.000"]],"a":[["1300.000"]]}`, func(ctx context.Context, base string, f func(DepthEvent) error) error {
			return (MarketStreams{BaseURL: base}).Depth(ctx, symbol, 10, "500ms", f)
		}, func(e DepthEvent) bool {
			return e.Symbol == symbol && len(e.Bids) == 1 && len(e.Bids[0]) == 1 && e.Bids[0][0] == "1100.000"
		})
	})
	t.Run("ticker contract", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btc-270123-126000-c@optionTicker", `{"e":"24hrTicker","s":"BTC-270123-126000-C","p":"-0.050","P":"-5.00","w":"200.0000","c":"200.0000","Q":"1.0000","O":1764051060000,"C":1764080707933,"n":9}`, func(ctx context.Context, base string, f func(TickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).Ticker(ctx, symbol, "", f)
		}, func(e TickerEvent) bool {
			return e.Symbol == symbol && e.PriceChangePercent == "-5.00" && e.LastQuantity == "1.0000" && e.TradeCount == 9
		})
	})
	t.Run("ticker expiration", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/ws/btcusdt@optionTicker270123", `{"e":"24hrTicker","s":"BTC-270123-126000-C","p":"-0.050","P":"-5.00","w":"200.0000","c":"200.0000","Q":"1.0000","O":1764051060000,"C":1764080707933,"n":9}`, func(ctx context.Context, base string, f func(TickerEvent) error) error {
			return (MarketStreams{BaseURL: base}).Ticker(ctx, underlying, "270123", f)
		}, func(e TickerEvent) bool {
			return e.Symbol == symbol && e.PriceChangePercent == "-5.00" && e.LastQuantity == "1.0000" && e.TradeCount == 9
		})
	})
	t.Run("index prices", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/ws/!index@arr", `[{"e":"indexPrice","s":"BTCUSDT","p":"3224.51976744"}]`, func(ctx context.Context, base string, f func([]IndexPriceEvent) error) error {
			return (MarketStreams{BaseURL: base}).IndexPrices(ctx, f)
		}, func(e []IndexPriceEvent) bool {
			return len(e) == 1 && e[0].Symbol == underlying && e[0].IndexPrice == "3224.51976744"
		})
	})
	t.Run("mark prices", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/ws/btcusdt@optionMarkPrice", `[{"e":"markPrice","s":"BTC-270123-126000-C","mp":"770.543","i":"104334.60217391","d":"0.11111964","g":"0.00001245","a":"0.98161161","b":"-1.0","bo":"0.000","ao":"900.000","vo":"0.9408058"}]`, func(ctx context.Context, base string, f func([]MarkPriceEvent) error) error {
			return (MarketStreams{BaseURL: base}).MarkPrices(ctx, underlying, f)
		}, func(e []MarkPriceEvent) bool {
			return len(e) == 1 && e[0].Symbol == symbol && e[0].MarkPrice == "770.543" && e[0].IndexPrice == "104334.60217391" && e[0].Gamma == "0.00001245" && e[0].BidIV == "-1.0" && e[0].AskIV == "0.98161161"
		})
	})
	t.Run("kline", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/ws/btc-270123-126000-c@kline_1w", `{"e":"kline","s":"BTC-270123-126000-C","k":{"i":"1w","o":"1000","c":"1100","x":true}}`, func(ctx context.Context, base string, f func(KlineEvent) error) error {
			return (MarketStreams{BaseURL: base}).Klines(ctx, symbol, "1w", f)
		}, func(e KlineEvent) bool {
			return e.Symbol == symbol && e.Kline.Close == "1100" && e.Kline.Interval == "1w" && e.Kline.Closed
		})
	})
	t.Run("new symbols", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/ws/!optionSymbol", `{"e":"optionSymbol","s":"BTC-270123-126000-C","ps":"BTCUSDT","qa":"USDT","d":"CALL","sp":"126000","u":1,"cs":"TRADING"}`, func(ctx context.Context, base string, f func(NewSymbolEvent) error) error {
			return (MarketStreams{BaseURL: base}).NewSymbols(ctx, f)
		}, func(e NewSymbolEvent) bool {
			return e.Symbol == symbol && e.Side == "CALL" && e.Unit == "1" && e.ContractStatus == "TRADING"
		})
	})
	t.Run("open interest", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/ws/btcusdt@optionOpenInterest@270123", `[{"e":"openInterest","s":"BTC-270123-126000-C","o":"1580.87","h":"1912992.178168204"}]`, func(ctx context.Context, base string, f func([]OpenInterestEvent) error) error {
			return (MarketStreams{BaseURL: base}).OpenInterest(ctx, underlying, "270123", f)
		}, func(e []OpenInterestEvent) bool {
			return len(e) == 1 && e[0].Size == "1580.87" && e[0].Notional == "1912992.178168204"
		})
	})
	t.Run("combined public", func(t *testing.T) {
		derivtest.CheckStream(t, "/public/stream?streams=btc-270123-126000-c@optionTrade", `{"stream":"btc-270123-126000-c@optionTrade","data":{"p":"1300.000"}}`, func(ctx context.Context, base string, f func(CombinedMarketEvent) error) error {
			return (MarketStreams{BaseURL: base}).CombinedPublic(ctx, []string{"btc-270123-126000-c@optionTrade"}, f)
		}, func(e CombinedMarketEvent) bool {
			return e.Stream == "btc-270123-126000-c@optionTrade" && string(e.Data) == `{"p":"1300.000"}`
		})
	})
	t.Run("combined market", func(t *testing.T) {
		derivtest.CheckStream(t, "/market/stream?streams=btcusdt@optionMarkPrice/!optionSymbol", `{"stream":"btcusdt@optionMarkPrice","data":[{"mp":"770.543"}]}`, func(ctx context.Context, base string, f func(CombinedMarketEvent) error) error {
			return (MarketStreams{BaseURL: base}).CombinedMarket(ctx, []string{"btcusdt@optionMarkPrice", "!optionSymbol"}, f)
		}, func(e CombinedMarketEvent) bool {
			return e.Stream == "btcusdt@optionMarkPrice" && string(e.Data) == `[{"mp":"770.543"}]`
		})
	})
}

func TestOptionsInvalidStreamParameters(t *testing.T) {
	m := MarketStreams{BaseURL: "ws://local.invalid"}
	ctx := context.Background()
	for _, tc := range []struct {
		error error
		want  string
	}{
		{m.Ticker(ctx, "BTCUSDT", "270231", func(TickerEvent) error { return nil }), "expiration"},
		{m.OpenInterest(ctx, "BTCUSDT", "", func([]OpenInterestEvent) error { return nil }), "expiration"},
		{m.Depth(ctx, "BTC-270123-126000-C", 50, "100ms", func(DepthEvent) error { return nil }), "levels"},
		{m.Depth(ctx, "BTC-270123-126000-C", 0, "", func(DepthEvent) error { return nil }), "expected 100ms or 500ms"},
		{m.Klines(ctx, "BTC-270123-126000-C", "15s", func(KlineEvent) error { return nil }), "interval"},
		{m.Trades(ctx, "ABC/non", func(TradeEvent) error { return nil }), "symbol"},
	} {
		if tc.error == nil || !strings.Contains(tc.error.Error(), tc.want) {
			t.Errorf("error=%v, want %s", tc.error, tc.want)
		}
	}
}
