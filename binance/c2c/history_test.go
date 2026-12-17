package c2c_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/c2c"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistory(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/sapi/v1/c2c/orderMatch/listUserOrderHistory" || !q.Has("timestamp") || !q.Has("signature") || r.Header.Get("X-MBX-APIKEY") != "test-id" {
			t.Errorf("incorrect signed request: %s %s", r.Method, r.URL.Path)
		}
		q.Del("timestamp")
		q.Del("signature")
		if q.Encode() != "tradeType=BUY" {
			t.Errorf("query: %s", q.Encode())
		}
		fmt.Fprint(w, `{"code":"000000","success":true,"total":1,"data":[{"orderNumber":"9007199254740993","amount":"0.123456789123","tradeType":"BUY"}]}`)
	}))
	defer s.Close()
	out, err := c2c.History(context.Background(), binance.NewClient("test-id", "test-key", s.URL), c2c.HistoryFilter{TradeType: "BUY"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].OrderNumber != "9007199254740993" {
		t.Fatalf("unexpected response: %+v", out)
	}
}
