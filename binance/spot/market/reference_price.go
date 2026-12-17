package market

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ReferencePriceResponse is the current reference price for a Spot symbol.
type ReferencePriceResponse struct {
	Symbol string `json:"symbol"`
	// ReferencePrice is a decimal string. Nil means no price is currently set.
	ReferencePrice *string `json:"referencePrice"`
	// Timestamp is the Unix time in milliseconds when the price was valid.
	Timestamp int64 `json:"timestamp"`
}

// ReferencePrice requests the current reference price for a Spot symbol.
type ReferencePrice struct {
	client *binance.Client
	symbol string
}

// NewReferencePrice creates a public Spot reference-price request.
func NewReferencePrice(client *binance.Client, symbol string) *ReferencePrice {
	return &ReferencePrice{client: client, symbol: symbol}
}

// Call sends the request and decodes the current price.
func (r *ReferencePrice) Call(ctx context.Context) (*ReferencePriceResponse, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/referencePrice"}
	req.SetParam("symbol", r.symbol)
	resp, err := r.client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ReferencePriceResponse](resp)
}

// ReferencePriceCalculationResponse describes how a Spot reference price is calculated.
type ReferencePriceCalculationResponse struct {
	Symbol          string `json:"symbol"`
	CalculationType string `json:"calculationType"`
	// BucketCount and BucketWidthMs are present for ARITHMETIC_MEAN.
	BucketCount   *int64 `json:"bucketCount,omitempty"`
	BucketWidthMs *int64 `json:"bucketWidthMs,omitempty"`
	// ExternalCalculationID is present for EXTERNAL.
	ExternalCalculationID *int64 `json:"externalCalculationId,omitempty"`
}

// ReferencePriceCalculation requests the calculation method for a Spot symbol.
type ReferencePriceCalculation struct {
	client       *binance.Client
	symbol       string
	symbolStatus string
}

// NewReferencePriceCalculation creates a public Spot reference-price calculation request.
func NewReferencePriceCalculation(client *binance.Client, symbol string) *ReferencePriceCalculation {
	return &ReferencePriceCalculation{client: client, symbol: symbol}
}

// SetSymbolStatus optionally filters by TRADING, HALT, BREAK, or CANCEL_ONLY.
func (r *ReferencePriceCalculation) SetSymbolStatus(status string) *ReferencePriceCalculation {
	r.symbolStatus = status
	return r
}

// Call sends the request and decodes the calculation details.
func (r *ReferencePriceCalculation) Call(ctx context.Context) (*ReferencePriceCalculationResponse, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/referencePrice/calculation"}
	req.SetParam("symbol", r.symbol)
	req.SetOptionalParam("symbolStatus", r.symbolStatus)
	resp, err := r.client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ReferencePriceCalculationResponse](resp)
}
