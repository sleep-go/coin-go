package wsapi

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/trading"
)

func TestTradeMethods(t *testing.T) {
	const largeID = 9007199254740993
	closePosition := false
	expected := map[string]map[string]string{
		"order.place":      {"goodTillDate": "1773542400000", "quantity": `"0.010000000000000001"`, "reduceOnly": `"false"`},
		"order.cancel":     {"orderId": "9007199254740993"},
		"order.modify":     {"orderId": "9007199254740993", "modifyId": "0", "price": `"80.010"`},
		"order.status":     {"origClientOrderId": `"fixture:+/01"`},
		"algoOrder.place":  {"closePosition": `"false"`, "triggerPrice": `"72.01"`},
		"algoOrder.cancel": {"algoId": "9007199254740993"},
	}
	seen := make(chan string, len(expected))
	c, ctx := loopback(t, func(r fixtureRequest) string {
		seen <- r.Method
		requireSignature(t, r)
		fields, ok := expected[r.Method]
		if !ok {
			t.Errorf("unexpected method %s", r.Method)
		}
		for k, v := range fields {
			if string(r.Params[k]) != v {
				t.Errorf("%s %s=%s; want %s", r.Method, k, r.Params[k], v)
			}
		}
		if r.Method == "algoOrder.cancel" {
			return `{"id":"$id","status":200,"result":{"algoId":9007199254740993,"code":"200","msg":"success"}}`
		}
		if r.Method == "algoOrder.place" {
			return `{"id":"$id","status":200,"result":{"algoId":9007199254740993}}`
		}
		return `{"id":"$id","status":200,"result":{"orderId":9007199254740993,"price":"80.010"}}`
	})
	id := OrderRef{Symbol: "BTCUSDT", OrderID: largeID}
	p := OrderParams{Symbol: id.Symbol, Side: "BUY", Type: "LIMIT", Quantity: "0.010000000000000001", Price: "80.010", ReduceOnly: &closePosition, GoodTillDate: 1773542400000}
	if a, err := c.PlaceOrder(ctx, p); err != nil || a.Result.OrderID != largeID {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := c.CancelOrder(ctx, id); err != nil {
		t.Fatal(err)
	}
	zero := int64(0)
	if _, err := c.ModifyOrder(ctx, ModifyOrderParams{OrderRef: id, Side: "BUY", Quantity: "0.01", Price: "80.010", ModifyID: &zero}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.OrderStatus(ctx, OrderRef{Symbol: id.Symbol, ClientOrderID: "fixture:+/01"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PlaceAlgoOrder(ctx, trading.AlgoOrderParams{AlgoType: "CONDITIONAL", Symbol: id.Symbol, Side: "SELL", Type: "STOP_MARKET", TriggerPrice: "72.01", ClosePosition: &closePosition}); err != nil {
		t.Fatal(err)
	}
	if a, err := c.CancelAlgoOrder(ctx, trading.AlgoID{ID: largeID}); err != nil || a.Result.AlgoID != largeID {
		t.Fatalf("%+v %v", a, err)
	}
	got := map[string]bool{}
	for range expected {
		select {
		case method := <-seen:
			got[method] = true
		default:
			t.Fatal("missing method")
		}
	}
	if len(got) != len(expected) {
		t.Errorf("seen=%v, want every trade method", got)
	}
}

func TestInvalidRequestsFailBeforeDial(t *testing.T) {
	c, err := New("", "", "ws://127.0.0.1:1/ws-fapi/v1")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx := context.Background()
	if _, err := c.CancelOrder(ctx, OrderRef{Symbol: "BTCUSDT"}); err == nil || err.Error() != "wsapi: positive orderId or origClientOrderId required" {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := c.Account(ctx); err == nil || err.Error() != "wsapi: missing API key" {
		t.Errorf("unexpected error: %v", err)
	}
}
