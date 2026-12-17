//go:build integration

package spot_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/binance/spot/general"
	"github.com/sleep-go/coin-go/binance/spot/market"
)

const spotTestnet = "https://testnet.binance.vision"

type spotReadOnlyTransport struct{ upstream http.RoundTripper }

func (s spotReadOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	u := r.URL
	if r.Method != http.MethodGet || u.Scheme != "https" || u.Host != "testnet.binance.vision" || u.User != nil ||
		r.Header.Get("X-MBX-APIKEY") != "" || r.Header.Get("Authorization") != "" || u.Query().Has("signature") {
		return nil, fmt.Errorf("Spot smoke transport rejected a non-public Testnet GET")
	}
	switch u.EscapedPath() {
	case "/api/v3/ping", "/api/v3/time":
		if u.RawQuery != "" {
			return nil, fmt.Errorf("Spot smoke does not send parameters to health routes")
		}
	case "/api/v3/exchangeInfo", "/api/v3/depth":
		// The smoke test fixes the symbol and only sends public filters.
	default:
		return nil, fmt.Errorf("Spot smoke transport rejected a non-allowlisted route")
	}
	return s.upstream.RoundTrip(r)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSpotSmokeTransportRejectsUnsafeRequests(t *testing.T) {
	tr := spotReadOnlyTransport{upstream: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("blocked request reached transport")
		return nil, fmt.Errorf("fixture: impossible transport invocation")
	})}
	for _, row := range []struct{ method, endpoint, key string }{
		{"GET", "https://api.binance.com/api/v3/ping", ""},
		{"POST", spotTestnet + "/api/v3/order/test", ""},
		{"GET", spotTestnet + "/api/v3/account", ""},
		{"GET", spotTestnet + "/api/v3/time", "fixture"},
		{"GET", spotTestnet + "/api/v3/depth?signature=fixture", ""},
		{"GET", spotTestnet + "/api%2Fv3%2Ftime", ""},
		{"GET", spotTestnet + "/api/v3/time?test=fixture", ""},
	} {
		r, err := http.NewRequest(row.method, row.endpoint, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("X-MBX-APIKEY", row.key)
		if _, err := tr.RoundTrip(r); err == nil {
			t.Fatalf("accepted an unsafe smoke request: %s %s", row.method, row.endpoint)
		}
	}
}

func TestSpotPublicTestnet(t *testing.T) {
	if os.Getenv("COIN_GO_SPOT_TESTNET_READONLY") != "1" {
		t.Skip("set COIN_GO_SPOT_TESTNET_READONLY=1 for the credential-free Testnet smoke")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c := binance.NewClient("", "", spotTestnet)
	c.HTTPClient = &http.Client{Timeout: 8 * time.Second, Transport: spotReadOnlyTransport{upstream: http.DefaultTransport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if _, err := general.NewPing(c).Call(ctx); err != nil {
		t.Fatalf("public ping: %v", err)
	}
	r, err := general.NewTime(c).Call(ctx)
	if err != nil || r == nil || r.ServerTime <= 0 {
		t.Fatalf("public time: valid response=%v, error=%v", r != nil, err)
	}
	symbols, err := general.NewExchangeInfo(c, []string{"BTCUSDT"}, nil).Call(ctx)
	if err != nil || symbols == nil || len(symbols.Symbols) != 1 || symbols.Symbols[0].Symbol != "BTCUSDT" {
		t.Fatalf("public exchange rules: %v", err)
	}
	depth, err := market.NewDepth(c, "BTCUSDT", enums.Limit5).Call(ctx)
	if err != nil || depth == nil || depth.LastUpdateId <= 0 {
		t.Fatalf("public depth: valid response=%v, error=%v", depth != nil, err)
	}
}
