// Package hkstocks provides Binance's read-only HK Stocks market-data API.
package hkstocks

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const marketPrefix = "/sapi/v1/equity-hk/"

// Exchange describes the exchange timezone and listed symbols.
type Exchange struct {
	Timezone string       `json:"timezone"`
	Symbols  []SymbolInfo `json:"symbols"`
}

// SymbolInfo contains the listing's rules and capability flags.
// TickSize is the exchange's raw tiered-tick data, not a universal tick.
type SymbolInfo struct {
	Symbol         string   `json:"symbol"`
	Currency       string   `json:"currency"`
	SecurityType   string   `json:"securityType"`
	Tradability    string   `json:"tradability"`
	Status         string   `json:"status"`
	Delisted       bool     `json:"delisted"`
	LotSize        string   `json:"lotSize"`
	TickSize       string   `json:"tickSize"`
	MinQty         string   `json:"minQty"`
	MaxQty         string   `json:"maxQty"`
	MinNotional    string   `json:"minNotional"`
	MaxNotional    string   `json:"maxNotional"`
	MultiplierUp   string   `json:"multiplierUp"`
	MultiplierDown string   `json:"multiplierDown"`
	MaxNumOrders   int64    `json:"maxNumOrders"`
	Capabilities   []string `json:"capabilities"`
}

// TokenizedAsset describes conversion from underlying shares.
// A nil MultiplierValid is interpreted as true by the exchange.
type TokenizedAsset struct {
	AssetCode              string `json:"assetCode"`
	AssetName              string `json:"assetName"`
	UnderlyingEquitySymbol string `json:"underlyingEquitySymbol"`
	Multiplier             string `json:"multiplier"`
	MultiplierValid        *bool  `json:"multiplierValid"`
	ConvertEligible        bool   `json:"convertEligible"`
	ConvertEnabled         bool   `json:"convertEnabled"`
}

// CanConvert reports whether all three exchange conversion flags allow mint or redeem.
func (a TokenizedAsset) CanConvert() bool {
	return a.ConvertEligible && a.ConvertEnabled && (a.MultiplierValid == nil || *a.MultiplierValid)
}

// Quote reports the best bid and ask in HKD, with sizes in shares.
type Quote struct {
	Symbol    string `json:"symbol"`
	BidPrice  string `json:"bidPrice"`
	AskPrice  string `json:"askPrice"`
	BidSize   int64  `json:"bidSize"`
	AskSize   int64  `json:"askSize"`
	QuoteTime int64  `json:"quoteTime"`
}

// FXRate reports the units of Currency per unit of QuoteAsset.
type FXRate struct {
	Currency   string `json:"currency"`
	QuoteAsset string `json:"quoteAsset"`
	Rate       string `json:"fxRate"`
}

// ExchangeInfo returns all listing rules or rules for a single HKEX ticker.
func ExchangeInfo(ctx context.Context, c *binance.Client, symbol string) (*Exchange, error) {
	if symbol != "" && !validSymbol(symbol) {
		return nil, fmt.Errorf("binance hkstocks: expected a five-digit HKEX ticker")
	}
	return marketGet[*Exchange](ctx, c, "market/exchangeInfo", symbol, false)
}

// TokenizedAssets returns the exchange's list of tokenized HK shares.
func TokenizedAssets(ctx context.Context, c *binance.Client) ([]TokenizedAsset, error) {
	return marketGet[[]TokenizedAsset](ctx, c, "market/tokenized-assets", "", false)
}

// Quotes returns available quotes for up to 100 HKEX tickers.
// Binance omits tickers with no quote, so match results by symbol.
func Quotes(ctx context.Context, c *binance.Client, symbols ...string) ([]Quote, error) {
	if len(symbols) < 1 || len(symbols) > 100 {
		return nil, fmt.Errorf("binance hkstocks: expected 1 to 100 HKEX tickers")
	}
	for _, symbol := range symbols {
		if !validSymbol(symbol) {
			return nil, fmt.Errorf("binance hkstocks: expected a five-digit HKEX ticker")
		}
	}
	return marketGet[[]Quote](ctx, c, "market/quote", strings.Join(symbols, ","), false)
}

// FXRates returns the latest exchange rate by quote asset. The rate is not locked.
func FXRates(ctx context.Context, c *binance.Client) ([]FXRate, error) {
	return marketGet[[]FXRate](ctx, c, "fx/rate", "", true)
}

func validSymbol(symbol string) bool {
	if len(symbol) != 5 {
		return false
	}
	for i := range len(symbol) {
		if symbol[i] < '0' || symbol[i] > '9' {
			return false
		}
	}
	return true
}

func marketGet[T any](ctx context.Context, c *binance.Client, path, symbol string, signed bool) (T, error) {
	var zero T
	if c == nil || c.APIKey == "" {
		return zero, fmt.Errorf("binance hkstocks: API key is required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: marketPrefix + path}).SetNeedSign(signed)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}
