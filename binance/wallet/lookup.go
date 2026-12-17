package wallet

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// ListDepositAddresses returns the addresses for coin's network. With network
// omitted Binance chooses the coin's default network.
func ListDepositAddresses(ctx context.Context, c *binance.Client, coin, network string) ([]ListedDepositAddress, error) {
	if strings.TrimSpace(coin) == "" {
		return nil, fmt.Errorf("binance wallet: coin is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/deposit/address/list"}
	req.SetParam("coin", coin).SetOptionalParam("network", network)
	return signed[[]ListedDepositAddress](ctx, c, req)
}

// ListWithdrawalAddresses returns the account's address book and whitelist flags.
func ListWithdrawalAddresses(ctx context.Context, c *binance.Client) ([]WithdrawalAddress, error) {
	return signed[[]WithdrawalAddress](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/withdraw/address/list"})
}

// GetAssetDetails returns details keyed by asset. Pass an empty asset to
// query all assets; use GetCoins for per-network details.
func GetAssetDetails(ctx context.Context, c *binance.Client, asset string) (map[string]AssetDetail, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/assetDetail"}
	req.SetOptionalParam("asset", asset)
	return signed[map[string]AssetDetail](ctx, c, req)
}

// DividendFilter selects a time window in Unix milliseconds. Binance limits
// the interval to 180 days and the number of records to 500.
type DividendFilter struct {
	Asset                     string
	StartTime, EndTime, Limit int64
}

// GetDividendHistory returns dividend credits and debits.
func GetDividendHistory(ctx context.Context, c *binance.Client, f DividendFilter) (*DividendHistory, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/assetDividend"}
	req.SetOptionalParam("asset", f.Asset).SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime).SetOptionalParam("limit", f.Limit)
	return signed[*DividendHistory](ctx, c, req)
}

// TransferFilter queries one direction of universal transfers. Isolated-margin
// transfers require FromSymbol, ToSymbol, or both depending on the direction.
type TransferFilter struct {
	Type, FromSymbol, ToSymbol        string
	StartTime, EndTime, Current, Size int64
}

func validateTransferSymbols(typ, from, to string) error {
	if strings.TrimSpace(typ) == "" {
		return fmt.Errorf("binance wallet: transfer type is required")
	}
	if (typ == "ISOLATEDMARGIN_MARGIN" || typ == "ISOLATEDMARGIN_ISOLATEDMARGIN") && strings.TrimSpace(from) == "" {
		return fmt.Errorf("binance wallet: fromSymbol is required for this transfer type")
	}
	if (typ == "MARGIN_ISOLATEDMARGIN" || typ == "ISOLATEDMARGIN_ISOLATEDMARGIN") && strings.TrimSpace(to) == "" {
		return fmt.Errorf("binance wallet: toSymbol is required for this transfer type")
	}
	return nil
}

func addPage(req *binance.Request, start, end, current, size int64) {
	req.SetOptionalParam("startTime", start).SetOptionalParam("endTime", end).SetOptionalParam("current", current).SetOptionalParam("size", size)
}

// GetTransferHistory returns one page of universal transfer history. Binance
// supports the last six months, defaulting to seven days without a time range.
func GetTransferHistory(ctx context.Context, c *binance.Client, f TransferFilter) (*TransferHistory, error) {
	if err := validateTransferSymbols(f.Type, f.FromSymbol, f.ToSymbol); err != nil {
		return nil, err
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/transfer"}
	req.SetParam("type", f.Type).SetOptionalParam("fromSymbol", f.FromSymbol).SetOptionalParam("toSymbol", f.ToSymbol)
	addPage(req, f.StartTime, f.EndTime, f.Current, f.Size)
	return signed[*TransferHistory](ctx, c, req)
}

// DustHistoryFilter selects the account type (SPOT or MARGIN) and a time range.
type DustHistoryFilter struct {
	AccountType        string
	StartTime, EndTime int64
}

// GetDustHistory returns recent dust conversions. Binance caps the result at 100.
func GetDustHistory(ctx context.Context, c *binance.Client, f DustHistoryFilter) (*DustHistory, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/dribblet"}
	req.SetOptionalParam("accountType", f.AccountType).SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime)
	return signed[*DustHistory](ctx, c, req)
}

// DustQuoteFilter selects the target asset and optionally its quota conversion
// price. Use decimal text for the price to avoid floating-point rounding.
type DustQuoteFilter struct {
	TargetAsset, AccountType, DustQuotaAssetToTargetAssetPrice string
}

// GetDustQuote lists convertible dust assets without executing a conversion.
func GetDustQuote(ctx context.Context, c *binance.Client, f DustQuoteFilter) (*DustQuote, error) {
	if strings.TrimSpace(f.TargetAsset) == "" {
		return nil, fmt.Errorf("binance wallet: targetAsset is required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/asset/dust-convert/query-convertible-assets"}
	req.SetParam("targetAsset", f.TargetAsset).SetOptionalParam("accountType", f.AccountType).SetOptionalParam("dustQuotaAssetToTargetAssetPrice", f.DustQuotaAssetToTargetAssetPrice)
	return signed[*DustQuote](ctx, c, req)
}

// MiningPaymentFilter selects a required time range and optional ledger filters.
type MiningPaymentFilter struct {
	Asset, ClientTranID                       string
	TranID, StartTime, EndTime, Current, Size int64
}

// GetMiningPaymentHistory returns successful cloud-mining payments (type 248)
// and refunds (type 249).
func GetMiningPaymentHistory(ctx context.Context, c *binance.Client, f MiningPaymentFilter) (*MiningPaymentHistory, error) {
	if f.StartTime <= 0 || f.EndTime < f.StartTime {
		return nil, fmt.Errorf("binance wallet: a valid mining history time range is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/ledger-transfer/cloud-mining/queryByPage"}
	req.SetOptionalParam("asset", f.Asset).SetOptionalParam("tranId", f.TranID).SetOptionalParam("clientTranId", f.ClientTranID)
	addPage(req, f.StartTime, f.EndTime, f.Current, f.Size)
	return signed[*MiningPaymentHistory](ctx, c, req)
}

// DelegationFilter requires the sub-account email and a time range. Type may
// be DELEGATE or UNDELEGATE.
type DelegationFilter struct {
	Email, Type, Asset                string
	StartTime, EndTime, Current, Size int64
}

// GetDelegationHistory queries custody delegation history for a master account.
func GetDelegationHistory(ctx context.Context, c *binance.Client, f DelegationFilter) (*DelegationHistory, error) {
	if strings.TrimSpace(f.Email) == "" || f.StartTime <= 0 || f.EndTime < f.StartTime {
		return nil, fmt.Errorf("binance wallet: a sub-account email and valid delegation history time range are required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/custody/transfer-history"}
	req.SetParam("email", f.Email).SetOptionalParam("type", f.Type).SetOptionalParam("asset", f.Asset)
	addPage(req, f.StartTime, f.EndTime, f.Current, f.Size)
	return signed[*DelegationHistory](ctx, c, req)
}
