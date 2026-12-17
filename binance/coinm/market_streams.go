package coinm

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// DefaultMarketStreamURL is Binance's native COIN-M JSON market-stream base URL.
const DefaultMarketStreamURL = "wss://dstream.binance.com"

// MarketStreams opens independent public JSON feeds. The zero value uses
// DefaultMarketStreamURL; set BaseURL to use a different WebSocket host.
// Each call blocks for one connection (at most 24 hours), until a normal
// exchange close, cancellation, or an error. A handler runs synchronously
// in wire order and may return an error to stop. It should not block.
// MarketStreams does not reconnect, resubscribe, or reconstruct order books.
type MarketStreams struct{ BaseURL string }

func (m MarketStreams) baseURL() string {
	if m.BaseURL == "" {
		return DefaultMarketStreamURL
	}
	return m.BaseURL
}

// CombinedMarketEvent preserves the source stream name and event JSON.
type CombinedMarketEvent struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

// Combined receives all named streams through one connection. Names must use
// Binance wire casing (lowercase symbols, case-sensitive channel names).
func (m MarketStreams) Combined(ctx context.Context, names []string, onEvent func(CombinedMarketEvent) error) error {
	return derivws.Combined(ctx, m.baseURL(), names, 1024, onEvent)
}

func coinFeed[T any](ctx context.Context, m MarketStreams, symbol, suffix string, onEvent func(T) error) error {
	name, err := derivws.Symbol(symbol)
	if err != nil {
		return err
	}
	return derivws.Raw(ctx, m.baseURL(), name+suffix, onEvent)
}

// AggTradeEvent is the typed Binance WebSocket payload.
type AggTradeEvent struct {
	Event            string `json:"e"`
	EventTime        int64  `json:"E"`
	Symbol           string `json:"s"`
	AggregateTradeID int64  `json:"a"`
	Price            string `json:"p"`
	Quantity         string `json:"q"`
	FirstTradeID     int64  `json:"f"`
	LastTradeID      int64  `json:"l"`
	TradeTime        int64  `json:"T"`
	BuyerIsMaker     bool   `json:"m"`
	SymbolType       int64  `json:"st"`
}

// BookTickerEvent is the typed Binance WebSocket payload.
type BookTickerEvent struct {
	Event           string `json:"e"`
	EventTime       int64  `json:"E"`
	Symbol          string `json:"s"`
	UpdateID        int64  `json:"u"`
	BidPrice        string `json:"b"`
	BidQuantity     string `json:"B"`
	AskPrice        string `json:"a"`
	AskQuantity     string `json:"A"`
	TransactionTime int64  `json:"T"`
	Pair            string `json:"ps"`
	SymbolType      int64  `json:"st"`
}

// DepthEvent is the typed Binance WebSocket payload.
type DepthEvent struct {
	Event            string     `json:"e"`
	EventTime        int64      `json:"E"`
	Symbol           string     `json:"s"`
	TransactionTime  int64      `json:"T"`
	FirstUpdateID    int64      `json:"U"`
	FinalUpdateID    int64      `json:"u"`
	PreviousUpdateID int64      `json:"pu"`
	Bids             [][]string `json:"b"`
	Asks             [][]string `json:"a"`
	Pair             string     `json:"ps"`
	SymbolType       int64      `json:"st"`
}

// TickerEvent is the typed Binance WebSocket payload.
type TickerEvent struct {
	Event                string `json:"e"`
	EventTime            int64  `json:"E"`
	Symbol               string `json:"s"`
	PriceChange          string `json:"p"`
	PriceChangePercent   string `json:"P"`
	WeightedAveragePrice string `json:"w"`
	LastPrice            string `json:"c"`
	LastQuantity         string `json:"Q"`
	Open                 string `json:"o"`
	High                 string `json:"h"`
	Low                  string `json:"l"`
	Volume               string `json:"v"`
	QuoteVolume          string `json:"q"`
	OpenTime             int64  `json:"O"`
	CloseTime            int64  `json:"C"`
	FirstTradeID         int64  `json:"F"`
	LastTradeID          int64  `json:"L"`
	TradeCount           int64  `json:"n"`
	Pair                 string `json:"ps"`
	SymbolType           int64  `json:"st"`
}

// MiniTickerEvent is the typed Binance WebSocket payload.
type MiniTickerEvent struct {
	Event       string `json:"e"`
	EventTime   int64  `json:"E"`
	Symbol      string `json:"s"`
	Pair        string `json:"ps"`
	Close       string `json:"c"`
	Open        string `json:"o"`
	High        string `json:"h"`
	Low         string `json:"l"`
	Volume      string `json:"v"`
	QuoteVolume string `json:"q"`
	SymbolType  int64  `json:"st"`
}

