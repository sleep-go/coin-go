package options

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// DefaultMarketStreamURL is the Binance Options JSON market-stream host.
const DefaultMarketStreamURL = "wss://fstream.binance.com"

// MarketStreams opens independent public Options JSON feeds. The zero value
// uses DefaultMarketStreamURL. Provide BaseURL without the /public or /market
// suffix to override the host; the selected feed determines its route.
// Each call blocks for one connection (at most 24 hours), until a normal
// exchange close, cancellation, or an error. A handler runs synchronously
// in wire order and may return an error to stop. It should not block.
// MarketStreams does not reconnect, resubscribe, or reconstruct order books.
type MarketStreams struct{ BaseURL string }

func (m MarketStreams) baseURL(route string) string {
	base := m.BaseURL
	if base == "" {
		base = DefaultMarketStreamURL
	}
	return strings.TrimRight(base, "/") + route
}

// CombinedMarketEvent preserves the source stream name and event JSON.
type CombinedMarketEvent struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

// CombinedPublic receives named public-route streams through one connection.
// Use Binance wire casing (lowercase symbols, case-sensitive channel names).
func (m MarketStreams) CombinedPublic(ctx context.Context, names []string, onEvent func(CombinedMarketEvent) error) error {
	return derivws.Combined(ctx, m.baseURL("/public"), names, 200, onEvent)
}

// CombinedMarket receives named market-route streams through one connection.
// Use Binance wire casing (lowercase symbols, case-sensitive channel names).
func (m MarketStreams) CombinedMarket(ctx context.Context, names []string, onEvent func(CombinedMarketEvent) error) error {
	return derivws.Combined(ctx, m.baseURL("/market"), names, 200, onEvent)
}

func optFeed[T any](ctx context.Context, m MarketStreams, route, symbol, suffix string, onEvent func(T) error) error {
	name, err := derivws.Symbol(symbol)
	if err != nil {
		return err
	}
	return derivws.Raw(ctx, m.baseURL(route), name+suffix, onEvent)
}

// TradeEvent is the typed Binance Options WebSocket payload.
type TradeEvent struct {
	Event        string `json:"e"`
	EventTime    int64  `json:"E"`
	Symbol       string `json:"s"`
	TradeTime    int64  `json:"T"`
	TradeID      int64  `json:"t"`
	Price        string `json:"p"`
	Quantity     string `json:"q"`
	OrderType    string `json:"X"`
	Side         string `json:"S"`
	BuyerIsMaker bool   `json:"m"`
}

// BookTickerEvent is the typed Binance Options WebSocket payload.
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
}

// DepthEvent is the typed Binance Options WebSocket payload.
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
}

// TickerEvent is the typed Binance Options WebSocket payload.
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
}

// IndexPriceEvent is the typed Binance Options WebSocket payload.
type IndexPriceEvent struct {
	Event      string `json:"e"`
	EventTime  int64  `json:"E"`
	Symbol     string `json:"s"`
	IndexPrice string `json:"p"`
}

// MarkPriceEvent is the typed Binance Options WebSocket payload.
type MarkPriceEvent struct {
	Event            string `json:"e"`
	EventTime        int64  `json:"E"`
	Symbol           string `json:"s"`
	MarkPrice        string `json:"mp"`
	IndexPrice       string `json:"i"`
	SettlementPrice  string `json:"P"`
	BestBidPrice     string `json:"bo"`
	BestAskPrice     string `json:"ao"`
	BestBidQuantity  string `json:"bq"`
	BestAskQuantity  string `json:"aq"`
	BidIV            string `json:"b"`
	AskIV            string `json:"a"`
	HighPriceLimit   string `json:"hl"`
	LowPriceLimit    string `json:"ll"`
	MarkIV           string `json:"vo"`
	RiskFreeInterest string `json:"rf"`
	Delta            string `json:"d"`
	Theta            string `json:"t"`
	Gamma            string `json:"g"`
	Vega             string `json:"v"`
}

// NewSymbolEvent is the typed Binance Options WebSocket payload.
type NewSymbolEvent struct {
	Event          string      `json:"e"`
	EventTime      int64       `json:"E"`
	Symbol         string      `json:"s"`
	Underlying     string      `json:"ps"`
	QuoteAsset     string      `json:"qa"`
	Side           string      `json:"d"`
	StrikePrice    string      `json:"sp"`
	DeliveryTime   int64       `json:"dt"`
	Unit           json.Number `json:"u"`
	OnboardTime    int64       `json:"ot"`
	ContractStatus string      `json:"cs"`
}

