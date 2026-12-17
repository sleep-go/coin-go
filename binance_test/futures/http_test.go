//go:build integration

package futures_test

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/account"
	"github.com/sleep-go/coin-go/binance/futures/enums"
	"github.com/sleep-go/coin-go/binance/futures/general"
	"github.com/sleep-go/coin-go/binance/futures/market"
)

// The explicit opt-in never permits choosing a different host or enabling writes.
// https://developers.binance.com/en/docs/products/derivatives-trading-usds-futures/general-info
const demoFuturesURL = "https://demo-fapi.binance.com"

type demoReadOnlyTransport struct{}

func (demoReadOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method != http.MethodGet || r.URL.Scheme != "https" || r.URL.Host != "demo-fapi.binance.com" || r.URL.User != nil {
		return nil, errUnsafeDemoRequest
	}
	switch r.URL.EscapedPath() {
	case "/fapi/v1/time", "/fapi/v1/depth":
		if r.Header.Get("X-MBX-APIKEY") != "" || r.Header.Get("Authorization") != "" || r.URL.Query().Has("signature") {
			return nil, errUnsafeDemoRequest
		}
		return http.DefaultTransport.RoundTrip(r)
	case "/fapi/v3/account":
		if r.Header.Get("X-MBX-APIKEY") == "" || r.URL.Query().Get("signature") == "" {
			return nil, errUnsafeDemoRequest
		}
		return http.DefaultTransport.RoundTrip(r)
	default:
		return nil, errUnsafeDemoRequest
	}
}

type unsafeDemoRequest struct{}

func (unsafeDemoRequest) Error() string {
	return "USD-M integration suite only permits read-only demo endpoints"
}

var errUnsafeDemoRequest error = unsafeDemoRequest{}

func demoClient(t *testing.T, apiKey, secret string) *binance.Client {
	t.Helper()
	if os.Getenv("BINANCE_FUTURES_DEMO_SMOKE") != "1" {
		t.Skip("set BINANCE_FUTURES_DEMO_SMOKE=1 to test read-only demo API")
	}
	c := binance.NewClient(apiKey, secret, demoFuturesURL)
	c.HTTPClient = &http.Client{
		Timeout:       8 * time.Second,
		Transport:     demoReadOnlyTransport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return c
}

func TestDemoMarketData(t *testing.T) {
	c := demoClient(t, "", "")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if got, err := general.NewTime(c).Call(ctx); err != nil || got.ServerTime <= 0 {
		t.Fatalf("invalid server time: %v", err)
	}
	if got, err := market.NewDepth(c, "BTCUSDT", enums.Limit5).Call(ctx); err != nil || got.LastUpdateId <= 0 {
		t.Fatalf("invalid depth metadata: %v", err)
	}
}

func TestDemoAccountRead(t *testing.T) {
	if os.Getenv("COIN_GO_USDM_DEMO_ACCOUNT_READ") != "1" {
		t.Skip("set COIN_GO_USDM_DEMO_ACCOUNT_READ=1 separately for authenticated demo reads")
	}
	key, secret := os.Getenv("BINANCE_FUTURES_DEMO_API_KEY"), os.Getenv("BINANCE_FUTURES_DEMO_SECRET_KEY")
	if key == "" || secret == "" {
		t.Skip("requires demo-only USD-M credentials")
	}
	c := demoClient(t, key, secret)
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if got, err := account.GetAccountV3(ctx, c); err != nil || got.TotalWalletBalance == "" {
		t.Fatalf("invalid account response: %v", err)
	}
}

func TestDemoGuardRejectsUnsafeRequests(t *testing.T) {
	for _, input := range []struct{ method, url string }{
		{"GET", "https://fapi.binance.com/fapi/v1/time"},
		{"POST", demoFuturesURL + "/fapi/v1/order"},
		{"GET", demoFuturesURL + "/fapi/v1/order"},
		{"GET", "http://demo-fapi.binance.com/fapi/v1/time"},
		{"GET", demoFuturesURL + "/fapi%2Fv1/time"},
		{"GET", demoFuturesURL + "/fapi/v1/time?signature=fixture"},
		{"GET", demoFuturesURL + "/fapi/v3/account"},
	} {
		req, err := http.NewRequest(input.method, input.url, nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := (demoReadOnlyTransport{}).RoundTrip(req); err != errUnsafeDemoRequest {
			t.Errorf("guard did not reject %s %s: %v", input.method, input.url, err)
		}
	}
}
