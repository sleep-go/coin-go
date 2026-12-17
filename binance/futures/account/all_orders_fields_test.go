package account

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestAllOrdersOptionalSymbolAndMergedFields(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/fapi/v1/allOrders" || q.Get("signature") == "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		switch calls.Add(1) {
		case 1:
			if q.Has("symbol") {
				t.Error("empty symbol must be omitted")
			}
		case 2:
			if q.Get("symbol") != "BTCUSD_PERP" {
				t.Errorf("explicit symbol lost: %q", q.Get("symbol"))
			}
		default:
			t.Error("extra request")
		}
		fmt.Fprint(w, `[{"symbol":"BTCUSD_PERP","pair":"BTCUSD","orderId":9007199254740993,"cumBase":"0.123456789123456789","cumQuote":"0"}]`)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("test", "test", s.URL)
	for _, symbol := range []string{"", "BTCUSD_PERP"} {
		rows, err := NewAllOrders(c, symbol, 0).Call(context.Background())
		if err != nil || len(rows) != 1 || rows[0].Pair != "BTCUSD" || rows[0].CumBase != "0.123456789123456789" || int64(rows[0].OrderId) != 9007199254740993 {
			t.Fatalf("%+v %v", rows, err)
		}
	}
}
