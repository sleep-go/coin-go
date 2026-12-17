package account

import (
	"context"
	"encoding/json"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// AccountConfig contains the USDⓈ-M account config result.
type AccountConfig struct {
	FeeTier           int64 `json:"feeTier"`
	CanTrade          bool  `json:"canTrade"`
	CanDeposit        bool  `json:"canDeposit"`
	CanWithdraw       bool  `json:"canWithdraw"`
	DualSidePosition  bool  `json:"dualSidePosition"`
	UpdateTime        int64 `json:"updateTime"`
	MultiAssetsMargin bool  `json:"multiAssetsMargin"`
	TradeGroupID      int64 `json:"tradeGroupId"`
}

// SymbolConfig contains the USDⓈ-M symbol config result.
type SymbolConfig struct {
	Symbol           string `json:"symbol"`
	MarginType       string `json:"marginType"`
	IsAutoAddMargin  bool   `json:"isAutoAddMargin"`
	Leverage         int64  `json:"leverage"`
	MaxNotionalValue string `json:"maxNotionalValue"`
}

// CommissionRate contains the USDⓈ-M commission rate result.
type CommissionRate struct {
	Symbol              string `json:"symbol"`
	MakerCommissionRate string `json:"makerCommissionRate"`
	TakerCommissionRate string `json:"takerCommissionRate"`
	RpiCommissionRate   string `json:"rpiCommissionRate"`
}

// MultiAssetsMode contains the USDⓈ-M multi assets mode result.
type MultiAssetsMode struct {
	MultiAssetsMargin bool `json:"multiAssetsMargin"`
}

// PositionMode contains the USDⓈ-M position mode result.
type PositionMode struct {
	DualSidePosition bool `json:"dualSidePosition"`
}

// FeeBurn contains the USDⓈ-M fee burn result.
type FeeBurn struct {
	FeeBurn bool `json:"feeBurn"`
}

// OrderRateLimit contains the USDⓈ-M order rate limit result.
type OrderRateLimit struct {
	RateLimitType string `json:"rateLimitType"`
	Interval      string `json:"interval"`
	IntervalNum   int64  `json:"intervalNum"`
	Limit         int64  `json:"limit"`
}

// FeeBurnResult contains the USDⓈ-M fee burn result result.
type FeeBurnResult struct {
	Code int64  `json:"code"`
	Msg  string `json:"msg"`
}

// PortfolioMarginInfo contains the USDⓈ-M portfolio margin info result.
type PortfolioMarginInfo struct {
	MaxWithdrawAmountUSD string `json:"maxWithdrawAmountUSD"`
	Asset                string `json:"asset"`
	MaxWithdrawAmount    string `json:"maxWithdrawAmount"`
}

// TradingStatus contains the USDⓈ-M trading status result.
type TradingStatus struct {
	Indicators map[string][]TradingIndicator `json:"indicators"`
	UpdateTime int64                         `json:"updateTime"`
}

// TradingIndicator contains the USDⓈ-M trading indicator result.
type TradingIndicator struct {
	IsLocked           bool        `json:"isLocked"`
	PlannedRecoverTime int64       `json:"plannedRecoverTime"`
	Indicator          string      `json:"indicator"`
	Value              json.Number `json:"value"`
	TriggerValue       json.Number `json:"triggerValue"`
}

// LeverageBracket contains the USDⓈ-M leverage bracket result.
type LeverageBracket struct {
	Symbol       string      `json:"symbol"`
	NotionalCoef json.Number `json:"notionalCoef"`
	Brackets     []Bracket   `json:"brackets"`
}

// Bracket contains the USDⓈ-M bracket result.
type Bracket struct {
	Bracket          int64       `json:"bracket"`
	InitialLeverage  int64       `json:"initialLeverage"`
	NotionalCap      int64       `json:"notionalCap"`
	NotionalFloor    int64       `json:"notionalFloor"`
	MaintMarginRatio json.Number `json:"maintMarginRatio"`
	Cum              json.Number `json:"cum"`
}

// GetAccountConfig calls GET /fapi/v1/accountConfig.
func GetAccountConfig(ctx context.Context, c *binance.Client) (*AccountConfig, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/accountConfig"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*AccountConfig](resp)
}

// GetSymbolConfig calls GET /fapi/v1/symbolConfig.
func GetSymbolConfig(ctx context.Context, c *binance.Client, symbol string) ([]SymbolConfig, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/symbolConfig"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]SymbolConfig](resp)
}

// GetCommissionRate calls GET /fapi/v1/commissionRate.
func GetCommissionRate(ctx context.Context, c *binance.Client, symbol string) (*CommissionRate, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/commissionRate"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*CommissionRate](resp)
}

// GetMultiAssetsMode calls GET /fapi/v1/multiAssetsMargin.
func GetMultiAssetsMode(ctx context.Context, c *binance.Client) (*MultiAssetsMode, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/multiAssetsMargin"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*MultiAssetsMode](resp)
}

// GetPositionMode calls GET /fapi/v1/positionSide/dual.
func GetPositionMode(ctx context.Context, c *binance.Client) (*PositionMode, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/positionSide/dual"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*PositionMode](resp)
}

// GetFeeBurn calls GET /fapi/v1/feeBurn.
func GetFeeBurn(ctx context.Context, c *binance.Client) (*FeeBurn, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/feeBurn"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*FeeBurn](resp)
}

// SetFeeBurn changes the BNB fee deduction setting for futures trades.
func SetFeeBurn(ctx context.Context, c *binance.Client, feeBurn bool) (*FeeBurnResult, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/feeBurn"}
	req.SetNeedSign(true)
	req.SetParam("feeBurn", feeBurn)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*FeeBurnResult](resp)
}

// GetOrderRateLimits calls GET /fapi/v1/rateLimit/order.
func GetOrderRateLimits(ctx context.Context, c *binance.Client) ([]OrderRateLimit, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/rateLimit/order"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]OrderRateLimit](resp)
}

// GetPortfolioMarginInfo calls GET /fapi/v1/pmAccountInfo.
func GetPortfolioMarginInfo(ctx context.Context, c *binance.Client, asset string) (*PortfolioMarginInfo, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/pmAccountInfo"}
	req.SetNeedSign(true)
	req.SetParam("asset", asset)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*PortfolioMarginInfo](resp)
}

// GetTradingStatus queries quantitative limits by symbol or account.
func GetTradingStatus(ctx context.Context, c *binance.Client, symbol string) (*TradingStatus, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/apiTradingStatus"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*TradingStatus](resp)
}

// GetLeverageBrackets calls GET /fapi/v1/leverageBracket.
func GetLeverageBrackets(ctx context.Context, c *binance.Client) ([]LeverageBracket, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/leverageBracket"}
	req.SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]LeverageBracket](resp)
}

// GetSymbolLeverageBrackets calls GET /fapi/v1/leverageBracket.
func GetSymbolLeverageBrackets(ctx context.Context, c *binance.Client, symbol string) (*LeverageBracket, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/leverageBracket"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*LeverageBracket](resp)
}
