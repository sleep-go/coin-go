package margin

import (
	"context"
	"net/http"
	"time"

	"github.com/sleep-go/coin-go/binance"
)

// GetCrossPairs queries Binance Margin cross pairs.
func GetCrossPairs(ctx context.Context, c *binance.Client, symbol string) ([]Pair, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/allPairs"}
	req.SetOptionalParam("symbol", symbol)

	return query[[]Pair](ctx, c, req)
}

// GetIsolatedPairs queries Binance Margin isolated pairs.
func GetIsolatedPairs(ctx context.Context, c *binance.Client, symbol string) ([]Pair, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/isolated/allPairs"}
	req.SetOptionalParam("symbol", symbol)
	req.SetParam("timestamp", time.Now().UnixMilli()).SetOptionalParam("recvWindow", c.TimeOffset)
	return query[[]Pair](ctx, c, req)
}

// GetAssets queries Binance Margin assets.
func GetAssets(ctx context.Context, c *binance.Client, asset string) ([]Asset, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/allAssets"}
	req.SetOptionalParam("asset", asset)

	return query[[]Asset](ctx, c, req)
}

// GetPriceIndex queries Binance Margin price index.
func GetPriceIndex(ctx context.Context, c *binance.Client, symbol string) (*PriceIndex, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/priceIndex"}
	req.SetParam("symbol", symbol)

	return query[*PriceIndex](ctx, c, req)
}

// GetListSchedule queries Binance Margin list schedule.
func GetListSchedule(ctx context.Context, c *binance.Client) ([]Schedule, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/list-schedule"}

	req.SetParam("timestamp", time.Now().UnixMilli()).SetOptionalParam("recvWindow", c.TimeOffset)
	return query[[]Schedule](ctx, c, req)
}

// GetDelistSchedule queries Binance Margin delist schedule.
func GetDelistSchedule(ctx context.Context, c *binance.Client) ([]Schedule, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/delist-schedule"}

	req.SetParam("timestamp", time.Now().UnixMilli()).SetOptionalParam("recvWindow", c.TimeOffset)
	return query[[]Schedule](ctx, c, req)
}

// GetCollateralRatios queries Binance Margin collateral ratios.
func GetCollateralRatios(ctx context.Context, c *binance.Client) ([]CollateralRatio, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/crossMarginCollateralRatio"}

	return query[[]CollateralRatio](ctx, c, req)
}

// GetLimitPricePairs queries Binance Margin limit price pairs.
func GetLimitPricePairs(ctx context.Context, c *binance.Client) (*LimitPricePairs, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/limit-price-pairs"}

	return query[*LimitPricePairs](ctx, c, req)
}

// GetLiquidationRatios queries Binance Margin liquidation ratios.
func GetLiquidationRatios(ctx context.Context, c *binance.Client) ([]LiquidationRatio, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/risk-based-liquidation-ratio"}

	return query[[]LiquidationRatio](ctx, c, req)
}

// GetRestrictedAssets queries Binance Margin restricted assets.
func GetRestrictedAssets(ctx context.Context, c *binance.Client) (*RestrictedAssets, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/restricted-asset"}

	return query[*RestrictedAssets](ctx, c, req)
}

// GetIsolatedTiers queries Binance Margin isolated tiers.
func GetIsolatedTiers(ctx context.Context, c *binance.Client, symbol string, tier int64) ([]IsolatedTier, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/isolatedMarginTier"}
	req.SetParam("symbol", symbol).SetOptionalParam("tier", tier)
	req.SetNeedSign(true)
	return query[[]IsolatedTier](ctx, c, req)
}

// GetLeverageBrackets queries the legacy Cross Margin Pro leverage brackets.
//
// Deprecated: Binance's 2026-04-13 Margin changelog states that the endpoint
// is no longer supported. This wrapper retains its original request path.
// https://developers.binance.com/en/docs/products/margin-trading/change-log
func GetLeverageBrackets(ctx context.Context, c *binance.Client) ([]LeverageBracket, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/leverageBracket"}

	return query[[]LeverageBracket](ctx, c, req)
}

// GetAvailableInventory queries Binance Margin available inventory. Pass MARGIN or ISOLATED.
func GetAvailableInventory(ctx context.Context, c *binance.Client, accountType string) (*Inventory, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/available-inventory"}
	req.SetParam("type", accountType)
	req.SetNeedSign(true)
	return query[*Inventory](ctx, c, req)
}
