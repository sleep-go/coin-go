package trading_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAmendKeepPriority(t *testing.T) {
	for _, byClient := range []bool{true, false} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			if r.Method != "PUT" || r.URL.Path != "/api/v3/order/amend/keepPriority" || q.Get("signature") == "" || q.Get("symbol") != "BTCUSDT" || q.Get("newQty") != "0.000001200" || q.Get("newClientOrderId") != "next" {
				t.Error("wrong request")
			}
			if byClient && (q.Get("origClientOrderId") != "existing" || q.Has("orderId")) || !byClient && (q.Get("orderId") != "0" || q.Has("origClientOrderId")) {
				t.Error("wrong order identifier")
			}
			fmt.Fprint(w, `{"transactTime":1741926410255,"executionId":75,"amendedOrder":{"symbol":"BTCUSDT","orderId":33,"qty":"0.000001200","cumulativeQuoteQty":"1.20","trailingTime":-1},"listStatus":{"orderListId":1,"orders":[{"orderId":33}]}}`)
		}))
		c := binance.NewClient("offline", "test-only", s.URL)
		p := trading.AmendKeepPriorityParams{Symbol: "BTCUSDT", NewQty: "0.000001200", NewClientOrderID: "next"}
		if byClient {
			p.OrigClientOrderID = "existing"
		} else {
			p.OrderID = new(int64)
		}
		result, err := trading.AmendKeepPriority(context.Background(), c, p)
		s.Close()
		if err != nil || result.ExecutionID != 75 || result.AmendedOrder.Qty != p.NewQty || result.AmendedOrder.CumulativeQuoteQty != "1.20" || result.ListStatus == nil || len(result.ListStatus.Orders) != 1 || result.ListStatus.Orders[0].OrderID != 33 {
			t.Fatalf("amended: %+v %v", result, err)
		}
	}
	if _, err := trading.AmendKeepPriority(context.Background(), nil, trading.AmendKeepPriorityParams{Symbol: "BTCUSDT", NewQty: "1"}); err == nil {
		t.Error("accepted missing order identifier")
	}
}
