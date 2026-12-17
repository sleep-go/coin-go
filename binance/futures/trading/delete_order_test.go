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

func TestDeleteBatchOrderIDList(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodDelete || r.URL.Path != "/fapi/v1/batchOrders" {
			t.Errorf("unexpected endpoint: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("symbol") != "BTCUSDT" || q.Get("orderIdList") != "[101,202,303]" {
			t.Errorf("unexpected symbol or orderIdList: %q / %q", q.Get("symbol"), q.Get("orderIdList"))
		}
		if q.Get("signature") == "" {
			t.Error("missing signature")
		}
		io.WriteString(w, `[{"orderId":101},{"orderId":202},{"orderId":303}]`)
	}))
	defer server.Close()
	c := binance.NewClient("offline-key", "offline-secret", server.URL)
	c.HTTPClient = server.Client()
	request := NewDeleteOrder(c, "BTCUSDT")
	for _, ids := range [][]int64{nil, make([]int64, 11)} {
		if _, err := request.CallBatch(context.Background(), ids); err == nil {
			t.Errorf("unexpected success with %d IDs", len(ids))
		}
	}
	if got := calls.Load(); got != 0 {
		t.Errorf("invalid inputs initiated %d requests", got)
	}
	got, err := request.CallBatch(context.Background(), []int64{101, 202, 303})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].OrderId != 101 || got[2].OrderId != 303 {
		t.Errorf("unexpected batch result: %v", got)
	}
}
