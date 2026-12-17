package account

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestOrderAmendmentNestedModifyID(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/fapi/v1/orderAmendment" || q.Get("symbol") != "BTCUSDT" || q.Get("orderId") != "21" || q.Get("signature") == "" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, `[{"amendment":{"modifyId":9007199254740993,"count":3,"price":{"before":"3.0000","after":"3.0001"}}},{"amendment":{"count":1}}]`)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("test", "test", s.URL)
	records, err := NewOrderAmendment(c, 0).SetSymbol("BTCUSDT").SetOrderId(21).Call(context.Background())
	if err != nil || len(records) != 2 || records[0].Amendment.ModifyID == nil || *records[0].Amendment.ModifyID != 9007199254740993 || records[0].Amendment.Price.After != "3.0001" || records[1].Amendment.ModifyID != nil {
		t.Fatalf("%+v %v", records, err)
	}
}
