package general_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/general"
)

func TestSpotPingWithoutCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/api/v3/ping" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
		}
		if r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("public ping must not require an API key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client := binance.NewClient("", "", server.URL)
	client.HTTPClient = server.Client()
	got, err := general.NewPing(client).Call(ctx)
	if err != nil || got == nil {
		t.Fatalf("public ping failed: response=%v, error=%v", got, err)
	}
}
