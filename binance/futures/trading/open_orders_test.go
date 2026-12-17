package trading

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOpen_ordersContracts(t *testing.T) {
	t.Run("GetOpenOrders", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/openOrders" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"avgPrice":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetOpenOrders(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].AvgPrice != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOpenOrder", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/openOrder" || q.Encode() != "orderId=42&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"avgPrice":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetOpenOrder(context.Background(), client, "BTCUSDT", 42)
		if err != nil || got == nil || got.AvgPrice != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOpenOrderByClientID", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/openOrder" || q.Encode() != "origClientOrderId=BTCUSDT&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"avgPrice":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetOpenOrderByClientID(context.Background(), client, "BTCUSDT", "BTCUSDT")
		if err != nil || got == nil || got.AvgPrice != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetForceOrders", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/forceOrders" || q.Encode() != "autoCloseType=ADL&endTime=1700000000001&limit=10&startTime=1700000000000&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"orderId":1700000000000}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetForceOrders(context.Background(), client, "BTCUSDT", "ADL", 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].OrderID != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
