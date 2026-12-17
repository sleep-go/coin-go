package stream_test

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
	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestPrivateConditionalEventsOverSocket(t *testing.T) {
	frames := []string{
		`{"e":"ALGO_UPDATE","E":1,"T":1,"o":{"aid":9007199254740993,"caid":"demo-trailing","at":"CONDITIONAL","s":"BTCUSDT","o":"TRAILING_STOP_MARKET","X":"NEW","ia":false,"tp":"789.012345678901234567"}}`,
		`{"e":"ALGO_UPDATE","E":2,"T":2,"o":{"aid":9007199254740993,"caid":"demo-trailing","at":"CONDITIONAL","s":"BTCUSDT","o":"TRAILING_STOP_MARKET","X":"NEW","ia":true,"tp":"789.012345678901234567"}}`,
		`{"e":"ALGO_UPDATE","E":3,"T":3,"o":{"aid":17,"o":"TAKE_PROFIT_MARKET","X":"TRIGGERED","ai":"9007199254740997","ap":"1234.98000000","aq":"0.00500000000000000001","act":"MARKET","tt":3,"pP":true,"cp":true}}`,
		`{"e":"ALGO_UPDATE","E":4,"o":{"aid":18,"o":"CHASE","X":"NEW","spt":"ChaseRatio","spv":"0.010","splv":"0.015"}}`,
		`{"e":"CONDITIONAL_ORDER_TRIGGER_REJECT","E":5,"T":4,"or":{"s":"ETHUSDT","i":9007199254740995,"r":"Order could not be filled immediately"}}`,
		`{"e":"listenKeyExpired","E":6}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/private/ws" || q.Get("listenKey") != "fixture-key" || q.Get("events") != "ALGO_UPDATE/CONDITIONAL_ORDER_TRIGGER_REJECT" {
			t.Errorf("bad route %s", r.URL)
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		for _, frame := range frames {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var i int
	err := c.UserData(ctx, "fixture-key", []string{"ALGO_UPDATE", "CONDITIONAL_ORDER_TRIGGER_REJECT"}, func(e stream.UserEvent) error {
		if i >= len(frames) || string(e.Raw) != frames[i] {
			t.Errorf("unexpected or modified event %s", e.Raw)
		}
		i++
		switch i {
		case 1, 2:
			got, err := e.DecodeAlgoOrderUpdate()
			if err != nil || got.Order.AlgoID != 9007199254740993 || got.Order.Status != "NEW" || got.Order.Activated == nil || *got.Order.Activated != (i == 2) || got.Order.TriggerPrice != "789.012345678901234567" {
				t.Errorf("%+v %v", got, err)
			}
		case 3:
			got, err := e.DecodeAlgoOrderUpdate()
			if err != nil || got.Order.Status != "TRIGGERED" || got.Order.Activated != nil || got.Order.ActualOrderID != "9007199254740997" || got.Order.ExecutedQuantity != "0.00500000000000000001" || !got.Order.ClosePosition || !got.Order.PriceProtect {
				t.Errorf("%+v %v", got, err)
			}
		case 4:
			got, err := e.DecodeAlgoOrderUpdate()
			if err != nil || got.Order.SubPriceType != "ChaseRatio" || got.Order.SubPriceValue != "0.010" || got.Order.SubPriceLimitValue != "0.015" {
				t.Errorf("%+v %v", got, err)
			}
		case 5:
			got, err := e.DecodeConditionalOrderTriggerReject()
			if err != nil || got.Order.OrderID != 9007199254740995 || got.Order.Symbol != "ETHUSDT" || got.Order.Reason != "Order could not be filled immediately" {
				t.Errorf("%+v %v", got, err)
			}
		}
		return nil
	})
	if i != len(frames) || !errors.Is(err, stream.ErrListenKeyExpired) {
		t.Fatalf("events=%d err=%v", i, err)
	}
}

func TestPrivateConditionalDecodeRejectsBadPayload(t *testing.T) {
	for _, tc := range []struct{ kind, payload string }{
		{"ACCOUNT_UPDATE", `{"o":{}}`},
		{"ALGO_UPDATE", `{"o":null}`},
		{"ALGO_UPDATE", `{"o":{"ia":"false"}}`},
	} {
		e := stream.UserEvent{Type: tc.kind, Raw: json.RawMessage(tc.payload)}
		if _, err := e.DecodeAlgoOrderUpdate(); err == nil {
			t.Errorf("unexpectedly decoded %s", tc.payload)
		}
	}
	e := stream.UserEvent{Type: "CONDITIONAL_ORDER_TRIGGER_REJECT", Raw: json.RawMessage(`{}`)}
	if _, err := e.DecodeConditionalOrderTriggerReject(); err == nil {
		t.Error("decoded absent order")
	}
}
