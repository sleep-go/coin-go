package account

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

type myTradesTestTransport func(*http.Request) (*http.Response, error)

func (f myTradesTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestMyTradesOrderAndTradeFilters(t *testing.T) {
	for _, tc := range []struct {
		name       string
		withFromID bool
		wantFromID string
	}{
		{name: "order"},
		{name: "order and from trade", withFromID: true, wantFromID: "2002"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := binance.NewClient("offline-key", "offline-secret", "https://example.invalid")
			client.HTTPClient = &http.Client{Transport: myTradesTestTransport(func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v3/myTrades" {
					t.Errorf("method/path = %s %s, want GET /api/v3/myTrades", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if q.Get("symbol") != "BNBBTC" || q.Get("orderId") != "1001" || q.Get("fromId") != tc.wantFromID {
					t.Errorf("symbol/orderId/fromId = %q/%q/%q, want BNBBTC/1001/%q", q.Get("symbol"), q.Get("orderId"), q.Get("fromId"), tc.wantFromID)
				}
				if q.Get("signature") == "" || r.Header.Get("X-MBX-APIKEY") != "offline-key" {
					t.Error("expected signed user-data request")
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`[{"symbol":"BNBBTC","id":2002,"orderId":1001}]`))}, nil
			})}
			request := NewMyTrades(client, "BNBBTC", 0).SetOrderId(1001)
			if tc.withFromID {
				request.SetFromId(2002)
			}
			trades, err := request.Call(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if len(trades) != 1 || trades[0].Id != 2002 || trades[0].OrderId != 1001 {
				t.Fatalf("unexpected trade response: %+v", trades)
			}
		})
	}
}
