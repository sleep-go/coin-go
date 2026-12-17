package account_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/account"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOrderIDsFromAccountResponses(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/allOrderList", "/api/v3/openOrderList":
			fmt.Fprint(w, `[{"orderListId":3,"orders":[{"orderId":321}]}]`)
		case "/api/v3/allOrders", "/api/v3/myAllocations":
			fmt.Fprint(w, `[{"orderId":321}]`)
		default:
			t.Error("unexpected request")
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	c := binance.NewClient("mock", "mock", s.URL)
	ctx := context.Background()
	all, err := account.NewAllOrders(c, "BTCUSDT", 0).Call(ctx)
	if err != nil || len(all) != 1 || all[0].OrderId != 321 {
		t.Errorf("allOrders: %+v %v", all, err)
	}
	allocations, err := account.NewMyAllocations(c, "BTCUSDT", 0).Call(ctx)
	if err != nil || len(allocations) != 1 || allocations[0].OrderId != 321 {
		t.Errorf("myAllocations: %+v %v", allocations, err)
	}
	lists, err := account.NewAllOrderList(c, 0).Call(ctx)
	if err != nil || len(lists) != 1 || len(lists[0].Orders) != 1 || lists[0].Orders[0].OrderId != 321 {
		t.Errorf("allOrderList: %+v %v", lists, err)
	}
	open, err := account.NewOpenOrderList(c).Call(ctx)
	if err != nil || len(open) != 1 || len(open[0].Orders) != 1 || open[0].Orders[0].OrderId != 321 {
		t.Errorf("openOrderList: %+v %v", open, err)
	}
}
