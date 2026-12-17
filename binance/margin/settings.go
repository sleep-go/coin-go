package margin

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// LeverageAdjustment is Binance's result for a requested cross margin leverage change.
type LeverageAdjustment struct {
	Success bool `json:"success"`
}

// SetCrossMaxLeverage changes the maximum leverage on an existing cross margin
// account. Supported values are 3, 5, and 10; account and regional eligibility
// and required margin levels are checked by Binance.
func SetCrossMaxLeverage(ctx context.Context, c *binance.Client, maxLeverage int64) (*LeverageAdjustment, error) {
	switch maxLeverage {
	case 3, 5, 10:
	default:
		return nil, fmt.Errorf("binance margin: max leverage must be 3, 5, or 10")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/max-leverage"}
	req.SetParam("maxLeverage", maxLeverage).SetNeedSign(true)
	return query[*LeverageAdjustment](ctx, c, req)
}

// IsolatedAccountChange reports whether an account setting change succeeded.
type IsolatedAccountChange struct {
	Success bool   `json:"success"`
	Symbol  string `json:"symbol"`
}

// EnableIsolatedAccount activates isolated margin for the specific symbol.
func EnableIsolatedAccount(ctx context.Context, c *binance.Client, symbol string) (*IsolatedAccountChange, error) {
	return setIsolatedAccount(ctx, c, symbol, http.MethodPost)
}

// DisableIsolatedAccount deactivates isolated margin for the specific symbol.
// Binance permits deactivation of a pair at most once every 24 hours.
func DisableIsolatedAccount(ctx context.Context, c *binance.Client, symbol string) (*IsolatedAccountChange, error) {
	return setIsolatedAccount(ctx, c, symbol, http.MethodDelete)
}

func setIsolatedAccount(ctx context.Context, c *binance.Client, symbol, method string) (*IsolatedAccountChange, error) {
	if strings.TrimSpace(symbol) == "" {
		return nil, fmt.Errorf("binance margin: symbol is required")
	}
	req := &binance.Request{Method: method, Path: "/sapi/v1/margin/isolated/account"}
	req.SetParam("symbol", symbol).SetNeedSign(true)
	return query[*IsolatedAccountChange](ctx, c, req)
}
