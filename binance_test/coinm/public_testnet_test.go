//go:build integration

package coinm_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/coinm"
)

// COIN-M test origin pinned in Binance's official Go connector.
const coinMTestnet = "https://testnet.binancefuture.com"

type coinMReadOnlyTransport struct{ upstream http.RoundTripper }

func (s coinMReadOnlyTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	u := r.URL
	if r.Method != http.MethodGet || u.Scheme != "https" || u.Host != "testnet.binancefuture.com" || u.User != nil ||
		u.RawQuery != "" || r.Header.Get("X-MBX-APIKEY") != "" || r.Header.Get("Authorization") != "" {
		return nil, fmt.Errorf("COIN-M smoke requires an anonymous Testnet GET with no parameters")
	}
	switch u.EscapedPath() {
	case "/dapi/v1/ping", "/dapi/v1/time", "/dapi/v1/exchangeInfo":
		return s.upstream.RoundTrip(r)
	default:
		return nil, fmt.Errorf("COIN-M smoke route is not allowlisted")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCoinMTestnetGuard(t *testing.T) {
	tr := coinMReadOnlyTransport{upstream: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Error("rejected request reached transport")
		return nil, fmt.Errorf("fixture")
	})}
	for _, tt := range []struct{ method, target, key string }{
		{"GET", "https://dapi.binance.com/dapi/v1/time", ""},
		{"GET", coinMTestnet + "/dapi/v1/time?signature=fixture", ""},
		{"GET", coinMTestnet + "/dapi/v1/account", ""},
		{"GET", coinMTestnet + "/dapi/v1/time", "test-key"},
		{"POST", coinMTestnet + "/dapi/v1/order", ""},
	} {
		req, err := http.NewRequest(tt.method, tt.target, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-MBX-APIKEY", tt.key)
		if _, err := tr.RoundTrip(req); err == nil {
			t.Fatal("unsafe request allowed")
		}
	}
}

func TestCoinMPublicTestnet(t *testing.T) {
	if os.Getenv("COIN_GO_COINM_TESTNET_READONLY") != "1" {
		t.Skip("set COIN_GO_COINM_TESTNET_READONLY=1 for credential-free Testnet smoke")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client := binance.NewClient("", "", coinMTestnet)
	client.HTTPClient = &http.Client{Timeout: 8 * time.Second, Transport: coinMReadOnlyTransport{upstream: http.DefaultTransport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	c := coinm.NewClient(client)
	if _, err := c.Ping(ctx); err != nil {
		t.Fatalf("COIN-M Testnet ping: %v", err)
	}
	if clock, err := c.ServerTime(ctx); err != nil || clock.ServerTime <= 0 {
		t.Fatalf("COIN-M Testnet time: %v", err)
	}
	if out, err := c.ExchangeInfo(ctx); err != nil || len(out.Symbols) == 0 {
		t.Fatalf("COIN-M Testnet exchange rules: %v", err)
	}
}
