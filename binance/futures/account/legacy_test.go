package account

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLegacyContracts(t *testing.T) {
	t.Run("GetAccountV2", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v2/account" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"feeTier":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetAccountV2(context.Background(), client)
		if err != nil || got == nil || got.FeeTier != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetBalancesV2", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v2/balance" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"accountAlias":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetBalancesV2(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].AccountAlias != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPositionRiskV2", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v2/positionRisk" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"entryPrice":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetPositionRiskV2(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].EntryPrice != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
