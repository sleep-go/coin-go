package trading

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPositionsContracts(t *testing.T) {
	t.Run("SetInitialLeverage", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/leverage" || q.Encode() != "leverage=42&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"leverage":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := SetInitialLeverage(context.Background(), client, "BTCUSDT", 42)
		if err != nil || got == nil || got.Leverage != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetMarginType", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/marginType" || q.Encode() != "marginType=ISOLATED&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"code":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := SetMarginType(context.Background(), client, "BTCUSDT", "ISOLATED")
		if err != nil || got == nil || got.Code != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetMultiAssetsMode", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/multiAssetsMargin" || q.Encode() != "multiAssetsMargin=false" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"code":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := SetMultiAssetsMode(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetPositionMode", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/positionSide/dual" || q.Encode() != "dualSidePosition=false" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"code":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := SetPositionMode(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetADLQuantiles", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/adlQuantile" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetADLQuantiles(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetMarginChanges", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/positionMargin/history" || q.Encode() != "endTime=1700000000001&limit=10&startTime=1700000000000&symbol=BTCUSDT&type=1" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetMarginChanges(context.Background(), client, "BTCUSDT", 1, 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("ModifyIsolatedMargin", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/positionMargin" || q.Encode() != "amount=1.230&positionSide=BOTH&symbol=BTCUSDT&type=1" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"amount":1.2}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := ModifyIsolatedMargin(context.Background(), client, "BTCUSDT", "1.230", 1, "BOTH")
		if err != nil || got == nil || got.Amount != "1.2" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
