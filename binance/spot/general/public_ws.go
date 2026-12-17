package general

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/wsjson"
)

// WSPing checks that the Spot JSON WebSocket API answers requests.
func WSPing(ctx context.Context, c *binance.Client) error {
	_, err := wsjson.Result[struct{}](ctx, c, &binance.Request{Path: "ping"})
	return err
}

// WSServerTime returns server time in the configured WebSocket time unit
// (milliseconds by default).
func WSServerTime(ctx context.Context, c *binance.Client) (int64, error) {
	result, err := wsjson.Result[timeResponse](ctx, c, &binance.Request{Path: "time"})
	return result.ServerTime, err
}

// WSExecutionRules queries the public Spot WebSocket execution rules.
func WSExecutionRules(ctx context.Context, c *binance.Client, f ExecutionRulesFilter) (*ExecutionRulesResponse, error) {
	req := &binance.Request{Path: "executionRules"}
	switch {
	case f.Symbol != "":
		if len(f.Symbols) > 0 || f.SymbolStatus != "" {
			return nil, fmt.Errorf("binance: execution rules filters are mutually exclusive")
		}
		req.SetParam("symbol", f.Symbol)
	case len(f.Symbols) > 0:
		if f.SymbolStatus != "" {
			return nil, fmt.Errorf("binance: execution rules filters are mutually exclusive")
		}
		symbols, err := json.Marshal(f.Symbols)
		if err != nil {
			return nil, err
		}
		req.SetParam("symbols", string(symbols))
	case f.SymbolStatus != "":
		req.SetParam("symbolStatus", f.SymbolStatus)
	}
	return wsjson.Result[*ExecutionRulesResponse](ctx, c, req)
}

// ExchangeInfoFilter selects public Spot exchange metadata over WebSocket.
type ExchangeInfoFilter struct {
	Symbol             string
	Symbols            []string
	Permissions        []string
	ShowPermissionSets *bool
	SymbolStatus       string
}

// ExchangeInfoResult is Spot exchange metadata returned by WSExchangeInfo.
type ExchangeInfoResult = exchangeInfoResponse

// WSExchangeInfo queries current Spot exchange metadata.
func WSExchangeInfo(ctx context.Context, c *binance.Client, f ExchangeInfoFilter) (*ExchangeInfoResult, error) {
	if f.Symbol != "" && (len(f.Symbols) > 0 || len(f.Permissions) > 0 || f.SymbolStatus != "") ||
		len(f.Symbols) > 0 && (len(f.Permissions) > 0 || f.SymbolStatus != "") {
		return nil, fmt.Errorf("binance: exchangeInfo filters are mutually exclusive")
	}
	req := (&binance.Request{Path: "exchangeInfo"}).SetOptionalParam("symbol", f.Symbol).SetOptionalParam("symbolStatus", f.SymbolStatus)
	for field, values := range map[string][]string{"symbols": f.Symbols, "permissions": f.Permissions} {
		if len(values) == 0 {
			continue
		}
		value, err := json.Marshal(values)
		if err != nil {
			return nil, err
		}
		req.SetParam(field, string(value))
	}
	if f.ShowPermissionSets != nil {
		req.SetParam("showPermissionSets", *f.ShowPermissionSets)
	}
	return wsjson.Result[*ExchangeInfoResult](ctx, c, req)
}
