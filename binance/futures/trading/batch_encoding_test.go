package trading

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestBatchPayloadContainsOnlyOrderFields(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var orders []map[string]any
		if err := json.Unmarshal([]byte(r.URL.Query().Get("batchOrders")), &orders); err != nil || len(orders) != 1 {
			t.Errorf("invalid order payload: %v", err)
		} else {
			if orders[0]["symbol"] != "BTCUSDT" {
				t.Error("missing symbol")
			}
			for _, field := range []string{"APIKey", "SecretKey", "HTTPClient", "PrivateKey", "BaseURL", "Logger", "Debug"} {
				if _, ok := orders[0][field]; ok {
					t.Errorf("serialized client field %s", field)
				}
			}
		}
		io.WriteString(w, "[]")
	}))
	defer s.Close()
	c := binance.NewClient("test", "offline-test", s.URL)
	ctx := context.Background()
	create := NewOrder(c, "BTCUSDT").SetSide("BUY").SetType("MARKET").SetQuantity("0.01")
	if _, err := create.CallBatch(ctx, []*CreateOrderRequest{create}); err != nil {
		t.Errorf("create batch: %v", err)
	}
	update := NewUpdateOrder(c, "BTCUSDT").SetSide("BUY").SetOrderId(123).SetPrice("1.23").SetQuantity("3")
	if _, err := update.CallBatch(ctx, []*UpdateOrderRequest{update}); err != nil {
		t.Errorf("modify batch: %v", err)
	}
}
