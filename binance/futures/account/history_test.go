package account

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistoryContracts(t *testing.T) {
	t.Run("RequestOrderHistoryExport", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/order/asyn" || q.Encode() != "endTime=1700000000001&startTime=1700000000000" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"avgCostTimestampOfLast30d":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := RequestOrderHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOrderHistoryLink", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/order/asyn/id" || q.Encode() != "downloadId=123" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"downloadId":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetOrderHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("RequestTradeHistoryExport", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/trade/asyn" || q.Encode() != "endTime=1700000000001&startTime=1700000000000" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"avgCostTimestampOfLast30d":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := RequestTradeHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradeHistoryLink", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/trade/asyn/id" || q.Encode() != "downloadId=123" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"downloadId":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetTradeHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("RequestIncomeHistoryExport", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/income/asyn" || q.Encode() != "endTime=1700000000001&startTime=1700000000000" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"avgCostTimestampOfLast30d":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := RequestIncomeHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetIncomeHistoryLink", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/income/asyn/id" || q.Encode() != "downloadId=123" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"downloadId":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetIncomeHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetIncomeHistory", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing authentication")
			}
			q.Del("signature")
			q.Del("timestamp")
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/income" || q.Encode() != "endTime=1700000000001&incomeType=FUNDING_FEE&limit=10&startTime=1700000000000&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetIncomeHistory(context.Background(), client, "BTCUSDT", "FUNDING_FEE", 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
