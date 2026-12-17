package pay_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/pay"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistory(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/sapi/v1/pay/transactions" || !q.Has("timestamp") || !q.Has("signature") || r.Header.Get("X-MBX-APIKEY") != "test-id" {
			t.Errorf("incorrect signed request: %s %s", r.Method, r.URL.Path)
		}
		q.Del("timestamp")
		q.Del("signature")
		if q.Encode() != "limit=10" {
			t.Errorf("query: %s", q.Encode())
		}
		fmt.Fprint(w, `{"code":"000000","success":true,"data":[{"transactionId":"9007199254740993","amount":"0.123456789123"}]}`)
	}))
	defer s.Close()
	out, err := pay.History(context.Background(), binance.NewClient("test-id", "test-key", s.URL), pay.HistoryFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || out.Data[0].TransactionID != "9007199254740993" {
		t.Fatalf("unexpected response: %+v", out)
	}
}
