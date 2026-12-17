package options_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/options"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOptionsContracts(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch r.URL.Path {
		case "/eapi/v1/mark":
			if q.Encode() != "symbol=ETH-251231-1500-C" {
				t.Error("incorrect mark filter")
			}
			fmt.Fprint(w, `[{"symbol":"ETH-251231-1500-C","delta":"0.1234567890123456789","markPrice":"12.30"}]`)
		case "/eapi/v1/marginAccount":
			if r.Header.Get("X-MBX-APIKEY") != "fixture" || q.Get("signature") == "" || q.Get("timestamp") == "" {
				t.Error("missing signature")
			}
			fmt.Fprint(w, `{"greek":[{"underlying":"ETHUSDT","delta":"0.123"}],"asset":[{"asset":"USDT","equity":"0.123456789"}]}`)
		case "/eapi/v1/order":
			if r.Method != "POST" || q.Get("quantity") != "0.123456789012345678" || q.Get("postOnly") != "false" || q.Has("reduceOnly") || q.Get("signature") == "" {
				t.Error("incorrect order encoding")
			}
			fmt.Fprint(w, `{"orderId":4611875134427365001,"symbol":"ETH-251231-1500-C"}`)
		default:
			t.Error("unexpected URL")
		}
	}))
	defer s.Close()
	c := options.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	ctx := context.Background()
	marks, err := c.MarkPrices(ctx, options.MarkPricesParams{Symbol: "ETH-251231-1500-C"})
	if err != nil || len(marks) != 1 || marks[0].Delta != "0.1234567890123456789" {
		t.Fatalf("mark: %v %v", marks, err)
	}
	a, err := c.MarginAccount(ctx)
	if err != nil || len(a.Greek) != 1 || a.Greek[0].Delta != "0.123" || len(a.Asset) != 1 || a.Asset[0].Equity != "0.123456789" {
		t.Fatalf("account: %v %v", a, err)
	}
	v := false
	order, err := c.PlaceOrder(ctx, options.PlaceOrderParams{Symbol: "ETH-251231-1500-C", Side: "BUY", Type: "LIMIT", Quantity: "0.123456789012345678", Price: "2", PostOnly: &v})
	if err != nil || order.OrderID != 4611875134427365001 {
		t.Fatalf("order: %v %v", order, err)
	}
}
