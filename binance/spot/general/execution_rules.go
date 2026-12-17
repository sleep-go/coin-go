package general

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ExecutionRulesFilter selects one symbol, multiple symbols, or a symbol status.
// Set at most one field. The zero value queries all symbols.
type ExecutionRulesFilter struct {
	Symbol       string
	Symbols      []string
	SymbolStatus string
}

// ExecutionRulesResponse contains the rules by Spot symbol.
type ExecutionRulesResponse struct {
	SymbolRules []SymbolExecutionRules `json:"symbolRules"`
}

// SymbolExecutionRules contains the execution rules for one symbol.
type SymbolExecutionRules struct {
	Symbol string          `json:"symbol"`
	Rules  []ExecutionRule `json:"rules"`
}

// ExecutionRule contains the rule type and any price-range multipliers.
// Decimal multipliers are returned as strings to preserve precision.
type ExecutionRule struct {
	RuleType         string `json:"ruleType"`
	BidLimitMultUp   string `json:"bidLimitMultUp"`
	BidLimitMultDown string `json:"bidLimitMultDown"`
	AskLimitMultUp   string `json:"askLimitMultUp"`
	AskLimitMultDown string `json:"askLimitMultDown"`
}

// GetExecutionRules queries the public Spot execution rules endpoint.
func GetExecutionRules(ctx context.Context, client *binance.Client, filter ExecutionRulesFilter) (*ExecutionRulesResponse, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/executionRules"}
	switch {
	case filter.Symbol != "":
		if len(filter.Symbols) != 0 || filter.SymbolStatus != "" {
			return nil, fmt.Errorf("binance: execution rules filters are mutually exclusive")
		}
		req.SetParam("symbol", filter.Symbol)
	case len(filter.Symbols) != 0:
		if filter.SymbolStatus != "" {
			return nil, fmt.Errorf("binance: execution rules filters are mutually exclusive")
		}
		symbols, err := json.Marshal(filter.Symbols)
		if err != nil {
			return nil, fmt.Errorf("binance: encode execution rule symbols: %w", err)
		}
		req.SetParam("symbols", string(symbols))
	case filter.SymbolStatus != "":
		req.SetParam("symbolStatus", filter.SymbolStatus)
	}
	resp, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ExecutionRulesResponse](resp)
}
