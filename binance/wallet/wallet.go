// Package wallet implements Binance Wallet SAPI requests. Amounts and balances
// are preserved as decimal strings. History timestamps in filters are Unix ms.
package wallet

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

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

// DepositAddressOptions configures an address lookup. A blank Network uses
// Binance's default network. Amount is a positive decimal string and is
// required for LIGHTNING.
type DepositAddressOptions struct {
	Coin, Network, Amount string
}

// GetDepositAddress returns the address for a coin on the given network.
// An empty network selects the coin's default network. Use
// GetDepositAddressWithOptions for networks that require an amount.
func GetDepositAddress(ctx context.Context, c *binance.Client, coin, network string) (*DepositAddress, error) {
	return getDepositAddress(ctx, c, DepositAddressOptions{Coin: coin, Network: network})
}

// GetDepositAddressWithOptions returns the deposit address or invoice, with a
// specified amount when needed. See Binance's Capital REST specification:
// https://developers.binance.com/en/docs/catalog/core-trading-wallet/api/rest-api/capital
func GetDepositAddressWithOptions(ctx context.Context, c *binance.Client, options DepositAddressOptions) (*DepositAddress, error) {
	if strings.TrimSpace(options.Coin) == "" {
		return nil, fmt.Errorf("binance wallet: coin is required")
	}
	if strings.EqualFold(strings.TrimSpace(options.Network), "LIGHTNING") && options.Amount == "" {
		return nil, fmt.Errorf("binance wallet: amount is required for LIGHTNING")
	}
	if options.Amount != "" && !positiveDecimal(options.Amount) {
		return nil, fmt.Errorf("binance wallet: deposit address amount must be positive decimal text")
	}
	return getDepositAddress(ctx, c, options)
}

func getDepositAddress(ctx context.Context, c *binance.Client, options DepositAddressOptions) (*DepositAddress, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/deposit/address"}
	req.SetParam("coin", options.Coin).SetOptionalParam("network", options.Network).SetOptionalParam("amount", options.Amount)
	return signed[*DepositAddress](ctx, c, req)
}

// DepositFilter selects deposits. Nil Status omits the filter; zero means pending.
type DepositFilter struct {
	Coin, TxID                        string
	IncludeSource                     bool
	Status                            *int64
	StartTime, EndTime, Offset, Limit int64
}

// GetDepositHistory returns one page of deposits, without auto-pagination.
func GetDepositHistory(ctx context.Context, c *binance.Client, f DepositFilter) ([]Deposit, error) {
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
func GetWithdrawalHistory(ctx context.Context, c *binance.Client, f WithdrawalFilter) ([]Withdrawal, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/capital/withdraw/history"}
	req.SetOptionalParam("coin", f.Coin).SetOptionalParam("withdrawOrderId", f.WithdrawOrderID)
	req.SetOptionalParam("idList", strings.Join(f.IDs, ","))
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
