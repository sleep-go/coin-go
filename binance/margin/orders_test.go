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

func TestMarginOrderREST(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/margin/order", map[string]string{"symbol": "ETHUSDT", "isIsolated": "TRUE", "side": "SELL", "type": "STOP_LOSS_LIMIT", "timeInForce": "GTC", "quantity": "1.0000000000000000001", "price": "2000", "stopPrice": "2001", "newClientOrderId": "test order", "newOrderRespType": "FULL", "sideEffectType": "AUTO_BORROW_REPAY", "selfTradePreventionMode": "EXPIRE_MAKER", "trailingDelta": "100", "autoRepayAtCancel": "false"}, `{"orderId":9007199254740995,"fills":[{"tradeId":9007199254740996}],"marginBuyBorrowAmount":"1.20"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			f := false
			v, err := margin.SubmitOrder(ctx, c, margin.NewOrderOptions{OrderScope: margin.OrderScope{Symbol: "ETHUSDT", Isolated: true}, Side: "SELL", Type: "STOP_LOSS_LIMIT", TimeInForce: "GTC", Quantity: "1.0000000000000000001", Price: "2000", StopPrice: "2001", ClientOrderID: "test order", ResponseType: "FULL", SideEffectType: "AUTO_BORROW_REPAY", SelfTradePreventionMode: "EXPIRE_MAKER", TrailingDelta: 100, AutoRepayAtCancel: &f})
			if err != nil || v.OrderID != 9007199254740995 || len(v.Fills) != 1 || v.Fills[0].TradeID != 9007199254740996 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/order", map[string]string{"symbol": "BTCUSDT", "orderId": "42"}, `{"orderId":42,"cummulativeQuoteQty":"-1.00000000"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOrder(ctx, c, margin.OrderReference{OrderScope: margin.OrderScope{Symbol: "BTCUSDT"}, OrderID: 42})
			if err != nil || v.CumulativeQuoteQty != "-1.00000000" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"DELETE /sapi/v1/margin/order", map[string]string{"symbol": "BTCUSDT", "origClientOrderId": "original", "newClientOrderId": "cancel"}, `{"orderId":42,"origClientOrderId":"original","clientOrderId":"cancel","status":"CANCELED"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CancelOrder(ctx, c, margin.OrderReference{OrderScope: margin.OrderScope{Symbol: "BTCUSDT"}, OrigClientOrderID: "original"}, "cancel")
			if err != nil || v.Status != "CANCELED" || v.OrigClientOrderID != "original" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/openOrders", map[string]string{}, `[{"orderId":42,"isWorking":true}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOpenOrders(ctx, c, margin.OrderScope{})
			if err != nil || len(v) != 1 || !v[0].IsWorking {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"DELETE /sapi/v1/margin/openOrders", map[string]string{"symbol": "ETHUSDT"}, `[{"orderId":11,"orderListId":-1,"status":"CANCELED"},{"orderListId":12,"contingencyType":"OCO","orders":[{"orderId":13}],"orderReports":[{"orderId":13,"status":"CANCELED"}]}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CancelOpenOrders(ctx, c, margin.OrderScope{Symbol: "ETHUSDT"})
			if err != nil || len(v) != 2 || v[0].OrderID != 11 || v[1].OrderListID != 12 || len(v[1].OrderReports) != 1 || v[1].OrderReports[0].Status != "CANCELED" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/allOrders", map[string]string{"symbol": "BTCUSDT", "orderId": "45", "startTime": "1713873075893", "endTime": "1713873075895", "limit": "10"}, `[{"orderId":45,"updateTime":1713873075895}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetAllOrders(ctx, c, margin.OrdersFilter{OrderScope: margin.OrderScope{Symbol: "BTCUSDT"}, OrderID: 45, StartTime: 1713873075893, EndTime: 1713873075895, Limit: 10})
			if err != nil || len(v) != 1 || v[0].UpdateTime != 1713873075895 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/myTrades", map[string]string{"symbol": "BTCUSDT", "orderId": "45", "fromId": "9007199254740995"}, `[{"id":9007199254740995,"isMaker":true,"qty":"0.00000001"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetTrades(ctx, c, margin.TradesFilter{OrderScope: margin.OrderScope{Symbol: "BTCUSDT"}, OrderID: 45, FromID: 9007199254740995})
			if err != nil || len(v) != 1 || v[0].ID != 9007199254740995 || !v[0].IsMaker {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/rateLimit/order", map[string]string{"symbol": "ETHUSDT", "isIsolated": "TRUE"}, `[{"rateLimitType":"ORDERS","interval":"MINUTE","intervalNum":1,"limit":45,"count":2}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetOrderRateLimits(ctx, c, margin.OrderScope{Symbol: "ETHUSDT", Isolated: true})
			if err != nil || len(v) != 1 || v[0].Count != 2 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/myPreventedMatches", map[string]string{"symbol": "ETHUSDT", "orderId": "2", "fromPreventedMatchId": "0"}, `[{"preventedMatchId":0,"takerOrderId":2,"price":"0.00000000000000000001"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			zero := int64(0)
			v, err := margin.GetPreventedMatches(ctx, c, margin.PreventedMatchesFilter{OrderScope: margin.OrderScope{Symbol: "ETHUSDT"}, OrderID: 2, FromPreventedMatchID: &zero})
			if err != nil || len(v) != 1 || v[0].TakerOrderID != 2 {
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

func TestMarginOrderValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := margin.GetOpenOrders(ctx, nil, margin.OrderScope{Isolated: true}); err == nil {
		t.Error("isolated order query needs a symbol")
	}
	if _, err := margin.CancelOrder(ctx, nil, margin.OrderReference{OrderScope: margin.OrderScope{Symbol: "ETHUSDT"}}, ""); err == nil {
		t.Error("cancel needs an order reference")
	}
	if _, err := margin.GetPreventedMatches(ctx, nil, margin.PreventedMatchesFilter{OrderScope: margin.OrderScope{Symbol: "ETHUSDT"}}); err == nil {
		t.Error("prevented matches requires match or order ID")
	}
}
