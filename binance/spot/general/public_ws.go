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

// ExchangeInfoResult is Spot exchange metadata returned by WSExchangeInfo.
type ExchangeInfoResult = ExchangeInfoResponse

// WSExchangeInfo queries current Spot exchange metadata.
func WSExchangeInfo(ctx context.Context, c *binance.Client, f ExchangeInfoFilter) (*ExchangeInfoResult, error) {
	req := &binance.Request{Path: "exchangeInfo"}
	if err := f.apply(req); err != nil {
		return nil, err
	}
	return wsjson.Result[*ExchangeInfoResult](ctx, c, req)
}
