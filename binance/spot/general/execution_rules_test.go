package general_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/general"
)

func TestGetExecutionRules(t *testing.T) {
	for _, tc := range []struct {
		name      string
		filter    general.ExecutionRulesFilter
		key, want string
	}{
		{name: "all symbols"},
		{"single", general.ExecutionRulesFilter{Symbol: "BTCUSDT"}, "symbol", "BTCUSDT"},
		{"multiple", general.ExecutionRulesFilter{Symbols: []string{"BTCUSDT", "ETHUSDT"}}, "symbols", `["BTCUSDT","ETHUSDT"]`},
		{"by status", general.ExecutionRulesFilter{SymbolStatus: "TRADING"}, "symbolStatus", "TRADING"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v3/executionRules" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if tc.key == "" && len(q) != 0 || tc.key != "" && (len(q) != 1 || q.Get(tc.key) != tc.want) {
					t.Errorf("unexpected query: %v", q)
				}
				fmt.Fprint(w, `{"symbolRules":[{"symbol":"BTCUSDT","rules":[{"ruleType":"PRICE_RANGE","bidLimitMultUp":"1.0001000000000001"}]}]}`)
			}))
			defer s.Close()
			reply, err := general.GetExecutionRules(context.Background(), binance.NewClient("", "", s.URL), tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			if len(reply.SymbolRules) != 1 || len(reply.SymbolRules[0].Rules) != 1 || reply.SymbolRules[0].Rules[0].BidLimitMultUp != "1.0001000000000001" {
				t.Fatalf("wrong response: %+v", reply)
			}
		})
	}
}

func TestGetExecutionRulesRejectsMixedFilters(t *testing.T) {
	// The nil client verifies that conflicting filters are rejected before using the transport.
	if _, err := general.GetExecutionRules(context.Background(), nil, general.ExecutionRulesFilter{Symbol: "BTCUSDT", SymbolStatus: "TRADING"}); err == nil {
		t.Fatal("expected filter error")
	}
}
