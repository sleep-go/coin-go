package account

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
)

func TestWSAPIMyTradesFilters(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		var req struct {
			ID     string                     `json:"id"`
			Method string                     `json:"method"`
			Params map[string]json.RawMessage `json:"params"`
		}
		if err := conn.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Method != "myTrades" || string(req.Params["orderId"]) != "123" || string(req.Params["fromId"]) != "45" {
			t.Errorf("unexpected WS myTrades method or filters: %q, orderId=%s, fromId=%s", req.Method, req.Params["orderId"], req.Params["fromId"])
		}
		_ = conn.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": []any{}})
	}))
	defer s.Close()
	c := binance.NewWsApiHMACClient("fake-id", "fake-secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := NewWsApiMyTrades(c).SetSymbol("BTCUSDT").SetOrderId(123).SetFromId(45).Send(ctx)
	if err != nil {
		t.Fatal(err)
	}
}
