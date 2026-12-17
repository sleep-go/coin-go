package general_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/general"
)

func TestExchangeInfoFilter(t *testing.T) {
	off := false
	on := true
	for _, tt := range []struct {
		name   string
		filter general.ExchangeInfoFilter
		want   url.Values
	}{
		{"show false", general.ExchangeInfoFilter{Symbol: "BTCUSDT", ShowPermissionSets: &off}, url.Values{"symbol": {"BTCUSDT"}, "showPermissionSets": {"false"}}},
		{"permissions and status", general.ExchangeInfoFilter{Permissions: []string{"MARGIN", "LEVERAGED"}, ShowPermissionSets: &on, SymbolStatus: "TRADING"}, url.Values{"permissions": {`["MARGIN","LEVERAGED"]`}, "symbolStatus": {"TRADING"}, "showPermissionSets": {"true"}}},
		{"symbols", general.ExchangeInfoFilter{Symbols: []string{"BTCUSDT", `name"withquote`}}, url.Values{"symbols": {`["BTCUSDT","name\"withquote"]`}}},
		{"defaults", general.ExchangeInfoFilter{}, url.Values{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/v3/exchangeInfo" || r.Method != http.MethodGet || !reflect.DeepEqual(r.URL.Query(), tt.want) {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.String())
				}
				fmt.Fprint(w, `{"symbols":[{"symbol":"BTCUSDT","opoAllowed":true,"amendAllowed":true,"pegInstructionsAllowed":true,"marketQuoteNotionalLimitAllowed":true,"limitQuoteNotionalLimitAllowed":true}]}`)
			}))
			defer s.Close()
			o, err := general.GetExchangeInfo(context.Background(), binance.NewClient("", "", s.URL), tt.filter)
			if err != nil || o == nil || len(o.Symbols) != 1 {
				t.Fatalf("unexpected result: %v", err)
			}
			info := o.Symbols[0]
			if !info.OpoAllowed || !info.AmendAllowed || !info.PegInstructionsAllowed || !info.MarketQuoteNotionalLimitAllowed || !info.LimitQuoteNotionalLimitAllowed {
				t.Error("new capability flags were not decoded")
			}
		})
	}
}

func TestExchangeInfoRejectsIncompatibleFilters(t *testing.T) {
	for _, f := range []general.ExchangeInfoFilter{
		{Symbol: "BTCUSDT", Symbols: []string{"ETHUSDT"}},
		{Symbol: "BTCUSDT", Permissions: []string{"SPOT"}},
		{Symbols: []string{"ETHUSDT"}, SymbolStatus: "TRADING"},
	} {
		if _, err := general.GetExchangeInfo(context.Background(), nil, f); err == nil {
			t.Fatalf("accepted incompatible filters: %+v", f)
		}
	}
}

func TestLegacyExchangeInfoEncodesSymbolList(t *testing.T) {
	want := []string{"BTCUSDT", `escaped"quote`}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got []string
		if err := json.Unmarshal([]byte(r.URL.Query().Get("symbols")), &got); err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("invalid JSON symbol list: %v, %v", got, err)
		}
		fmt.Fprint(w, `{"symbols":[]}`)
	}))
	defer s.Close()
	if _, err := general.NewExchangeInfo(binance.NewClient("", "", s.URL), want, nil).Call(context.Background()); err != nil {
		t.Fatal(err)
	}
}
