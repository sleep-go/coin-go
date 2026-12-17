package market

import (
	"context"
	"errors"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/wsjson"
)

// Send queries the current reference price using the Spot WebSocket API.
func (r *ReferencePrice) Send(ctx context.Context) (*ReferencePriceResponse, error) {
	if r.symbol == "" {
		return nil, errors.New("binance: reference-price symbol is required")
	}
	return wsjson.Result[*ReferencePriceResponse](ctx, r.client, (&binance.Request{Path: "referencePrice"}).SetParam("symbol", r.symbol))
}

// Send queries reference-price calculation details using the Spot WebSocket API.
func (r *ReferencePriceCalculation) Send(ctx context.Context) (*ReferencePriceCalculationResponse, error) {
	if r.symbol == "" {
		return nil, errors.New("binance: reference-price calculation symbol is required")
	}
	req := (&binance.Request{Path: "referencePrice.calculation"}).SetParam("symbol", r.symbol).SetOptionalParam("symbolStatus", r.symbolStatus)
	return wsjson.Result[*ReferencePriceCalculationResponse](ctx, r.client, req)
}

// WSHistoricalBlockTrades queries publicly available historical block trades.
// Limit zero omits the parameter; fromID zero is explicitly sent.
func WSHistoricalBlockTrades(ctx context.Context, c *binance.Client, symbol string, fromID int64, limit int) ([]BlockTrade, error) {
	if symbol == "" || fromID < 0 || limit < 0 || limit > 1000 {
		return nil, errors.New("binance: invalid historical block trade query")
	}
	req := (&binance.Request{Path: "blockTrades.historical"}).SetParam("symbol", symbol).SetParam("fromId", fromID).SetOptionalParam("limit", limit)
	return wsjson.Result[[]BlockTrade](ctx, c, req)
}
