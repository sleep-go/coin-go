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

func TestSpotTimeWithoutCredentials(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.RequestURI() != "/api/v3/time" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.RequestURI())
		}
		if r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("public time must not require an API key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"serverTime":1712345678123}`))
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client := binance.NewClient("", "", server.URL)
	client.HTTPClient = server.Client()
	got, err := general.NewTime(client).Call(ctx)
	if err != nil || got == nil || got.ServerTime != 1712345678123 {
		t.Fatalf("unexpected server time: response=%v, error=%v", got, err)
	}
}
