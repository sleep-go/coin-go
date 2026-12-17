// Package portfoliomargin provides native Binance Portfolio Margin endpoints.
package portfoliomargin

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ErrCollateralAPIKeyRequired indicates missing authentication for a collateral query.
var ErrCollateralAPIKeyRequired = errors.New("binance portfolio margin: API key required for collateral data")

// ErrCollateralSignerRequired indicates that a signed Pro request has no configured signer.
var ErrCollateralSignerRequired = errors.New("binance portfolio margin: signer required for Pro collateral data")

// ClassicCollateralRate is the legacy flat collateral rate for one asset.
type ClassicCollateralRate struct {
	Asset          string `json:"asset"`
	CollateralRate string `json:"collateralRate"`
}

// TieredCollateralRate lists the collateral bands for an asset.
type TieredCollateralRate struct {
	Asset          string           `json:"asset"`
	CollateralInfo []CollateralTier `json:"collateralInfo"`
}

// CollateralTier preserves all exchange decimal values as strings.
type CollateralTier struct {
	TierFloor      string `json:"tierFloor"`
	TierCap        string `json:"tierCap"`
	CollateralRate string `json:"collateralRate"`
	Cum            string `json:"cum"`
}

// AssetIndexPrice contains the USD valuation and Unix millisecond timestamp.
type AssetIndexPrice struct {
	Asset           string `json:"asset"`
	AssetIndexPrice string `json:"assetIndexPrice"`
	Time            int64  `json:"time"`
}

// ClassicCollateralRates calls the legacy flat rate endpoint. Prefer
// RetailTieredCollateralRates for current Portfolio Margin calculations.
func ClassicCollateralRates(ctx context.Context, c *binance.Client) ([]ClassicCollateralRate, error) {
	return collateralGet[[]ClassicCollateralRate](ctx, c, "/sapi/v1/portfolio/collateralRate", "", false)
}

// RetailTieredCollateralRates is MARKET_DATA: it sends an API key but no
// timestamp or signature. Use a Spot SAPI base URL such as https://api.binance.com.
func RetailTieredCollateralRates(ctx context.Context, c *binance.Client) ([]TieredCollateralRate, error) {
	return collateralGet[[]TieredCollateralRate](ctx, c, "/sapi/v2/portfolio/retail/collateralRate", "", false)
}

// ProTieredCollateralRates requires signed Pro user data access. It is not the retail endpoint.
func ProTieredCollateralRates(ctx context.Context, c *binance.Client) ([]TieredCollateralRate, error) {
	return collateralGet[[]TieredCollateralRate](ctx, c, "/sapi/v2/portfolio/collateralRate", "", true)
}

// AssetIndexPrices returns valuation data for an asset or for all assets when asset is empty.
func AssetIndexPrices(ctx context.Context, c *binance.Client, asset string) ([]AssetIndexPrice, error) {
	return collateralGet[[]AssetIndexPrice](ctx, c, "/sapi/v1/portfolio/asset-index-price", asset, false)
}

func collateralGet[T any](ctx context.Context, c *binance.Client, path, asset string, signed bool) (out T, err error) {
	if c == nil || strings.TrimSpace(c.APIKey) == "" {
		return out, ErrCollateralAPIKeyRequired
	}
	if signed && c.SecretKey == "" && c.PrivateKey == nil {
		return out, ErrCollateralSignerRequired
	}
	req := (&binance.Request{Method: http.MethodGet, Path: path}).SetNeedSign(signed)
	if asset != "" {
		req.SetParam("asset", asset)
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return out, err
	}
	return utils.ParseHttpResponse[T](resp)
}
