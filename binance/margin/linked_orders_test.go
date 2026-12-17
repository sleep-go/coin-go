package margin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarginLinkedOrderREST(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/margin/order/oco", map[string]string{"symbol": "ETHUSDT", "isIsolated": "TRUE", "side": "SELL", "quantity": "1.001", "price": "2010", "stopPrice": "1900", "stopLimitPrice": "1890", "stopLimitTimeInForce": "GTC", "limitClientOrderId": "limit", "stopClientOrderId": "stop", "listClientOrderId": "list", "autoRepayAtCancel": "false"}, `{"orderListId":9007199254740995,"contingencyType":"OCO","isIsolated":true,"orderReports":[{"orderId":11,"stopPrice":"1900"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			f := false
			v, err := margin.SubmitOCO(ctx, c, margin.OCOOptions{OrderListOptions: margin.OrderListOptions{OrderScope: margin.OrderScope{Symbol: "ETHUSDT", Isolated: true}, ListClientOrderID: "list", AutoRepayAtCancel: &f}, Side: "SELL", Quantity: "1.001", Price: "2010", StopPrice: "1900", StopLimitPrice: "1890", StopLimitTimeInForce: "GTC", LimitClientOrderID: "limit", StopClientOrderID: "stop"})
			if err != nil || v.OrderListID != 9007199254740995 || len(v.OrderReports) != 1 || v.OrderReports[0].StopPrice != "1900" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/order/oto", map[string]string{"symbol": "BTCUSDT", "workingType": "LIMIT", "workingSide": "BUY", "workingPrice": "70000", "workingQuantity": "1", "workingTimeInForce": "GTC", "pendingSide": "SELL", "pendingQuantity": "1", "pendingType": "STOP_LOSS_LIMIT", "pendingPrice": "68000", "pendingStopPrice": "69000", "pendingTrailingDelta": "100", "pendingTimeInForce": "GTC", "newOrderRespType": "FULL"}, `{"orderListId":13,"contingencyType":"OTO","orders":[{"orderId":14},{"orderId":15}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SubmitOTO(ctx, c, margin.OTOOptions{OrderListOptions: margin.OrderListOptions{OrderScope: margin.OrderScope{Symbol: "BTCUSDT"}, ResponseType: "FULL"}, Working: margin.WorkingLeg{Type: "LIMIT", Side: "BUY", Price: "70000", Quantity: "1", TimeInForce: "GTC"}, Pending: margin.PendingLeg{Type: "STOP_LOSS_LIMIT", Price: "68000", StopPrice: "69000", TrailingDelta: 100, TimeInForce: "GTC"}, PendingSide: "SELL", PendingQuantity: "1"})
			if err != nil || v.ContingencyType != "OTO" || len(v.Orders) != 2 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/order/otoco", map[string]string{"symbol": "ETHUSDT", "workingType": "LIMIT_MAKER", "workingSide": "BUY", "workingPrice": "1900", "workingQuantity": "1", "pendingSide": "SELL", "pendingQuantity": "1", "pendingAboveType": "LIMIT_MAKER", "pendingAbovePrice": "2200", "pendingBelowType": "STOP_LOSS", "pendingBelowStopPrice": "1800", "pendingBelowClientOrderId": "stop"}, `{"orderListId":72,"contingencyType":"OTOCO","orders":[{"orderId":73},{"orderId":74},{"orderId":75}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SubmitOTOCO(ctx, c, margin.OTOCOOptions{OrderListOptions: margin.OrderListOptions{OrderScope: margin.OrderScope{Symbol: "ETHUSDT"}}, Working: margin.WorkingLeg{Type: "LIMIT_MAKER", Side: "BUY", Price: "1900", Quantity: "1"}, Above: margin.PendingLeg{Type: "LIMIT_MAKER", Price: "2200"}, Below: margin.PendingLeg{Type: "STOP_LOSS", StopPrice: "1800", ClientOrderID: "stop"}, PendingSide: "SELL", PendingQuantity: "1"})
			if err != nil || v.ContingencyType != "OTOCO" || len(v.Orders) != 3 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/orderList", map[string]string{"symbol": "ETHUSDT", "isIsolated": "TRUE", "origClientOrderId": "list"}, `{"orderListId":12,"listStatusType":"EXEC_STARTED"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOCO(ctx, c, margin.OrderListReference{OrderScope: margin.OrderScope{Symbol: "ETHUSDT", Isolated: true}, ClientOrderID: "list"})
			if err != nil || v.ListStatusType != "EXEC_STARTED" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"DELETE /sapi/v1/margin/orderList", map[string]string{"symbol": "ETHUSDT", "listClientOrderId": "list", "newClientOrderId": "cancel"}, `{"orderListId":12,"listOrderStatus":"ALL_DONE"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CancelOCO(ctx, c, margin.OrderListReference{OrderScope: margin.OrderScope{Symbol: "ETHUSDT"}, ClientOrderID: "list"}, "cancel")
			if err != nil || v.ListOrderStatus != "ALL_DONE" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/allOrderList", map[string]string{"fromId": "0", "limit": "500"}, `[{"orderListId":33,"listClientOrderId":"abc"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			zero := int64(0)
			v, err := margin.GetAllOCO(ctx, c, margin.OCOHistoryFilter{FromID: &zero, Limit: 500})
			if err != nil || len(v) != 1 || v[0].ListClientOrderID != "abc" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/openOrderList", map[string]string{}, `[{"orderListId":34,"isIsolated":false,"orders":[{"orderId":39}]}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOpenOCO(ctx, c, margin.OrderScope{})
			if err != nil || len(v) != 1 || len(v[0].Orders) != 1 || v[0].Orders[0].OrderID != 39 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/oto/openOrderList", map[string]string{"symbol": "ETHUSDT"}, `[{"orderListId":35,"listOrderStatus":"EXECUTING","orders":[{"orderId":40,"status":"NEW"}]}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOpenOTOLists(ctx, c, "ETHUSDT")
			if err != nil || len(v) != 1 || len(v[0].Orders) != 1 || v[0].Orders[0].Status != "NEW" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method+" "+r.URL.Path != tt.route || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(h, q.Encode())
				if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
					t.Error("invalid timestamp or signature")
				}
				q.Del("timestamp")
				q.Del("recvWindow")
				if len(q) != len(tt.params) {
					t.Errorf("unexpected parameters: %v", q)
				}
				for k, v := range tt.params {
					if q.Get(k) != v {
						t.Errorf("parameter %s = %q, want %q", k, q.Get(k), v)
					}
				}
				fmt.Fprint(w, tt.response)
			}))
			defer srv.Close()
			tt.call(t, context.Background(), binance.NewClient("test-key", "test-secret", srv.URL))
		})
	}
}

func TestMarginLinkedValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := margin.GetOpenOCO(ctx, nil, margin.OrderScope{Symbol: "ETHUSDT"}); err == nil {
		t.Error("cross margin OCO symbol unexpectedly accepted")
	}
	zero := int64(0)
	if _, err := margin.GetAllOCO(ctx, nil, margin.OCOHistoryFilter{FromID: &zero, StartTime: 1}); err == nil {
		t.Error("cursor and time range unexpectedly accepted")
	}
}
