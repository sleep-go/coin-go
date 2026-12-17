package trading

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestSpotRESTOrderStrategyType(t *testing.T) {
	for _, tc := range []struct {
		name, path, want string
		testOnly         bool
	}{
		{name: "create", path: "/api/v3/order", want: "1000001"},
		{name: "test", path: "/api/v3/order/test", want: "1000001", testOnly: true},
		{name: "unset", path: "/api/v3/order"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost || r.URL.Path != tc.path {
					t.Errorf("endpoint = %s %s, want POST %s", r.Method, r.URL.Path, tc.path)
				}
				q := r.URL.Query()
				if q.Get("strategyType") != tc.want || q.Has("strategyType") != (tc.want != "") {
					t.Errorf("strategyType = %q, want %q", q.Get("strategyType"), tc.want)
				}
				if q.Get("strategyId") != "10" || q.Get("signature") == "" {
					t.Error("expected signed request with strategyId")
				}
				io.WriteString(w, `{}`)
			}))
			defer server.Close()
			c := binance.NewClient("offline-key", "offline-secret", server.URL)
			c.HTTPClient = server.Client()
			request := NewOrder(c, "BNBBTC").SetSide("BUY").SetType("MARKET").SetQuantity("1").SetStrategyId(10)
			if tc.want != "" {
				request.SetStrategyType(1000001)
			}
			var err error
			if tc.testOnly {
				_, err = request.CallTest(context.Background(), true)
			} else {
				_, err = request.Call(context.Background())
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := calls.Load(); got != 1 {
				t.Fatalf("requests = %d, want 1", got)
			}
		})
	}
}
