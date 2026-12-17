package stream

import (
	"context"
	"encoding/json"
)

// MiniTicker holds reduced, rolling 24-hour market statistics.
type MiniTicker struct {
	Event       string `json:"e"`
	EventTime   int64  `json:"E"`
	Symbol      string `json:"s"`
	Close       string `json:"c"`
	Open        string `json:"o"`
	High        string `json:"h"`
	Low         string `json:"l"`
	BaseVolume  string `json:"v"`
	QuoteVolume string `json:"q"`
	Pair        string `json:"ps"`
	SymbolType  int    `json:"st"`
}

// CompositeIndex represents a composite index price and its components.
type CompositeIndex struct {
	Event       string           `json:"e"`
	EventTime   int64            `json:"E"`
	Symbol      string           `json:"s"`
	Price       string           `json:"p"`
	Composition string           `json:"C"`
	Components  []IndexComponent `json:"c"`
}

// IndexComponent is a constituent of a composite index.
type IndexComponent struct {
	BaseAsset        string `json:"b"`
	QuoteAsset       string `json:"q"`
	WeightQuantity   string `json:"w"`
	WeightProportion string `json:"W"`
	IndexPrice       string `json:"i"`
}

// ContractInfo describes a listing, settlement or bracket update.
type ContractInfo struct {
	Event        string            `json:"e"`
	EventTime    int64             `json:"E"`
	Symbol       string            `json:"s"`
	ContractType string            `json:"ct"`
	DeliveryTime int64             `json:"dt"`
	OnboardTime  int64             `json:"ot"`
	Status       string            `json:"cs"`
	Brackets     []LeverageBracket `json:"bks"`
	SymbolType   int               `json:"st"`
	Pair         string            `json:"ps,omitempty"` // Present on COIN-M updates in the merged stream.
}

// LeverageBracket includes risk limits and the maintenance margin ratio.
type LeverageBracket struct {
	Level            int64       `json:"bs"`
	FloorNotional    int64       `json:"bnf"`
	CapNotional      int64       `json:"bnc"`
	MaintenanceRatio json.Number `json:"mmr"`
	AuxiliaryNumber  int64       `json:"cf"`
	MinLeverage      int64       `json:"mi"`
	MaxLeverage      int64       `json:"ma"`
}

// AssetIndex is an asset conversion index update.
type AssetIndex struct {
	Event                 string `json:"e"`
	EventTime             int64  `json:"E"`
	Symbol                string `json:"s"`
	IndexPrice            string `json:"i"`
	BidBuffer             string `json:"b"`
	AskBuffer             string `json:"a"`
	BidRate               string `json:"B"`
	AskRate               string `json:"A"`
	AutoExchangeBidBuffer string `json:"q"`
	AutoExchangeAskBuffer string `json:"g"`
	AutoExchangeBidRate   string `json:"Q"`
	AutoExchangeAskRate   string `json:"G"`
}

// TradingSession announces a session transition.
type TradingSession struct {
	Event     string `json:"e"`
	EventTime int64  `json:"E"`
	StartTime int64  `json:"t"`
	EndTime   int64  `json:"T"`
	Session   string `json:"S"`
}

// MiniTicker receives rolling statistics for a single symbol.
func (c Client) MiniTicker(ctx context.Context, symbol string, handle func(MiniTicker) error) error {
	return symbolStream(ctx, c, "market", symbol, "miniTicker", handle)
}

// AllMiniTickers receives batches of mini tickers that changed.
func (c Client) AllMiniTickers(ctx context.Context, handle func([]MiniTicker) error) error {
	return receive(ctx, c, "market", "!miniTicker@arr", handle)
}

// CompositeIndex receives the current price and weights for one composite index.
func (c Client) CompositeIndex(ctx context.Context, symbol string, handle func(CompositeIndex) error) error {
	return symbolStream(ctx, c, "market", symbol, "compositeIndex", handle)
}

// ContractInfo receives contract metadata updates as they occur.
func (c Client) ContractInfo(ctx context.Context, handle func(ContractInfo) error) error {
	return receive(ctx, c, "market", "!contractInfo", handle)
}

// AssetIndex receives conversion index updates for one asset symbol.
func (c Client) AssetIndex(ctx context.Context, symbol string, handle func(AssetIndex) error) error {
	return symbolStream(ctx, c, "market", symbol, "assetIndex", handle)
}

// AllAssetIndexes receives all asset conversion indexes, potentially including
// COIN-M settlement assets on the same public endpoint.
func (c Client) AllAssetIndexes(ctx context.Context, handle func([]AssetIndex) error) error {
	return receive(ctx, c, "market", "!assetIndex@arr", handle)
}

// TradingSession receives trading-session boundary updates.
func (c Client) TradingSession(ctx context.Context, handle func(TradingSession) error) error {
	return receive(ctx, c, "market", "tradingSession", handle)
}
