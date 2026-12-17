package stream

import (
	"context"
	"fmt"
	"strings"
)

// AggregateTrade is an aggregated trade from Binance's market stream.
type AggregateTrade struct {
	Event          string `json:"e"`
	EventTime      int64  `json:"E"`
	Symbol         string `json:"s"`
	ID             int64  `json:"a"`
	Price          string `json:"p"`
	Quantity       string `json:"q"`
	NormalQuantity string `json:"nq"`
	FirstTradeID   int64  `json:"f"`
	LastTradeID    int64  `json:"l"`
	TradeTime      int64  `json:"T"`
	BuyerIsMaker   bool   `json:"m"`
	SymbolType     int    `json:"st"`
}

// CandleEvent carries the candle for either a symbol or a continuous contract.
type CandleEvent struct {
	Event        string `json:"e"`
	EventTime    int64  `json:"E"`
	Symbol       string `json:"s"`
	Pair         string `json:"ps"`
	ContractType string `json:"ct"`
	SymbolType   int    `json:"st"`
	Candle       Candle `json:"k"`
}

// Candle contains an in-progress or closed candle, with decimal amounts kept as strings.
type Candle struct {
	StartTime      int64  `json:"t"`
	EndTime        int64  `json:"T"`
	Symbol         string `json:"s"`
	Interval       string `json:"i"`
	FirstID        int64  `json:"f"`
	LastID         int64  `json:"L"`
	Open           string `json:"o"`
	Close          string `json:"c"`
	High           string `json:"h"`
	Low            string `json:"l"`
	Volume         string `json:"v"`
	Trades         int64  `json:"n"`
	Closed         bool   `json:"x"`
	QuoteVolume    string `json:"q"`
	BuyVolume      string `json:"V"`
	BuyQuoteVolume string `json:"Q"`
}

// Liquidation describes a liquidated order update. The stream emits snapshots,
// not a complete historical list of all forced liquidations.
type Liquidation struct {
	Event      string           `json:"e"`
	EventTime  int64            `json:"E"`
	Pair       string           `json:"ps"`
	SymbolType int              `json:"st"`
	Order      LiquidationOrder `json:"o"`
}

// LiquidationOrder contains the order inside a liquidation event.
type LiquidationOrder struct {
	Symbol                   string `json:"s"`
	Pair                     string `json:"ps"` // Nested pair, documented for COIN-M updates.
	Side                     string `json:"S"`
	Type                     string `json:"o"`
	TimeInForce              string `json:"f"`
	OriginalQuantity         string `json:"q"`
	Price                    string `json:"p"`
	AveragePrice             string `json:"ap"`
	Status                   string `json:"X"`
	LastFilledQuantity       string `json:"l"`
	CumulativeFilledQuantity string `json:"z"`
	TradeTime                int64  `json:"T"`
}

// AggTrade receives aggregated public trade updates.
func (c Client) AggTrade(ctx context.Context, symbol string, handle func(AggregateTrade) error) error {
	return symbolStream(ctx, c, "market", symbol, "aggTrade", handle)
}

func validInterval(interval string, continuous bool) bool {
	switch interval {
	case "1s":
		return continuous
	case "1m", "3m", "5m", "15m", "30m", "1h", "2h", "4h", "6h", "8h", "12h", "1d", "3d", "1w", "1M":
		return true
	default:
		return false
	}
}

// Kline receives updates for the given symbol and candle interval.
func (c Client) Kline(ctx context.Context, symbol, interval string, handle func(CandleEvent) error) error {
	if !validInterval(interval, false) {
		return fmt.Errorf("binance futures: invalid kline interval %q", interval)
	}
	return symbolStream(ctx, c, "market", symbol, "kline_"+interval, handle)
}

// ContinuousKline receives candles by pair and contract type (e.g. perpetual).
func (c Client) ContinuousKline(ctx context.Context, pair, contractType, interval string, handle func(CandleEvent) error) error {
	if !validInterval(interval, true) {
		return fmt.Errorf("binance futures: invalid continuous kline interval %q", interval)
	}
	if pair == "" {
		return fmt.Errorf("binance futures: missing continuous kline pair")
	}
	contractType = strings.ToLower(contractType)
	switch contractType {
	case "perpetual", "current_quarter", "next_quarter", "tradifi_perpetual":
	default:
		return fmt.Errorf("binance futures: invalid continuous kline contract type %q", contractType)
	}
	return symbolStream(ctx, c, "market", pair+"_"+contractType, "continuousKline_"+interval, handle)
}

// Liquidation receives liquidation snapshots for one symbol.
func (c Client) Liquidation(ctx context.Context, symbol string, handle func(Liquidation) error) error {
	return symbolStream(ctx, c, "market", symbol, "forceOrder", handle)
}

// AllLiquidations receives one liquidation event per frame for all symbols;
// despite the stream name's @arr suffix, the payload is an object.
func (c Client) AllLiquidations(ctx context.Context, handle func(Liquidation) error) error {
	return receive(ctx, c, "market", "!forceOrder@arr", handle)
}
