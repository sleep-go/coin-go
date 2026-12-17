package market

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSupplementalContracts(t *testing.T) {
	t.Run("GetADLRisks", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/symbolAdlRisk" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbol":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetADLRisks(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolADLRisk", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/symbolAdlRisk" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"symbol":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetSymbolADLRisk(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetBasis", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/futures/data/basis" || q.Encode() != "contractType=PERPETUAL&endTime=1700000000001&limit=10&pair=BTCUSDT&period=5m&startTime=1700000000000" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"indexPrice":"BTCUSDT"}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetBasis(context.Background(), client, "BTCUSDT", "PERPETUAL", "5m", 10, 1700000000000, 1700000000001)
		if err != nil || len(got) != 1 || got[0].IndexPrice != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetInsuranceFunds", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/insuranceBalance" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `[{"symbols":["ETHUSDT"],"assets":[{"asset":"USDT","marginBalance":"123.45"}]}]`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetInsuranceFunds(context.Background(), client)
		if err != nil || len(got) != 1 || len(got[0].Assets) != 1 || got[0].Assets[0].MarginBalance != "123.45" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolInsuranceFund", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/insuranceBalance" || q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"symbols":["BTCUSDT"],"assets":[]}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetSymbolInsuranceFund(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || len(got.Symbols) != 1 || got.Symbols[0] != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetRPIDepth", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/rpiDepth" || q.Encode() != "limit=10&symbol=BTCUSDT" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"lastUpdateId":1700000000000}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetRPIDepth(context.Background(), client, "BTCUSDT", 10)
		if err != nil || got == nil || got.LastUpdateID != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradingSchedule", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "GET" || r.URL.Path != "/fapi/v1/tradingSchedule" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"marketSchedules":{"EQUITY":{"sessions":[{"startTime":1725000000000,"type":"REGULAR"}]}}}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := GetTradingSchedule(context.Background(), client)
		if err != nil || got == nil || len(got.MarketSchedules["EQUITY"].Sessions) != 1 || got.MarketSchedules["EQUITY"].Sessions[0].Type != "REGULAR" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
