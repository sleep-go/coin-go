package margin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarginAccountChanges(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/margin/max-leverage", map[string]string{"maxLeverage": "5"}, `{"success":true}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SetCrossMaxLeverage(ctx, c, 5)
			if err != nil || !v.Success {
				t.Fatalf("max leverage: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/isolated/account", map[string]string{"symbol": "BTCUSDT"}, `{"success":true,"symbol":"BTCUSDT"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.EnableIsolatedAccount(ctx, c, "BTCUSDT")
			if err != nil || !v.Success || v.Symbol != "BTCUSDT" {
				t.Fatalf("enable isolated: %+v %v", v, err)
			}
		}},
		{"DELETE /sapi/v1/margin/isolated/account", map[string]string{"symbol": "ETHUSDT"}, `{"success":false,"symbol":"ETHUSDT"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.DisableIsolatedAccount(ctx, c, "ETHUSDT")
			if err != nil || v.Success || v.Symbol != "ETHUSDT" {
				t.Fatalf("disable isolated: %+v %v", v, err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method+" "+r.URL.Path != tt.route || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(h, q.Encode())
				if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
					t.Error("invalid timestamp or signature")
				}
				q.Del("timestamp")
				q.Del("recvWindow")
				if len(q) != len(tt.params) {
					t.Errorf("unexpected parameters: %v", q)
				}
				for k, v := range tt.params {
					if q.Get(k) != v {
						t.Errorf("parameter %s = %q, want %q", k, q.Get(k), v)
					}
				}
				fmt.Fprint(w, tt.response)
			}))
			defer srv.Close()
			tt.call(t, context.Background(), binance.NewClient("test-key", "test-secret", srv.URL))
		})
	}
}

func TestMarginAccountChangeValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := margin.SetCrossMaxLeverage(ctx, nil, 4); err == nil {
		t.Fatal("accepted invalid leverage")
	}
	if _, err := margin.EnableIsolatedAccount(ctx, nil, ""); err == nil {
		t.Fatal("accepted blank symbol")
	}
	if _, err := margin.DisableIsolatedAccount(ctx, nil, " "); err == nil {
		t.Fatal("accepted blank symbol")
	}
}
