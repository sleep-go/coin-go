package account

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// AccountV2 contains the USDⓈ-M account v2 result.
type AccountV2 struct {
	FeeTier                     int64               `json:"feeTier"`
	FeeBurn                     bool                `json:"feeBurn"`
	CanTrade                    bool                `json:"canTrade"`
	CanDeposit                  bool                `json:"canDeposit"`
	CanWithdraw                 bool                `json:"canWithdraw"`
	UpdateTime                  int64               `json:"updateTime"`
	MultiAssetsMargin           bool                `json:"multiAssetsMargin"`
	TradeGroupID                int64               `json:"tradeGroupId"`
	TotalInitialMargin          string              `json:"totalInitialMargin"`
	TotalMaintMargin            string              `json:"totalMaintMargin"`
	TotalWalletBalance          string              `json:"totalWalletBalance"`
	TotalUnrealizedProfit       string              `json:"totalUnrealizedProfit"`
	TotalMarginBalance          string              `json:"totalMarginBalance"`
	TotalPositionInitialMargin  string              `json:"totalPositionInitialMargin"`
	TotalOpenOrderInitialMargin string              `json:"totalOpenOrderInitialMargin"`
	TotalCrossWalletBalance     string              `json:"totalCrossWalletBalance"`
	TotalCrossUnPnL             string              `json:"totalCrossUnPnl"`
	AvailableBalance            string              `json:"availableBalance"`
	MaxWithdrawAmount           string              `json:"maxWithdrawAmount"`
	Assets                      []AccountAssetV2    `json:"assets"`
	Positions                   []AccountPositionV2 `json:"positions"`
}

// AccountAssetV2 contains the USDⓈ-M account asset v2 result.
type AccountAssetV2 struct {
	Asset                  string `json:"asset"`
	WalletBalance          string `json:"walletBalance"`
	UnrealizedProfit       string `json:"unrealizedProfit"`
	MarginBalance          string `json:"marginBalance"`
	MaintMargin            string `json:"maintMargin"`
	InitialMargin          string `json:"initialMargin"`
	PositionInitialMargin  string `json:"positionInitialMargin"`
	OpenOrderInitialMargin string `json:"openOrderInitialMargin"`
	CrossWalletBalance     string `json:"crossWalletBalance"`
	CrossUnPnL             string `json:"crossUnPnl"`
	AvailableBalance       string `json:"availableBalance"`
	MaxWithdrawAmount      string `json:"maxWithdrawAmount"`
	MarginAvailable        bool   `json:"marginAvailable"`
	UpdateTime             int64  `json:"updateTime"`
}

// AccountPositionV2 contains the USDⓈ-M account position v2 result.
type AccountPositionV2 struct {
	Symbol                 string `json:"symbol"`
	InitialMargin          string `json:"initialMargin"`
	MaintMargin            string `json:"maintMargin"`
	UnrealizedProfit       string `json:"unrealizedProfit"`
	PositionInitialMargin  string `json:"positionInitialMargin"`
	OpenOrderInitialMargin string `json:"openOrderInitialMargin"`
	Leverage               string `json:"leverage"`
	Isolated               bool   `json:"isolated"`
	EntryPrice             string `json:"entryPrice"`
	MaxNotional            string `json:"maxNotional"`
	BidNotional            string `json:"bidNotional"`
	AskNotional            string `json:"askNotional"`
	PositionSide           string `json:"positionSide"`
	PositionAmt            string `json:"positionAmt"`
	UpdateTime             int64  `json:"updateTime"`
}

// PositionRiskV2 contains the USDⓈ-M position risk v2 result.
type PositionRiskV2 struct {
	EntryPrice       string `json:"entryPrice"`
	BreakEvenPrice   string `json:"breakEvenPrice"`
	MarginType       string `json:"marginType"`
	IsAutoAddMargin  string `json:"isAutoAddMargin"`
	IsolatedMargin   string `json:"isolatedMargin"`
	Leverage         string `json:"leverage"`
	LiquidationPrice string `json:"liquidationPrice"`
	MarkPrice        string `json:"markPrice"`
	MaxNotionalValue string `json:"maxNotionalValue"`
	PositionAmt      string `json:"positionAmt"`
	Notional         string `json:"notional"`
	IsolatedWallet   string `json:"isolatedWallet"`
	Symbol           string `json:"symbol"`
	UnrealizedProfit string `json:"unRealizedProfit"`
	PositionSide     string `json:"positionSide"`
	UpdateTime       int64  `json:"updateTime"`
}

// BalanceV2 contains the USDⓈ-M balance v2 result.
type BalanceV2 struct {
	AccountAlias       string `json:"accountAlias"`
	Asset              string `json:"asset"`
	Balance            string `json:"balance"`
	CrossWalletBalance string `json:"crossWalletBalance"`
	CrossUnPnL         string `json:"crossUnPnl"`
	AvailableBalance   string `json:"availableBalance"`
	MaxWithdrawAmount  string `json:"maxWithdrawAmount"`
	MarginAvailable    bool   `json:"marginAvailable"`
	UpdateTime         int64  `json:"updateTime"`
}

// GetAccountV2 calls GET /fapi/v2/account.
func GetAccountV2(ctx context.Context, c *binance.Client) (*AccountV2, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v2/account"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*AccountV2](resp)
}

// GetBalancesV2 calls GET /fapi/v2/balance.
func GetBalancesV2(ctx context.Context, c *binance.Client) ([]BalanceV2, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v2/balance"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]BalanceV2](resp)
}

// GetPositionRiskV2 calls GET /fapi/v2/positionRisk.
func GetPositionRiskV2(ctx context.Context, c *binance.Client, symbol string) ([]PositionRiskV2, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v2/positionRisk"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]PositionRiskV2](resp)
}
