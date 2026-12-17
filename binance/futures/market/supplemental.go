package market

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ADLRisk contains the USDⓈ-M auto-deleveraging risk.
type ADLRisk struct {
	Symbol     string `json:"symbol"`
	AdlRisk    string `json:"adlRisk"`
	UpdateTime int64  `json:"updateTime"`
}

// BasisPoint contains the USDⓈ-M basis point result.
type BasisPoint struct {
	IndexPrice          string `json:"indexPrice"`
	ContractType        string `json:"contractType"`
	BasisRate           string `json:"basisRate"`
	FuturesPrice        string `json:"futuresPrice"`
	AnnualizedBasisRate string `json:"annualizedBasisRate"`
	Basis               string `json:"basis"`
	Pair                string `json:"pair"`
	Timestamp           int64  `json:"timestamp"`
}

// InsuranceFund contains the USDⓈ-M insurance fund result.
type InsuranceFund struct {
	Symbols []string         `json:"symbols"`
	Assets  []InsuranceAsset `json:"assets"`
}

// InsuranceAsset contains the USDⓈ-M insurance asset result.
type InsuranceAsset struct {
	Asset         string `json:"asset"`
	MarginBalance string `json:"marginBalance"`
	UpdateTime    int64  `json:"updateTime"`
}

// RPIDepth contains the USDⓈ-M retail price improvement depth.
type RPIDepth struct {
	LastUpdateID    int64      `json:"lastUpdateId"`
	EventTime       int64      `json:"E"`
	TransactionTime int64      `json:"T"`
	Bids            [][]string `json:"bids"`
	Asks            [][]string `json:"asks"`
}

// TradingSchedule contains the USDⓈ-M trading schedule result.
type TradingSchedule struct {
	UpdateTime      int64                      `json:"updateTime"`
	MarketSchedules map[string]TradingSessions `json:"marketSchedules"`
}

// TradingSessions contains the USDⓈ-M trading sessions result.
type TradingSessions struct {
	Sessions []TradingSession `json:"sessions"`
}

// TradingSession contains the USDⓈ-M trading session result.
type TradingSession struct {
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
	Type      string `json:"type"`
}

// GetADLRisks calls GET /fapi/v1/symbolAdlRisk.
func GetADLRisks(ctx context.Context, c *binance.Client) ([]ADLRisk, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/symbolAdlRisk"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]ADLRisk](resp)
}

// GetSymbolADLRisk calls GET /fapi/v1/symbolAdlRisk.
func GetSymbolADLRisk(ctx context.Context, c *binance.Client, symbol string) (*ADLRisk, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/symbolAdlRisk"}
	req.SetParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ADLRisk](resp)
}

// GetBasis calls GET /futures/data/basis.
func GetBasis(ctx context.Context, c *binance.Client, pair string, contractType string, period string, limit int64, startTime int64, endTime int64) ([]BasisPoint, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/futures/data/basis"}
	req.SetParam("pair", pair)
	req.SetParam("contractType", contractType)
	req.SetParam("period", period)
	req.SetOptionalParam("limit", limit)
	req.SetOptionalParam("startTime", startTime)
	req.SetOptionalParam("endTime", endTime)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]BasisPoint](resp)
}

// GetInsuranceFunds returns all insurance fund snapshots.
func GetInsuranceFunds(ctx context.Context, c *binance.Client) ([]InsuranceFund, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/insuranceBalance"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]InsuranceFund](resp)
}

// GetSymbolInsuranceFund returns the insurance fund for one symbol.
func GetSymbolInsuranceFund(ctx context.Context, c *binance.Client, symbol string) (*InsuranceFund, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/insuranceBalance"}
	req.SetParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*InsuranceFund](resp)
}

// GetRPIDepth calls GET /fapi/v1/rpiDepth.
func GetRPIDepth(ctx context.Context, c *binance.Client, symbol string, limit int64) (*RPIDepth, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/rpiDepth"}
	req.SetParam("symbol", symbol)
	req.SetOptionalParam("limit", limit)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*RPIDepth](resp)
}

// GetTradingSchedule returns sessions grouped by market.
func GetTradingSchedule(ctx context.Context, c *binance.Client) (*TradingSchedule, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/tradingSchedule"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*TradingSchedule](resp)
}
