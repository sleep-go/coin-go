package ticker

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

func TestWSAPITickerPriceSymbols(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		var req struct {
			ID     string                     `json:"id"`
			Params map[string]json.RawMessage `json:"params"`
		}
		if err := conn.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		if got := string(req.Params["symbols"]); got != `["BTCUSDT","ETHUSDT"]` {
			t.Errorf("symbols JSON = %s", got)
		}
		if _, ok := req.Params["apiKey"]; ok {
			t.Error("public request included API key")
		}
		_ = conn.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": []any{}})
	}))
	defer s.Close()
	c := binance.NewWsApiHMACClient("fake-id", "fake-secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := NewWsApiTickerPrice(c).SetSymbols([]string{"BTCUSDT", "ETHUSDT"}).Send(ctx)
	if err != nil {
		t.Fatal(err)
	}
}
