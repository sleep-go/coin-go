// Package wallet implements Binance Wallet SAPI requests. Amounts and balances
// are preserved as decimal strings. History timestamps in filters are Unix ms.
package wallet

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

func sendSigned(ctx context.Context, c *binance.Client, req *binance.Request) (*http.Response, error) {
	resp, err := c.Do(ctx, req.SetNeedSign(true))
	// net/http transport errors include the full signed request URL.
	// Drop that URL rather than exposing signatures and account parameters.
	if transportErr, ok := err.(*url.Error); ok {
		return nil, &url.Error{Op: transportErr.Op, URL: req.Path, Err: transportErr.Err}
	}
	return resp, err
}

func signed[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	resp, err := sendSigned(ctx, c, req)
	if err != nil {
		var zero T
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

// GetAccountInfo returns the account's VIP level and enabled products.
func GetAccountInfo(ctx context.Context, c *binance.Client) (*AccountInfo, error) {
	return signed[*AccountInfo](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/account/info"})
}

// BalanceFilter selects a quote currency and optional per-asset details.
type BalanceFilter struct {
	QuoteAsset        string
	NeedBalanceDetail bool
}

// GetBalances returns balances across wallets. An empty filter uses BTC valuation.
func GetBalances(ctx context.Context, c *binance.Client, f BalanceFilter) ([]Balance, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/wallet/balance"}
	req.SetOptionalParam("quoteAsset", f.QuoteAsset)
	if f.NeedBalanceDetail {
		req.SetParam("needBalanceDetail", true)
	}
	return signed[[]Balance](ctx, c, req)
}

// AssetFilter optionally requests a single asset and its BTC valuation.
type AssetFilter struct {
	Asset            string
	NeedBTCValuation bool
}

func assets(ctx context.Context, c *binance.Client, path string, f AssetFilter) ([]Asset, error) {
	req := &binance.Request{Method: http.MethodPost, Path: path}
	req.SetOptionalParam("asset", f.Asset)
	if f.NeedBTCValuation {
		req.SetParam("needBtcValuation", true)
	}
	return signed[[]Asset](ctx, c, req)
}

// GetUserAssets returns Spot balances.
func GetUserAssets(ctx context.Context, c *binance.Client, f AssetFilter) ([]Asset, error) {
	return assets(ctx, c, "/sapi/v3/asset/getUserAsset", f)
}

// GetFundingAssets returns Funding wallet balances.
func GetFundingAssets(ctx context.Context, c *binance.Client, f AssetFilter) ([]Asset, error) {
	return assets(ctx, c, "/sapi/v1/asset/get-funding-asset", f)
}

// GetTradeFees returns Spot fees. Pass an empty symbol for all symbols.
func GetTradeFees(ctx context.Context, c *binance.Client, symbol string) ([]TradeFee, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/asset/tradeFee"}
	req.SetOptionalParam("symbol", symbol)
	return signed[[]TradeFee](ctx, c, req)
}

// GetCoins returns coin balances and per-network deposit and withdrawal settings.
func GetCoins(ctx context.Context, c *binance.Client) ([]Coin, error) {
	return signed[[]Coin](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/config/getall"})
}

// GetDepositAddress returns the address for a coin on the given network.
// An empty network selects the coin's default network.
func GetDepositAddress(ctx context.Context, c *binance.Client, coin, network string) (*DepositAddress, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/deposit/address"}
	req.SetParam("coin", coin).SetOptionalParam("network", network)
	return signed[*DepositAddress](ctx, c, req)
}

// Capital history limits are documented by Binance for both endpoints:
// https://developers.binance.com/en/docs/catalog/core-trading-wallet/api/rest-api/capital
const (
	capitalHistoryMaxPageSize         = 1000
	capitalHistoryMaxWindowDays       = 90
	withdrawOrderHistoryMaxWindowDays = 7
	withdrawalHistoryMaxIDs           = 45
)

func validateCapitalHistory(start, end, limit, maxWindowDays int64) error {
	if limit > capitalHistoryMaxPageSize {
		return fmt.Errorf("binance wallet: history limit cannot exceed %d", capitalHistoryMaxPageSize)
	}
	// Zero bounds are intentionally omitted so Binance can apply its defaults.
	if start < 0 || end < 0 || (start != 0 && end != 0 && end < start) {
		return fmt.Errorf("binance wallet: invalid history time bounds")
	}
	if start != 0 && end != 0 && end-start >= maxWindowDays*(24*time.Hour).Milliseconds() {
		return fmt.Errorf("binance wallet: history time range must be less than %d days", maxWindowDays)
	}
	return nil
}

// DepositFilter selects deposits. Nil Status omits the filter; zero means pending.
type DepositFilter struct {
	Coin, TxID                        string
	IncludeSource                     bool
	Status                            *int64
	StartTime, EndTime, Offset, Limit int64
}

// GetDepositHistory returns one page of deposits, without auto-pagination.
// Binance permits up to 1000 rows and a range under 90 days when both times are set.
func GetDepositHistory(ctx context.Context, c *binance.Client, f DepositFilter) ([]Deposit, error) {
	if err := validateCapitalHistory(f.StartTime, f.EndTime, f.Limit, capitalHistoryMaxWindowDays); err != nil {
		return nil, err
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/deposit/hisrec"}
	req.SetOptionalParam("coin", f.Coin).SetOptionalParam("txId", f.TxID)
	if f.IncludeSource {
		req.SetParam("includeSource", true)
	}
	addHistoryParams(req, f.Status, f.StartTime, f.EndTime, f.Offset, f.Limit)
	return signed[[]Deposit](ctx, c, req)
}

// WithdrawalFilter selects withdrawal history. Nil Status omits the filter;
// status zero selects email-sent withdrawals. Binance accepts up to 45 IDs.
type WithdrawalFilter struct {
	Coin, WithdrawOrderID             string
	IDs                               []string
	Status                            *int64
	StartTime, EndTime, Offset, Limit int64
}

// GetWithdrawalHistory returns one page of withdrawals. This does not move funds.
// Explicit ranges must be under 90 days, or under 7 days when WithdrawOrderID is set.
func GetWithdrawalHistory(ctx context.Context, c *binance.Client, f WithdrawalFilter) ([]Withdrawal, error) {
	maxWindowDays := int64(capitalHistoryMaxWindowDays)
	if f.WithdrawOrderID != "" {
		maxWindowDays = withdrawOrderHistoryMaxWindowDays
	}
	if err := validateCapitalHistory(f.StartTime, f.EndTime, f.Limit, maxWindowDays); err != nil {
		return nil, err
	}
	ids := strings.Join(f.IDs, ",")
	if ids != "" && strings.Count(ids, ",")+1 > withdrawalHistoryMaxIDs {
		return nil, fmt.Errorf("binance wallet: withdrawal history accepts at most %d IDs", withdrawalHistoryMaxIDs)
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/withdraw/history"}
	req.SetOptionalParam("coin", f.Coin).SetOptionalParam("withdrawOrderId", f.WithdrawOrderID)
	req.SetOptionalParam("idList", ids)
	addHistoryParams(req, f.Status, f.StartTime, f.EndTime, f.Offset, f.Limit)
	return signed[[]Withdrawal](ctx, c, req)
}

func addHistoryParams(req *binance.Request, status *int64, start, end, offset, limit int64) {
	if status != nil {
		req.SetParam("status", *status)
	}
	req.SetOptionalParam("startTime", start).SetOptionalParam("endTime", end)
	req.SetOptionalParam("offset", offset).SetOptionalParam("limit", limit)
}

// GetWithdrawalQuota returns the withdrawal limit and its current usage.
func GetWithdrawalQuota(ctx context.Context, c *binance.Client) (*WithdrawalQuota, error) {
	return signed[*WithdrawalQuota](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/withdraw/quota"})
}
