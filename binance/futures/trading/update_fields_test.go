package trading

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestAmendmentRESTFields(t *testing.T) {
	const id int64 = 9007199254740993
	const price = "1.000000000000000001"
	const qty = "0.123456789123456789"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodPut || q.Get("signature") == "" {
			t.Errorf("unexpected method or missing signature")
		}
		switch r.URL.Path {
		case "/fapi/v1/order":
			if q.Get("modifyId") != "0" || q.Get("reduceOnly") != "false" || q.Get("price") != price || q.Get("quantity") != qty {
				t.Errorf("single modification fields: %v", q)
			}
			fmt.Fprintf(w, `{"modifyId":0,"price":%q,"origQty":%q}`, price, qty)
		case "/fapi/v1/batchOrders":
			var rows []map[string]json.RawMessage
			if err := json.Unmarshal([]byte(q.Get("batchOrders")), &rows); err != nil || len(rows) != 2 {
				t.Errorf("bad batch: %v", err)
				return
			}
			if string(rows[0]["modifyId"]) != "9007199254740993" || string(rows[0]["price"]) != fmt.Sprintf("%q", price) || string(rows[0]["quantity"]) != fmt.Sprintf("%q", qty) || rows[1]["modifyId"] != nil {
				t.Errorf("bad rows: %v", rows)
			}
			fmt.Fprintf(w, `[{"modifyId":%d},{"code":-2011,"msg":"Unknown order"}]`, id)
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("test-key", "test-secret", s.URL)
	ctx := context.Background()
	base := NewUpdateOrder(c, "BTCUSDT").SetSide("BUY").SetOrderId(12).SetPrice(price).SetQuantity(qty)
	single, err := base.SetModifyID(0).SetReduceOnly(false).Call(ctx)
	if err != nil || single.ModifyID == nil || *single.ModifyID != 0 || single.Price != price {
		t.Fatalf("%+v %v", single, err)
	}
	a := (&UpdateOrderRequest{Symbol: "BTCUSDT"}).SetPrice(price).SetQuantity(qty).SetModifyID(id)
	if _, err := base.CallBatch(ctx, []*UpdateOrderRequest{base}); err == nil {
		t.Fatal("single-only reduceOnly accepted for batch")
	}
	batch, err := base.CallBatch(ctx, []*UpdateOrderRequest{a, {Symbol: "ETHUSDT"}})
	if err != nil || len(batch) != 2 || batch[0].ModifyID == nil || *batch[0].ModifyID != id || batch[1].ModifyID != nil || batch[1].Code != -2011 {
		t.Fatalf("%+v %v", batch, err)
	}
}