// MarkPriceEvent is the typed Binance WebSocket payload.
type MarkPriceEvent struct {
	Event                    string `json:"e"`
	EventTime                int64  `json:"E"`
	Symbol                   string `json:"s"`
	MarkPrice                string `json:"p"`
	EstimatedSettlementPrice string `json:"P"`
	IndexPrice               string `json:"i"`
	FundingRate              string `json:"r"`
	NextFundingTime          int64  `json:"T"`
	SymbolType               int64  `json:"st"`
}

// IndexPriceEvent is a Binance COIN-M index price update.
type IndexPriceEvent struct {
	Event      string `json:"e"`
	EventTime  int64  `json:"E"`
	Pair       string `json:"s"`
	IndexPrice string `json:"p"`
}

// UnmarshalJSON reads the current pair field s and falls back to i for
// messages recorded before the 2026-06-30 COIN-M migration.
func (e *IndexPriceEvent) UnmarshalJSON(data []byte) error {
	type event IndexPriceEvent
	var wire struct {
		event
		LegacyPair string `json:"i"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	if wire.Pair == "" {
		wire.Pair = wire.LegacyPair
	}
	*e = IndexPriceEvent(wire.event)
	return nil
}

// LiquidationOrder is the typed Binance WebSocket payload.
type LiquidationOrder struct {
	Symbol             string `json:"s"`
	Pair               string `json:"ps"`
	Side               string `json:"S"`
	OrderType          string `json:"o"`
	TimeInForce        string `json:"f"`
	Quantity           string `json:"q"`
	Price              string `json:"p"`
	AveragePrice       string `json:"ap"`
	Status             string `json:"X"`
	LastFilledQuantity string `json:"l"`
	FilledQuantity     string `json:"z"`
	TradeTime          int64  `json:"T"`
}

// ContractBracket is the typed Binance WebSocket payload.
type ContractBracket struct {
	Bracket               int64       `json:"bs"`
	NotionalFloor         json.Number `json:"bnf"`
	NotionalCeiling       json.Number `json:"bnc"`
	MaintenanceMarginRate json.Number `json:"mmr"`
	Cumulative            json.Number `json:"cf"`
	MinLeverage           int64       `json:"mi"`
	MaxLeverage           int64       `json:"ma"`
}

// Kline is the nested market candlestick payload.
type Kline = derivws.Kline

// KlineEvent reports an in-progress or closed candle.
type KlineEvent = derivws.KlineEvent

// LiquidationEvent is a market liquidation snapshot.
type LiquidationEvent struct {
	Event      string           `json:"e"`
	EventTime  int64            `json:"E"`
	Pair       string           `json:"ps"` // Event-level pair, documented for USD-M all-market updates.
	SymbolType int64            `json:"st"`
	Order      LiquidationOrder `json:"o"`
}

// ContractInfoEvent notifies callers of new symbols, contract settlement,
// and (when Brackets is present) updated leverage brackets.
type ContractInfoEvent struct {
	Event        string            `json:"e"`
	EventTime    int64             `json:"E"`
	Symbol       string            `json:"s"`
	Pair         string            `json:"ps"`
	ContractType string            `json:"ct"`
	DeliveryTime int64             `json:"dt"`
	OnboardTime  int64             `json:"ot"`
	Status       string            `json:"cs"`
	SymbolType   int64             `json:"st"`
	Brackets     []ContractBracket `json:"bks"`
}

func depthSuffix(level int, speed string) (string, error) {
	suffix := "@depth"
	switch level {
	case 0:
	case 5, 10, 20:
		suffix += strconv.Itoa(level)
	default:
		return "", errors.New("binance COIN-M depth: expected 0, 5, 10 or 20 levels")
	}
	switch speed {
	case "":
		return suffix, nil
	case "100ms", "500ms":
		return suffix + "@" + speed, nil
	default:
		return "", errors.New("binance COIN-M depth: expected 100ms, 500ms, or empty for default 250ms")
	}
}

// Depth receives incremental depth (level=0) or a top 5/10/20 feed.
// The default update speed is 250ms. Each price level is [price, quantity]
// when both values are present; the partial-depth documentation also shows
// price-only rows, so callers should check the row length.
func (m MarketStreams) Depth(ctx context.Context, symbol string, level int, speed string, onEvent func(DepthEvent) error) error {
	suffix, err := depthSuffix(level, speed)
	if err != nil {
		return err
	}
	return coinFeed(ctx, m, symbol, suffix, onEvent)
}

func coinSpeed(suffix string, fast bool) string {
	if fast {
		return suffix + "@1s"
	}
	return suffix
}

// AggTrades receives symbol data on Binance's @aggTrade channel.
func (m MarketStreams) AggTrades(ctx context.Context, symbol string, onEvent func(AggTradeEvent) error) error {
	return coinFeed(ctx, m, symbol, "@aggTrade", onEvent)
}

// BookTicker receives symbol data on Binance's @bookTicker channel.
func (m MarketStreams) BookTicker(ctx context.Context, symbol string, onEvent func(BookTickerEvent) error) error {
	return coinFeed(ctx, m, symbol, "@bookTicker", onEvent)
}

// Ticker receives symbol data on Binance's @ticker channel.
func (m MarketStreams) Ticker(ctx context.Context, symbol string, onEvent func(TickerEvent) error) error {
	return coinFeed(ctx, m, symbol, "@ticker", onEvent)
}

// MiniTicker receives symbol data on Binance's @miniTicker channel.
func (m MarketStreams) MiniTicker(ctx context.Context, symbol string, onEvent func(MiniTickerEvent) error) error {
	return coinFeed(ctx, m, symbol, "@miniTicker", onEvent)
}

// Liquidations receives symbol data on Binance's @forceOrder channel.
func (m MarketStreams) Liquidations(ctx context.Context, symbol string, onEvent func(LiquidationEvent) error) error {
	return coinFeed(ctx, m, symbol, "@forceOrder", onEvent)
}

// MarkPrice receives symbol data on Binance's @markPrice channel. Set fast for the one-second feed.
func (m MarketStreams) MarkPrice(ctx context.Context, symbol string, fast bool, onEvent func(MarkPriceEvent) error) error {
	return coinFeed(ctx, m, symbol, coinSpeed("@markPrice", fast), onEvent)
}

// PairMarkPrices receives pair data on Binance's @markPrice channel. Set fast for the one-second feed.
func (m MarketStreams) PairMarkPrices(ctx context.Context, pair string, fast bool, onEvent func([]MarkPriceEvent) error) error {
	return coinFeed(ctx, m, pair, coinSpeed("@markPrice", fast), onEvent)
}

// IndexPrice receives one-second updates on the pair's @indexPrice channel.
// The fast argument is retained for compatibility and ignored: Binance retired
// the separate @1s index-price channel. This does not affect mark-price streams.
func (m MarketStreams) IndexPrice(ctx context.Context, pair string, fast bool, onEvent func(IndexPriceEvent) error) error {
	return coinFeed(ctx, m, pair, "@indexPrice", onEvent)
}

// AllBookTickers receives the !bookTicker channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) AllBookTickers(ctx context.Context, onEvent func(BookTickerEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), "!bookTicker", onEvent)
}

// AllTickers receives the !ticker@arr channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) AllTickers(ctx context.Context, onEvent func([]TickerEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), "!ticker@arr", onEvent)
}

// AllMiniTickers receives the !miniTicker@arr channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) AllMiniTickers(ctx context.Context, onEvent func([]MiniTickerEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), "!miniTicker@arr", onEvent)
}

// AllLiquidations receives the !forceOrder@arr channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) AllLiquidations(ctx context.Context, onEvent func(LiquidationEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), "!forceOrder@arr", onEvent)
}

// ContractInfo receives the !contractInfo channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) ContractInfo(ctx context.Context, onEvent func(ContractInfoEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), "!contractInfo", onEvent)
}

// AllMarkPrices receives the !markPrice@arr channel, which may include both USD-M and COIN-M symbols.
func (m MarketStreams) AllMarkPrices(ctx context.Context, fast bool, onEvent func([]MarkPriceEvent) error) error {
	return derivws.Raw(ctx, m.baseURL(), coinSpeed("!markPrice@arr", fast), onEvent)
}

func coinKline(ctx context.Context, m MarketStreams, symbol, kind, interval string, onEvent func(KlineEvent) error) error {
	if !derivws.ValidInterval(interval) {
		return errors.New("binance COIN-M kline: unsupported interval")
	}
	return coinFeed(ctx, m, symbol, kind+interval, onEvent)
}

// Klines receives updates to the symbol's current candle.
func (m MarketStreams) Klines(ctx context.Context, symbol, interval string, onEvent func(KlineEvent) error) error {
	return coinKline(ctx, m, symbol, "@kline_", interval, onEvent)
}

// IndexPriceKlines receives updates to the pair's current candle.
func (m MarketStreams) IndexPriceKlines(ctx context.Context, pair, interval string, onEvent func(KlineEvent) error) error {
	return coinKline(ctx, m, pair, "@indexPriceKline_", interval, onEvent)
}

// MarkPriceKlines receives updates to the symbol's current candle.
func (m MarketStreams) MarkPriceKlines(ctx context.Context, symbol, interval string, onEvent func(KlineEvent) error) error {
	return coinKline(ctx, m, symbol, "@markPriceKline_", interval, onEvent)
}

// ContinuousKlines receives updates for the pair's continuous contract.
func (m MarketStreams) ContinuousKlines(ctx context.Context, pair, contractType, interval string, onEvent func(KlineEvent) error) error {
	switch strings.ToUpper(contractType) {
	case "PERPETUAL", "CURRENT_QUARTER", "NEXT_QUARTER":
	default:
		return errors.New("binance COIN-M continuous kline: unsupported contract type")
	}
	if _, err := derivws.Symbol(pair); err != nil {
		return err
	}
	return coinKline(ctx, m, pair+"_"+contractType, "@continuousKline_", interval, onEvent)
}