// OpenInterestEvent is the typed Binance Options WebSocket payload.
type OpenInterestEvent struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	Symbol    string `json:"s"`
	Size      string `json:"o"`
	Notional  string `json:"h"`
}

// Kline is the nested market candlestick payload.
type Kline = derivws.Kline

// KlineEvent reports an in-progress or closed candle.
type KlineEvent = derivws.KlineEvent

// Depth receives incremental depth (level=0) or a top 5/10/20 feed.
// Supported speeds are 100ms and 500ms. Each price level is [price, quantity]
// when both values are present; the partial-depth documentation also shows
// price-only rows, so callers should check the row length.
func (m MarketStreams) Depth(ctx context.Context, symbol string, level int, speed string, onEvent func(DepthEvent) error) error {
	suffix := "@depth"
	switch level {
	case 0:
	case 5, 10, 20:
		suffix += strconv.Itoa(level)
	default:
		return errors.New("binance Options depth: expected 0, 5, 10 or 20 levels")
	}
	if speed != "100ms" && speed != "500ms" {
		return errors.New("binance Options depth: expected 100ms or 500ms")
	}
	return optFeed(ctx, m, "/public", symbol, suffix+"@"+speed, onEvent)
}

func validExpiry(expiry string) bool {
	_, err := time.Parse("060102", expiry)
	return err == nil
}

// Ticker receives statistics for an option symbol (empty expiry) or an
// underlying and expiry (YYMMDD).
func (m MarketStreams) Ticker(ctx context.Context, symbol, expiry string, onEvent func(TickerEvent) error) error {
	if expiry != "" && !validExpiry(expiry) {
		return errors.New("binance Options ticker: expected YYMMDD expiration")
	}
	return optFeed(ctx, m, "/public", symbol, "@optionTicker"+expiry, onEvent)
}

// OpenInterest receives option open interest for the specified underlying and
// expiry (YYMMDD).
func (m MarketStreams) OpenInterest(ctx context.Context, underlying, expiry string, onEvent func([]OpenInterestEvent) error) error {
	if !validExpiry(expiry) {
		return errors.New("binance Options open interest: expected YYMMDD expiration")
	}
	return optFeed(ctx, m, "/market", underlying, "@optionOpenInterest@"+expiry, onEvent)
}

// Klines receives updates to the option contract's current candle.
// Unlike REST klines, the Options WebSocket endpoint does not list 8h or 1M.
func (m MarketStreams) Klines(ctx context.Context, symbol, interval string, onEvent func(KlineEvent) error) error {
	switch interval {
	case "1m", "3m", "5m", "15m", "30m", "1h", "2h", "4h", "6h", "12h", "1d", "3d", "1w":
		return optFeed(ctx, m, "/market", symbol, "@kline_"+interval, onEvent)
	default:
		return errors.New("binance Options kline: unsupported interval")
	}
}

// Trades receives Binance's @optionTrade channel.
func (m MarketStreams) Trades(ctx context.Context, symbol string, onEvent func(TradeEvent) error) error {
	return optFeed(ctx, m, "/public", symbol, "@optionTrade", onEvent)
}

// BookTicker receives Binance's @bookTicker channel.
func (m MarketStreams) BookTicker(ctx context.Context, symbol string, onEvent func(BookTickerEvent) error) error {
	return optFeed(ctx, m, "/public", symbol, "@bookTicker", onEvent)
}

// MarkPrices receives Binance's @optionMarkPrice channel.
func (m MarketStreams) MarkPrices(ctx context.Context, underlying string, onEvent func([]MarkPriceEvent) error) error {
	return optFeed(ctx, m, "/market", underlying, "@optionMarkPrice", onEvent)
}

// IndexPrices receives Binance's !index@arr channel.
func (m MarketStreams) IndexPrices(ctx context.Context, onEvent func([]IndexPriceEvent) error) error {
	return derivws.Raw(ctx, m.baseURL("/market"), "!index@arr", onEvent)
}

// NewSymbols receives Binance's !optionSymbol channel.
func (m MarketStreams) NewSymbols(ctx context.Context, onEvent func(NewSymbolEvent) error) error {
	return derivws.Raw(ctx, m.baseURL("/market"), "!optionSymbol", onEvent)
}
