package trading

import (
	"context"
	"encoding/json"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// PositionModeResult contains the USDⓈ-M position mode result result.
type PositionModeResult struct {
	Code int64  `json:"code"`
	Msg  string `json:"msg"`
}

// LeverageResult contains the USDⓈ-M leverage result result.
type LeverageResult struct {
	Leverage         int64  `json:"leverage"`
	MaxNotionalValue string `json:"maxNotionalValue"`
	Symbol           string `json:"symbol"`
}

// MarginAdjustment contains the USDⓈ-M margin adjustment result.
type MarginAdjustment struct {
	Amount json.Number `json:"amount"`
	Code   int64       `json:"code"`
	Msg    string      `json:"msg"`
	Type   int64       `json:"type"`
}

// MarginChange contains the USDⓈ-M margin change result.
type MarginChange struct {
	Symbol       string `json:"symbol"`
	Type         int64  `json:"type"`
	DeltaType    string `json:"deltaType"`
	Amount       string `json:"amount"`
	Asset        string `json:"asset"`
	Time         int64  `json:"time"`
	PositionSide string `json:"positionSide"`
}

// ADLQuantile contains the USDⓈ-M adlquantile result.
type ADLQuantile struct {
	Symbol      string           `json:"symbol"`
	AdlQuantile map[string]int64 `json:"adlQuantile"`
}

// SetInitialLeverage changes the initial leverage of a USDⓈ-M position.
func SetInitialLeverage(ctx context.Context, c *binance.Client, symbol string, leverage int64) (*LeverageResult, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/leverage"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetParam("leverage", leverage)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*LeverageResult](resp)
}

// SetMarginType switches margin mode for a symbol.
func SetMarginType(ctx context.Context, c *binance.Client, symbol string, marginType string) (*PositionModeResult, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/marginType"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetParam("marginType", marginType)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*PositionModeResult](resp)
}

// SetMultiAssetsMode changes the multi-assets setting for the account.
func SetMultiAssetsMode(ctx context.Context, c *binance.Client, multiAssetsMargin bool) (*PositionModeResult, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/multiAssetsMargin"}
	req.SetNeedSign(true)
	req.SetParam("multiAssetsMargin", multiAssetsMargin)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*PositionModeResult](resp)
}

// SetPositionMode switches between hedge mode and one-way mode.
func SetPositionMode(ctx context.Context, c *binance.Client, dualSidePosition bool) (*PositionModeResult, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/positionSide/dual"}
	req.SetNeedSign(true)
	req.SetParam("dualSidePosition", dualSidePosition)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*PositionModeResult](resp)
}

// GetADLQuantiles calls GET /fapi/v1/adlQuantile.
func GetADLQuantiles(ctx context.Context, c *binance.Client, symbol string) ([]ADLQuantile, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/adlQuantile"}
	req.SetNeedSign(true)
	req.SetOptionalParam("symbol", symbol)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]ADLQuantile](resp)
}

// GetMarginChanges calls GET /fapi/v1/positionMargin/history.
func GetMarginChanges(ctx context.Context, c *binance.Client, symbol string, action int64, startTime int64, endTime int64, limit int64) ([]MarginChange, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/fapi/v1/positionMargin/history"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetOptionalParam("type", action)
	req.SetOptionalParam("startTime", startTime)
	req.SetOptionalParam("endTime", endTime)
	req.SetOptionalParam("limit", limit)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]MarginChange](resp)
}

// ModifyIsolatedMargin adds (action 1) or removes (action 2) isolated margin.
func ModifyIsolatedMargin(ctx context.Context, c *binance.Client, symbol string, amount string, action int64, positionSide string) (*MarginAdjustment, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/positionMargin"}
	req.SetNeedSign(true)
	req.SetParam("symbol", symbol)
	req.SetParam("amount", amount)
	req.SetParam("type", action)
	req.SetOptionalParam("positionSide", positionSide)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*MarginAdjustment](resp)
}
