package wallet

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// UniversalTransferOptions specifies a transfer between two wallets. Amount is
// positive decimal text. Isolated margin directions require the applicable
// source or target symbol.
type UniversalTransferOptions struct {
	Type, Asset, Amount, FromSymbol, ToSymbol string
}

// SubmitUniversalTransfer moves funds between wallets of the same account.
// The API key needs universal transfer permission. No automatic retry is made.
func SubmitUniversalTransfer(ctx context.Context, c *binance.Client, o UniversalTransferOptions) (*UniversalTransferResult, error) {
	if err := validateTransferSymbols(o.Type, o.FromSymbol, o.ToSymbol); err != nil {
		return nil, err
	}
	if strings.TrimSpace(o.Asset) == "" || !positiveDecimal(o.Amount) {
		return nil, fmt.Errorf("binance wallet: asset and positive decimal amount are required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/asset/transfer"}
	req.SetParam("type", o.Type).SetParam("asset", o.Asset).SetParam("amount", o.Amount).SetOptionalParam("fromSymbol", o.FromSymbol).SetOptionalParam("toSymbol", o.ToSymbol)
	return signed[*UniversalTransferResult](ctx, c, req)
}

// BNBBurnOptions leaves the corresponding setting unchanged when nil.
type BNBBurnOptions struct {
	Spot, Interest *bool
}

// SetBNBBurn updates spot fee and/or margin interest payment in BNB.
func SetBNBBurn(ctx context.Context, c *binance.Client, o BNBBurnOptions) (*BNBBurnStatus, error) {
	if o.Spot == nil && o.Interest == nil {
		return nil, fmt.Errorf("binance wallet: at least one BNB burn setting is required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/bnbBurn"}
	if o.Spot != nil {
		req.SetParam("spotBNBBurn", *o.Spot)
	}
	if o.Interest != nil {
		req.SetParam("interestBNBBurn", *o.Interest)
	}
	return signed[*BNBBurnStatus](ctx, c, req)
}

// DustConvertOptions controls the configurable-target dust conversion route.
// Asset is the exact asset parameter; for the legacy BNB route use ConvertDustToBNB.
type DustConvertOptions struct {
	Asset, AccountType, ClientID, TargetAsset, ThirdPartyClientID, DustQuotaAssetToTargetAssetPrice string
}

// ConvertDust submits a dust conversion via the legacy configurable-target route.
//
// Deprecated: Binance's 2026-10-26 Margin changelog announces removal of
// this route effective 2026-10-30. Use ConvertDustToBNB when BNB is the
// intended target. That route does not support custom targets or client IDs;
// this wrapper does not switch automatically.
// https://developers.binance.com/en/docs/products/margin-trading/change-log
func ConvertDust(ctx context.Context, c *binance.Client, o DustConvertOptions) (*DustTransferResult, error) {
	if strings.TrimSpace(o.Asset) == "" {
		return nil, fmt.Errorf("binance wallet: asset is required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/asset/dust-convert/convert"}
	req.SetParam("asset", o.Asset).SetOptionalParam("accountType", o.AccountType).SetOptionalParam("clientId", o.ClientID).SetOptionalParam("targetAsset", o.TargetAsset).SetOptionalParam("thirdPartyClientId", o.ThirdPartyClientID).SetOptionalParam("dustQuotaAssetToTargetAssetPrice", o.DustQuotaAssetToTargetAssetPrice)
	return signed[*DustTransferResult](ctx, c, req)
}

// ConvertDustToBNB submits a BNB dust conversion. The API key needs spot and
// margin trading permission. Account type defaults to SPOT.
func ConvertDustToBNB(ctx context.Context, c *binance.Client, assets []string, accountType string) (*DustTransferResult, error) {
	if len(assets) == 0 {
		return nil, fmt.Errorf("binance wallet: at least one asset is required")
	}
	for _, a := range assets {
		if strings.TrimSpace(a) == "" || strings.Contains(a, ",") {
			return nil, fmt.Errorf("binance wallet: invalid dust asset")
		}
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/asset/dust"}
	req.SetParam("asset", strings.Join(assets, ",")).SetOptionalParam("accountType", accountType)
	return signed[*DustTransferResult](ctx, c, req)
}

// GetConvertibleDustToBNB returns eligible dust and estimated BNB proceeds
// without converting any assets.
func GetConvertibleDustToBNB(ctx context.Context, c *binance.Client, accountType string) (*BNBDustQuote, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/asset/dust-btc"}
	req.SetOptionalParam("accountType", accountType)
	return signed[*BNBDustQuote](ctx, c, req)
}

func marketData[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	resp, err := c.Do(ctx, req)
	if err != nil {
		var zero T
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

// GetSpotAssetTags lists eligible assets matching any supplied tags. Binance
// requires an API key header, but no timestamp or signature.
func GetSpotAssetTags(ctx context.Context, c *binance.Client, tags []string) ([]SpotAssetTag, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/spot/asset/tags"}
	req.SetOptionalParam("tag", strings.Join(tags, ","))
	return marketData[[]SpotAssetTag](ctx, c, req)
}

// GetOpenSymbols returns scheduled opening times grouped by symbol. Binance
// requires an API key header, but no timestamp or signature.
func GetOpenSymbols(ctx context.Context, c *binance.Client) ([]OpenSymbols, error) {
	return marketData[[]OpenSymbols](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/spot/open-symbol-list"})
}

// UniversalTransferResult describes a Binance universal transfer result.
type UniversalTransferResult struct {
	TranID int64 `json:"tranId"`
}

// BNBBurnStatus describes a Binance bnbburn status.
type BNBBurnStatus struct {
	SpotBNBBurn     bool `json:"spotBNBBurn"`
	InterestBNBBurn bool `json:"interestBNBBurn"`
}

// DustTransferResult describes a Binance dust transfer result.
type DustTransferResult struct {
	TotalTransferred   string         `json:"totalTransfered"`
	TotalServiceCharge string         `json:"totalServiceCharge"`
	TransferResult     []DustTransfer `json:"transferResult"`
}

// DustTransfer describes a Binance dust transfer.
type DustTransfer struct {
	TranID              int64  `json:"tranId"`
	FromAsset           string `json:"fromAsset"`
	Amount              string `json:"amount"`
	TransferredAmount   string `json:"transferedAmount"`
	ServiceChargeAmount string `json:"serviceChargeAmount"`
	OperateTime         int64  `json:"operateTime"`
}

// BNBDustQuote describes a Binance bnbdust quote.
type BNBDustQuote struct {
	Details            []BNBDustDetail `json:"details"`
	TotalTransferBTC   string          `json:"totalTransferBtc"`
	TotalTransferBNB   string          `json:"totalTransferBNB"`
	DribbletPercentage string          `json:"dribbletPercentage"`
}

// BNBDustDetail describes a Binance bnbdust detail.
type BNBDustDetail struct {
	Asset            string `json:"asset"`
	AssetFullName    string `json:"assetFullName"`
	AmountFree       string `json:"amountFree"`
	ToBTC            string `json:"toBTC"`
	ToBNB            string `json:"toBNB"`
	ToBNBOffExchange string `json:"toBNBOffExchange"`
	Exchange         string `json:"exchange"`
}

// SpotAssetTag describes a Binance spot asset tag.
type SpotAssetTag struct {
	AssetCode string   `json:"assetCode"`
	AssetName string   `json:"assetName"`
	Trading   bool     `json:"trading"`
	Tags      []string `json:"tags"`
}

// OpenSymbols describes a Binance open symbols.
type OpenSymbols struct {
	OpenTime int64    `json:"openTime"`
	Symbols  []string `json:"symbols"`
}
