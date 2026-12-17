package account

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// GetAccountV3 retrieves USDⓈ-M futures account information. Configure the
// client with the futures base URL; monetary quantities retain decimal precision.
func GetAccountV3(ctx context.Context, c *binance.Client) (*AccountV3, error) {
	return signedGet[*AccountV3](ctx, c, "/fapi/v3/account", "")
}

// GetBalancesV3 returns USDⓈ-M futures balances by asset.
func GetBalancesV3(ctx context.Context, c *binance.Client) ([]BalanceV3, error) {
	return signedGet[[]BalanceV3](ctx, c, "/fapi/v3/balance", "")
}

// GetPositionRiskV3 queries USDⓈ-M positions with positions or open orders.
// An empty symbol requests all matching symbols.
func GetPositionRiskV3(ctx context.Context, c *binance.Client, symbol string) ([]PositionRiskV3, error) {
	return signedGet[[]PositionRiskV3](ctx, c, "/fapi/v3/positionRisk", symbol)
}

func signedGet[T any](ctx context.Context, c *binance.Client, path, symbol string) (T, error) {
	req := &binance.Request{Method: http.MethodGet, Path: path}
	req.SetNeedSign(true).SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		var zero T
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}

// AccountV3 contains aggregate balances and the asset and position breakdown.
type AccountV3 struct {
	TotalInitialMargin          string              `json:"totalInitialMargin"`
	TotalMaintMargin            string              `json:"totalMaintMargin"`
	TotalWalletBalance          string              `json:"totalWalletBalance"`
	TotalUnrealizedProfit       string              `json:"totalUnrealizedProfit"`
	TotalMarginBalance          string              `json:"totalMarginBalance"`
	TotalPositionInitialMargin  string              `json:"totalPositionInitialMargin"`
	TotalOpenOrderInitialMargin string              `json:"totalOpenOrderInitialMargin"`
	TotalCrossWalletBalance     string              `json:"totalCrossWalletBalance"`
	TotalCrossUnPnl             string              `json:"totalCrossUnPnl"`
	AvailableBalance            string              `json:"availableBalance"`
	MaxWithdrawAmount           string              `json:"maxWithdrawAmount"`
	Assets                      []AccountAssetV3    `json:"assets"`
	Positions                   []AccountPositionV3 `json:"positions"`
}

// AccountAssetV3 reports account information for a single margin asset.
type AccountAssetV3 struct {
	Asset                  string `json:"asset"`
	WalletBalance          string `json:"walletBalance"`
	UnrealizedProfit       string `json:"unrealizedProfit"`
	MarginBalance          string `json:"marginBalance"`
	MaintMargin            string `json:"maintMargin"`
	InitialMargin          string `json:"initialMargin"`
	PositionInitialMargin  string `json:"positionInitialMargin"`
	OpenOrderInitialMargin string `json:"openOrderInitialMargin"`
	CrossWalletBalance     string `json:"crossWalletBalance"`
	CrossUnPnl             string `json:"crossUnPnl"`
	AvailableBalance       string `json:"availableBalance"`
	MaxWithdrawAmount      string `json:"maxWithdrawAmount"`
	UpdateTime             int64  `json:"updateTime"`
}

// AccountPositionV3 is a position in the account-level snapshot.
type AccountPositionV3 struct {
	Symbol           string `json:"symbol"`
	PositionSide     string `json:"positionSide"`
	PositionAmt      string `json:"positionAmt"`
	UnrealizedProfit string `json:"unrealizedProfit"`
	IsolatedMargin   string `json:"isolatedMargin"`
	Notional         string `json:"notional"`
	IsolatedWallet   string `json:"isolatedWallet"`
	InitialMargin    string `json:"initialMargin"`
	MaintMargin      string `json:"maintMargin"`
	UpdateTime       int64  `json:"updateTime"`
}

// BalanceV3 contains a wallet balance and its available margin.
type BalanceV3 struct {
	AccountAlias       string `json:"accountAlias"`
	Asset              string `json:"asset"`
	Balance            string `json:"balance"`
	CrossWalletBalance string `json:"crossWalletBalance"`
	CrossUnPnl         string `json:"crossUnPnl"`
	AvailableBalance   string `json:"availableBalance"`
	MaxWithdrawAmount  string `json:"maxWithdrawAmount"`
	MarginAvailable    bool   `json:"marginAvailable"`
	UpdateTime         int64  `json:"updateTime"`
}

// PositionRiskV3 contains mark-to-market exposure for one symbol and side.
type PositionRiskV3 struct {
	Symbol                 string `json:"symbol"`
	PositionSide           string `json:"positionSide"`
	PositionAmt            string `json:"positionAmt"`
	EntryPrice             string `json:"entryPrice"`
	BreakEvenPrice         string `json:"breakEvenPrice"`
	MarkPrice              string `json:"markPrice"`
	UnrealizedProfit       string `json:"unRealizedProfit"`
	LiquidationPrice       string `json:"liquidationPrice"`
	IsolatedMargin         string `json:"isolatedMargin"`
	Notional               string `json:"notional"`
	MarginAsset            string `json:"marginAsset"`
	IsolatedWallet         string `json:"isolatedWallet"`
	InitialMargin          string `json:"initialMargin"`
	MaintMargin            string `json:"maintMargin"`
	PositionInitialMargin  string `json:"positionInitialMargin"`
	OpenOrderInitialMargin string `json:"openOrderInitialMargin"`
	ADL                    int64  `json:"adl"`
	BidNotional            string `json:"bidNotional"`
	AskNotional            string `json:"askNotional"`
	UpdateTime             int64  `json:"updateTime"`
}
