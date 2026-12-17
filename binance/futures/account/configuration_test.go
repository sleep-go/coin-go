package account

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConfigurationContracts(t *testing.T) {
	t.Run("GetAccountConfig", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/accountConfig" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"feeTier":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetAccountConfig(context.Background(), client)
		if err != nil || got == nil || got.FeeTier != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolConfig", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/symbolConfig" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetSymbolConfig(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetCommissionRate", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/commissionRate" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"symbol":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetCommissionRate(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetMultiAssetsMode", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/multiAssetsMargin" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"multiAssetsMargin":true}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetMultiAssetsMode(context.Background(), client)
		if err != nil || got == nil || got.MultiAssetsMargin != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPositionMode", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/positionSide/dual" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"dualSidePosition":true}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetPositionMode(context.Background(), client)
		if err != nil || got == nil || got.DualSidePosition != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetFeeBurn", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/feeBurn" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"feeBurn":true}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetFeeBurn(context.Background(), client)
		if err != nil || got == nil || got.FeeBurn != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetFeeBurn", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/feeBurn" || q.Encode() != "feeBurn=false" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"code":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := SetFeeBurn(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOrderRateLimits", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/rateLimit/order" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"rateLimitType":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetOrderRateLimits(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].RateLimitType != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPortfolioMarginInfo", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/pmAccountInfo" || q.Encode() != "asset=USDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"maxWithdrawAmountUSD":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetPortfolioMarginInfo(context.Background(), client, "USDT")
		if err != nil || got == nil || got.MaxWithdrawAmountUSD != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradingStatus", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/apiTradingStatus" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"indicators":{"ETHUSDT":[{"indicator":"UFR","value":0.5}]}}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetTradingStatus(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || len(got.Indicators["ETHUSDT"]) != 1 || got.Indicators["ETHUSDT"][0].Value != "0.5" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetLeverageBrackets", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/leverageBracket" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetLeverageBrackets(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolLeverageBrackets", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/leverageBracket" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"symbol":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetSymbolLeverageBrackets(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
