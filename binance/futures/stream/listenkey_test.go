package stream

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListenkeyContracts(t *testing.T) {
	t.Run("Start", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing API key")
			}
			if r.Method != "POST" || r.URL.Path != "/fapi/v1/listenKey" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"listenKey":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := Start(context.Background(), client)
		if err != nil || got == nil || got.ListenKey != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("KeepAlive", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing API key")
			}
			if r.Method != "PUT" || r.URL.Path != "/fapi/v1/listenKey" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{"listenKey":"BTCUSDT"}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := KeepAlive(context.Background(), client)
		if err != nil || got == nil || got.ListenKey != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("Close", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Header.Get("X-MBX-APIKEY") != "test" {
				t.Error("missing API key")
			}
			if r.Method != "DELETE" || r.URL.Path != "/fapi/v1/listenKey" || q.Encode() != "" {
				t.Errorf("unexpected request %s %s %s", r.Method, r.URL.Path, q.Encode())
			}
			io.WriteString(w, `{}`)
		}))
		defer server.Close()
		client := binance.NewClient("test", "test", server.URL)
		got, err := Close(context.Background(), client)
		if err != nil || got == nil {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
