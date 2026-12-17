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

func TestPlaceOPOLists(t *testing.T) {
	for _, mode := range []string{"opo", "opoco"} {
		t.Run(mode, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != "POST" || r.URL.Path != "/api/v3/orderList/"+mode || q.Get("signature") == "" || q.Get("symbol") != "BNBUSDT" || q.Get("workingType") != "LIMIT" || q.Get("workingSide") != "BUY" || q.Get("workingPrice") != "1.00010" || q.Get("workingQuantity") != "2.00" || q.Get("workingPegOffsetValue") != "0" || q.Get("workingQuoteNotionalLimit") != "4" || q.Get("pendingSide") != "SELL" || q.Has("pendingQuantity") {
					t.Error("wrong parameters")
				}
				if mode == "opo" && (q.Get("pendingType") != "MARKET" || q.Has("pendingAboveType")) {
					t.Error("OPO legs")
				}
				if mode == "opoco" && (q.Has("pendingType") || q.Get("pendingAboveType") != "LIMIT_MAKER" || q.Get("pendingAbovePrice") != "1.30" || q.Get("pendingBelowType") != "STOP_LOSS" || q.Get("pendingBelowStopPrice") != "0.8500") {
					t.Error("OPOCO legs")
				}
				fmt.Fprint(w, `{"orderListId":5,"listStatusType":"EXEC_STARTED","orders":[{"orderId":90}],"orderReports":[{"orderId":90,"cummulativeQuoteQty":"0.001","status":"PENDING_NEW","workingTime":-1}]}`)
			}))
			defer s.Close()
			c := binance.NewClient("offline", "test", s.URL)
			common := trading.OPOBase{Symbol: "BNBUSDT", WorkingSide: "BUY", WorkingQuantity: "2.00", WorkingQuoteNotionalLimit: "4", Working: trading.WorkingOrder{Type: "LIMIT", Price: "1.00010", PegOffsetValue: new(int64)}, PendingSide: "SELL"}
			var result *trading.OPOResponse
			var err error
			if mode == "opo" {
				result, err = trading.PlaceOPO(context.Background(), c, trading.OPOParams{OPOBase: common, Pending: trading.PendingOrder{Type: "MARKET"}})
			} else {
				result, err = trading.PlaceOPOCO(context.Background(), c, trading.OPOCOParams{OPOBase: common, PendingAbove: trading.PendingOrder{Type: "LIMIT_MAKER", Price: "1.30"}, PendingBelow: trading.PendingOrder{Type: "STOP_LOSS", StopPrice: "0.8500"}})
			}
			if err != nil || result.OrderListID != 5 || len(result.Orders) != 1 || len(result.OrderReports) != 1 || result.OrderReports[0].CumulativeQuoteQty != "0.001" || result.OrderReports[0].WorkingTime != -1 {
				t.Fatalf("order list: %+v %v", result, err)
			}
		})
	}
}
func TestPlaceOPORejectsMissingLeg(t *testing.T) {
	p := trading.OPOBase{Symbol: "BTCUSDT", Working: trading.WorkingOrder{Type: "LIMIT", Price: "2"}, WorkingQuantity: "3", WorkingSide: "BUY", PendingSide: "SELL"}
	if _, err := trading.PlaceOPO(context.Background(), nil, trading.OPOParams{OPOBase: p}); err == nil {
		t.Fatal("missing pending order accepted")
	}
	if _, err := trading.PlaceOPOCO(context.Background(), nil, trading.OPOCOParams{OPOBase: p}); err == nil {
		t.Fatal("missing pending above accepted")
	}
}
