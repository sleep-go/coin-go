package margin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// HistoryPageFilter holds optional Unix-millisecond bounds and pagination.
type HistoryPageFilter struct {
	StartTime, EndTime, Current, Size int64
}

func (f HistoryPageFilter) apply(req *binance.Request) {
	addTradeWindow(req, f.StartTime, f.EndTime, 0)
	req.SetOptionalParam("current", f.Current).SetOptionalParam("size", f.Size)
}

// GetForceLiquidations lists forced liquidation records newest first. An empty
// isolated symbol queries cross margin.
func GetForceLiquidations(ctx context.Context, c *binance.Client, f HistoryPageFilter, isolatedSymbol string) (*ForcedLiquidations, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/forceLiquidationRec"}
	f.apply(req)
	req.SetOptionalParam("isolatedSymbol", isolatedSymbol)
	return query[*ForcedLiquidations](ctx, c, req.SetNeedSign(true))
}

// ManualLiquidationType selects a cross or isolated margin position.
type ManualLiquidationType string

const (
	LiquidateCross    ManualLiquidationType = "MARGIN"
	LiquidateIsolated ManualLiquidationType = "ISOLATED"
)

// SubmitManualLiquidation requests an account liquidation. Binance supports
// cross margin Classic/Pro; isolated margin is restricted by region and requires
// a symbol. The SDK never retries this request.
func SubmitManualLiquidation(ctx context.Context, c *binance.Client, t ManualLiquidationType, symbol string) (*Liability, error) {
	if t != LiquidateCross && t != LiquidateIsolated {
		return nil, fmt.Errorf("binance margin: liquidation type must be MARGIN or ISOLATED")
	}
	if t == LiquidateIsolated && strings.TrimSpace(symbol) == "" {
		return nil, fmt.Errorf("binance margin: isolated liquidation requires a symbol")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/manual-liquidation"}
	req.SetParam("type", t).SetOptionalParam("symbol", symbol)
	return query[*Liability](ctx, c, req.SetNeedSign(true))
}

// GetExchangeableLiabilities lists eligible small liability assets without
// performing an exchange.
func GetExchangeableLiabilities(ctx context.Context, c *binance.Client) ([]Liability, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/exchange-small-liability"}
	return query[[]Liability](ctx, c, req.SetNeedSign(true))
}

// ExchangeSmallLiabilities requests the conversion of one to ten eligible
// liability assets. Binance limits conversion to amounts valued under 10 USDT
// and permits at most one conversion every six hours.
func ExchangeSmallLiabilities(ctx context.Context, c *binance.Client, assets []string) error {
	if len(assets) == 0 || len(assets) > 10 {
		return fmt.Errorf("binance margin: one to ten liability assets are required")
	}
	for _, asset := range assets {
		if strings.TrimSpace(asset) == "" || strings.Contains(asset, ",") {
			return fmt.Errorf("binance margin: invalid asset")
		}
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/exchange-small-liability"}
	req.SetParam("assetNames", strings.Join(assets, ",")).SetNeedSign(true)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, err = utils.ParseHttpResponse[struct{}](resp)
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// GetSmallLiabilityHistory queries a conversion history page. Defaults of 1
// and 10 are sent for unspecified page and size as required by Binance.
func GetSmallLiabilityHistory(ctx context.Context, c *binance.Client, f HistoryPageFilter) (*SmallLiabilityHistory, error) {
	if f.Current == 0 {
		f.Current = 1
	}
	if f.Size == 0 {
		f.Size = 10
	}
	if f.Current < 1 || f.Size < 1 || f.Size > 100 {
		return nil, fmt.Errorf("binance margin: invalid small liability history page")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/exchange-small-liability-history"}
	f.apply(req)
	return query[*SmallLiabilityHistory](ctx, c, req.SetNeedSign(true))
}

// GetLiquidationLoan returns liquidation loan balance and amount repaid.
func GetLiquidationLoan(ctx context.Context, c *binance.Client) (*LiquidationLoan, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/liquidation-loan"}
	return query[*LiquidationLoan](ctx, c, req.SetNeedSign(true))
}

// RepayLiquidationLoan requests a repayment with an explicit positive decimal
// amount. Check repayment history before retrying an ambiguous response.
func RepayLiquidationLoan(ctx context.Context, c *binance.Client, asset, amount string) (*LiquidationRepayment, error) {
	if strings.TrimSpace(asset) == "" || !decimalPattern.MatchString(amount) || strings.Trim(amount, "0.") == "" {
		return nil, fmt.Errorf("binance margin: asset and positive decimal amount are required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/liquidation-loan/repay"}
	req.SetParam("asset", asset).SetParam("amount", amount)
	return query[*LiquidationRepayment](ctx, c, req.SetNeedSign(true))
}

// GetLiquidationRepaymentHistory returns successful and pending repayments.
// Binance limits this history to the past 90 days.
func GetLiquidationRepaymentHistory(ctx context.Context, c *binance.Client, f HistoryPageFilter) (*LiquidationRepayments, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/liquidation-loan/repay-history"}
	f.apply(req)
	return query[*LiquidationRepayments](ctx, c, req.SetNeedSign(true))
}

// ForcedLiquidations describes a Binance forced liquidations.
type ForcedLiquidations struct {
	Rows  []ForcedLiquidation `json:"rows"`
	Total int64               `json:"total"`
}

// ForcedLiquidation describes a Binance forced liquidation.
type ForcedLiquidation struct {
	AvgPrice    string `json:"avgPrice"`
	ExecutedQty string `json:"executedQty"`
	OrderID     int64  `json:"orderId"`
	Price       string `json:"price"`
	Qty         string `json:"qty"`
	Side        string `json:"side"`
	Symbol      string `json:"symbol"`
	TimeInForce string `json:"timeInForce"`
	IsIsolated  bool   `json:"isIsolated"`
	UpdatedTime int64  `json:"updatedTime"`
}

// Liability describes a Binance liability.
type Liability struct {
	Asset          string      `json:"asset"`
	Interest       string      `json:"interest"`
	Principal      string      `json:"principal"`
	LiabilityAsset string      `json:"liabilityAsset"`
	LiabilityQty   json.Number `json:"liabilityQty"`
}

// SmallLiabilityHistory describes a Binance small liability history.
type SmallLiabilityHistory struct {
	Rows  []SmallLiabilityExchange `json:"rows"`
	Total int64                    `json:"total"`
}

// SmallLiabilityExchange describes a Binance small liability exchange.
type SmallLiabilityExchange struct {
	Asset        string `json:"asset"`
	Amount       string `json:"amount"`
	TargetAsset  string `json:"targetAsset"`
	TargetAmount string `json:"targetAmount"`
	BizType      string `json:"bizType"`
	Timestamp    int64  `json:"timestamp"`
}

// LiquidationLoan describes a Binance liquidation loan.
type LiquidationLoan struct {
	Asset           string `json:"asset"`
	Amount          string `json:"amount"`
	RepaidAmount    string `json:"repaidAmount"`
	RemainingAmount string `json:"remainingAmount"`
}

// LiquidationRepayment describes a Binance liquidation repayment.
type LiquidationRepayment struct {
	RepayID    int64  `json:"repayId"`
	Asset      string `json:"asset"`
	Amount     string `json:"amount"`
	Status     string `json:"status"`
	CreateTime int64  `json:"createTime"`
}

// LiquidationRepayments describes a Binance liquidation repayments.
type LiquidationRepayments struct {
	Rows  []LiquidationRepayment `json:"rows"`
	Total int64                  `json:"total"`
}
