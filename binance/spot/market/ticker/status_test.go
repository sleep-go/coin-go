package ticker_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/market/ticker"
)

func TestRESTTickerSymbolStatus(t *testing.T) {
	symbols := []string{"BTCUSDT", "ETHUSDT"}
	wireSymbols := `["BTCUSDT","ETHUSDT"]`
	for _, test := range []struct {
		path string
		want url.Values
		call func(context.Context, *binance.Client, ticker.RESTOptions) error
	}{
		{"/api/v3/ticker/24hr", url.Values{"symbols": {wireSymbols}, "type": {"MINI"}}, func(ctx context.Context, c *binance.Client, o ticker.RESTOptions) error {
			items, err := ticker.NewHr24WithOptions(c, symbols, "MINI", o).Call(ctx)
			if err == nil && (len(items) != 1 || items[0].Symbol != "BTCUSDT") {
				return fmt.Errorf("unexpected 24h response %v", items)
			}
			return err
		}},
		{"/api/v3/ticker/tradingDay", url.Values{"symbols": {wireSymbols}, "type": {"FULL"}}, func(ctx context.Context, c *binance.Client, o ticker.RESTOptions) error {
			items, err := ticker.NewTradingDayWithOptions(c, symbols, "", "FULL", o).Call(ctx)
			if err == nil && (len(items) != 1 || items[0].Symbol != "BTCUSDT") {
				return fmt.Errorf("unexpected trading day response %v", items)
			}
			return err
		}},
		{"/api/v3/ticker/price", url.Values{}, func(ctx context.Context, c *binance.Client, o ticker.RESTOptions) error {
			items, err := ticker.NewPriceWithOptions(c, nil, o).Call(ctx)
			if err == nil && (len(items) != 1 || items[0].Price != "123.45") {
				return fmt.Errorf("unexpected price response %v", items)
			}
			return err
		}},
		{"/api/v3/ticker/bookTicker", url.Values{"symbols": {wireSymbols}}, func(ctx context.Context, c *binance.Client, o ticker.RESTOptions) error {
			items, err := ticker.NewBookTickerWithOptions(c, symbols, o).Call(ctx)
			if err == nil && (len(items) != 1 || items[0].BidPrice != "123.44") {
				return fmt.Errorf("unexpected book ticker response %v", items)
			}
			return err
		}},
		{"/api/v3/ticker", url.Values{"symbols": {wireSymbols}, "type": {"FULL"}}, func(ctx context.Context, c *binance.Client, o ticker.RESTOptions) error {
			items, err := ticker.NewTickerWithOptions(c, symbols, "FULL", o).Call(ctx)
			if err == nil && (len(items) != 1 || items[0].Symbol != "BTCUSDT") {
				return fmt.Errorf("unexpected rolling ticker response %v", items)
			}
			return err
		}},
	} {
		t.Run(test.path, func(t *testing.T) {
			test.want.Set("symbolStatus", "TRADING")
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != test.path || !reflect.DeepEqual(r.URL.Query(), test.want) {
					t.Errorf("got %s %s; want GET %s?%s", r.Method, r.URL, test.path, test.want.Encode())
				}
				if r.Header.Get("X-MBX-APIKEY") != "" {
					t.Error("public ticker request requires no credentials")
				}
				_, _ = w.Write([]byte(`[{"symbol":"BTCUSDT","price":"123.45","bidPrice":"123.44"}]`))
			}))
			t.Cleanup(s.Close)
			c := binance.NewClient("", "", s.URL)
			if err := test.call(context.Background(), c, ticker.RESTOptions{SymbolStatus: "TRADING"}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestRESTTickerExplicitOptionalParams(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("symbolStatus") {
			t.Error("zero options must omit symbolStatus")
		}
		switch r.URL.Path {
		case "/api/v3/ticker/tradingDay":
			if q.Get("timeZone") != "+05:45" {
				t.Errorf("timezone %q", q.Get("timeZone"))
			}
		case "/api/v3/ticker":
			if q.Get("windowSize") != "3h" {
				t.Errorf("window size %q", q.Get("windowSize"))
			}
		default:
			t.Errorf("unexpected URL %s", r.URL)
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("", "", s.URL)
	ctx := context.Background()
	if _, err := ticker.NewTradingDay(c, []string{"BTCUSDT"}, "+05:45", "MINI").Call(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := ticker.NewTicker(c, []string{"BTCUSDT"}, "FULL").SetHour(3).Call(ctx); err != nil {
		t.Fatal(err)
	}
}
