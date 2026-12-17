package spot_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/spot"
)

func TestTime(t *testing.T) {
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v3/time" || r.Method != http.MethodGet {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if count.Add(1) > 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"serverTime":1734769200000}`)
	}))
	defer server.Close()
	headers := map[string]string{"Accept-Language": "zh"}
	client, err := spot.NewREST(common.WithBasePath(server.URL), common.WithCustomHeaders(headers), common.WithRetries(3))
	if err != nil {
		t.Fatal(err)
	}
	if client.GetConfig().Retries != 0 {
		t.Fatal("REST retries must be disabled")
	}
	if len(headers) != 1 {
		t.Fatalf("constructor mutated caller headers: %v", headers)
	}
	if got, err := client.GeneralAPI.Time(context.Background()).Execute(); err != nil || got.Data.GetServerTime() != 1734769200000 {
		t.Fatalf("time: %v, error: %v", got, err)
	}
	if _, err := client.GeneralAPI.Time(context.Background()).Execute(); err == nil {
		t.Fatal("expected HTTP failure")
	}
	if n := count.Load(); n != 2 {
		t.Fatalf("got %d network attempts for 2 calls", n)
	}
}

func TestInvalidConfig(t *testing.T) {
	if _, err := spot.NewREST(common.WithBasePath("http://remote.invalid")); err == nil {
		t.Fatal("external plaintext HTTP allowed")
	}
	if _, err := spot.NewREST(nil); err == nil {
		t.Fatal("nil option accepted")
	}
	if _, err := spot.NewWS(common.WithWsAPIBasePath("https://bad.invalid")); err == nil {
		t.Fatal("wrong WebSocket scheme allowed")
	}
	if _, err := spot.NewStreams(common.WithWsStreamsBasePath("wss://host.invalid?token=secret")); err == nil {
		t.Fatal("query allowed in base URL")
	}
}
