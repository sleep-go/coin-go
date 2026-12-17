package market_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/general"
	"github.com/sleep-go/coin-go/binance/spot/market"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestPublicSpotWS(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for _, method := range []string{"ping", "time", "executionRules", "referencePrice", "referencePrice.calculation", "blockTrades.historical"} {
			var m struct {
				ID     string
				Method string
				Params map[string]json.RawMessage
			}
			if err := conn.ReadJSON(&m); err != nil {
				t.Error(err)
				return
			}
			if m.Method != method || m.Params["apiKey"] != nil {
				t.Errorf("wire method: %s credentials=%s", m.Method, m.Params["apiKey"])
			}
			payload := map[string]any{"id": m.ID, "status": 200, "result": map[string]any{}}
			switch method {
			case "time":
				payload["result"] = map[string]any{"serverTime": int64(9007199254740993)}
			case "executionRules":
				if string(m.Params["symbols"]) != `["BTCUSDT","ETHUSDT"]` {
					t.Errorf("symbols %s", m.Params["symbols"])
				}
				payload["result"] = map[string]any{"symbolRules": []any{}}
			case "referencePrice":
				payload["status"] = 400
				delete(payload, "result")
				payload["error"] = map[string]any{"code": -2043, "msg": "missing reference price"}
			case "referencePrice.calculation":
				if string(m.Params["symbolStatus"]) != `"TRADING"` {
					t.Errorf("status %s", m.Params["symbolStatus"])
				}
				payload["result"] = map[string]any{"symbol": "BTCUSDT", "calculationType": "EXTERNAL", "externalCalculationId": 42}
			case "blockTrades.historical":
				if string(m.Params["fromId"]) != "0" || m.Params["limit"] != nil {
					t.Errorf("params %+v", m.Params)
				}
				payload["result"] = []any{map[string]any{"id": 1, "price": "0.00000000001"}}
			}
			if err := conn.WriteJSON(payload); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer s.Close()
	c := binance.NewWsApiHMACClient("must-not-send", "secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := general.WSPing(ctx, c); err != nil {
		t.Fatal(err)
	}
	if got, err := general.WSServerTime(ctx, c); err != nil || got != 9007199254740993 {
		t.Fatalf("time %d %v", got, err)
	}
	if got, err := general.WSExecutionRules(ctx, c, general.ExecutionRulesFilter{Symbols: []string{"BTCUSDT", "ETHUSDT"}}); err != nil || got == nil {
		t.Fatalf("rules %v %v", got, err)
	}
	var e *apierrors.Error
	if _, err := market.NewReferencePrice(c, "BTCUSDT").Send(ctx); !errors.As(err, &e) || e.Code != -2043 {
		t.Fatal(err)
	}
	if got, err := market.NewReferencePriceCalculation(c, "BTCUSDT").SetSymbolStatus("TRADING").Send(ctx); err != nil || got.ExternalCalculationID == nil || *got.ExternalCalculationID != 42 {
		t.Fatalf("calc %v %v", got, err)
	}
	if got, err := market.WSHistoricalBlockTrades(ctx, c, "BTCUSDT", 0, 0); err != nil || len(got) != 1 || got[0].Price != "0.00000000001" {
		t.Fatalf("block trades %v %v", got, err)
	}
}
