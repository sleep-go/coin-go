package trading_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

func TestCancelReplaceCumulativeQuoteCompatibility(t *testing.T) {
	for _, tc := range []struct {
		name, order, want string
	}{
		{"Binance only", `{"cummulativeQuoteQty":"52.000000000000000003"}`, "52.000000000000000003"},
		{"legacy SDK only", `{"cumulativeQuoteQty":"11.000000000000000001"}`, "11.000000000000000001"},
		{"both canonical wins", `{"cummulativeQuoteQty":"9.0100","cumulativeQuoteQty":"71"}`, "9.0100"},
		{"both canonical zero wins", `{"cumulativeQuoteQty":"73","cummulativeQuoteQty":"0"}`, "0"},
		{"both canonical null wins", `{"cumulativeQuoteQty":"74","cummulativeQuoteQty":null}`, ""},
	} {
		for _, partial := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s partial=%t", tc.name, partial), func(t *testing.T) {
				status := http.StatusOK
				payload := fmt.Sprintf(`{"cancelResult":"SUCCESS","newOrderResult":"SUCCESS","cancelResponse":%s,"newOrderResponse":%s}`, tc.order, tc.order)
				if partial {
					status = http.StatusConflict
					payload = fmt.Sprintf(`{"code":-2021,"msg":"partial fixture","data":%s}`, payload)
				}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost || r.URL.Path != "/api/v3/order/cancelReplace" {
						t.Errorf("request %s %s", r.Method, r.URL)
					}
					w.WriteHeader(status)
					_, _ = w.Write([]byte(payload))
				}))
				t.Cleanup(server.Close)
				client := binance.NewClient("fixture", "offline-secret", server.URL)
				reply, err := trading.NewCancelReplace(client, "BTCUSDT").SetSide("BUY").SetType("MARKET").SetQuantity("1").
					SetCancelReplaceMode("ALLOW_FAILURE").SetCancelOrderId(42).Call(context.Background())
				if err != nil || reply == nil {
					t.Fatalf("response %#v; %v", reply, err)
				}
				var cancelQuoted, newQuoted string
				if partial {
					if reply.Code != -2021 || reply.Data == nil || reply.Data.CancelResponse == nil {
						t.Fatalf("lost partial outcome: %#v", reply)
					}
					cancelQuoted = reply.Data.CancelResponse.CumulativeQuoteQty
					newQuoted = reply.Data.NewOrderResponse.CumulativeQuoteQty
				} else {
					if reply.CancelResponse == nil || reply.NewOrderResponse == nil {
						t.Fatalf("lost success outcome: %#v", reply)
					}
					cancelQuoted = reply.CancelResponse.CumulativeQuoteQty
					newQuoted = reply.NewOrderResponse.CumulativeQuoteQty
				}
				if cancelQuoted != tc.want || newQuoted != tc.want {
					t.Fatalf("cumulative cancel=%q new=%q; want %q", cancelQuoted, newQuoted, tc.want)
				}
				wire, err := json.Marshal(reply)
				if err != nil {
					t.Fatal(err)
				}
				assertCancelReplaceQuoteWire(t, wire, partial, tc.want)
				// Legacy JSON emitted above must be replayable.
				if err := json.Unmarshal(wire, reply); err != nil {
					t.Fatalf("replay %s: %v", wire, err)
				}
				if partial {
					cancelQuoted = reply.Data.CancelResponse.CumulativeQuoteQty
					newQuoted = reply.Data.NewOrderResponse.CumulativeQuoteQty
				} else {
					cancelQuoted = reply.CancelResponse.CumulativeQuoteQty
					newQuoted = reply.NewOrderResponse.CumulativeQuoteQty
				}
				if cancelQuoted != tc.want || newQuoted != tc.want {
					t.Fatalf("round trip cancel=%q new=%q; want %q", cancelQuoted, newQuoted, tc.want)
				}
			})
		}
	}
}

func assertCancelReplaceQuoteWire(t *testing.T, wire []byte, partial bool, want string) {
	t.Helper()
	var result map[string]json.RawMessage
	if err := json.Unmarshal(wire, &result); err != nil {
		t.Fatal(err)
	}
	if partial {
		var data map[string]json.RawMessage
		if err := json.Unmarshal(result["data"], &data); err != nil {
			t.Fatal(err)
		}
		result = data
	}
	for _, key := range []string{"cancelResponse", "newOrderResponse"} {
		var order map[string]json.RawMessage
		if err := json.Unmarshal(result[key], &order); err != nil {
			t.Fatal(err)
		}
		if _, ok := order["cummulativeQuoteQty"]; ok {
			t.Errorf("changed serialized %s key in %s", key, wire)
		}
		value, present := order["cumulativeQuoteQty"]
		if want == "" {
			if present {
				t.Errorf("empty %s value was not omitted in %s", key, wire)
			}
			continue
		}
		var qty string
		if err := json.Unmarshal(value, &qty); err != nil || qty != want {
			t.Errorf("%s quantity %s; want %q (%v)", key, value, want, err)
		}
	}
}

func TestWSCancelReplaceCumulativeQuoteCompatibility(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var req orderWSMessage
		if err := ws.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Method != "order.cancelReplace" {
			t.Errorf("method %q", req.Method)
		}
		result := json.RawMessage(`{"cancelResult":"SUCCESS","newOrderResult":"SUCCESS","cancelResponse":{"cummulativeQuoteQty":"123.4500","cumulativeQuoteQty":"78"},"newOrderResponse":{"cumulativeQuoteQty":"0"}}`)
		if err := ws.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": result}); err != nil {
			t.Error(err)
		}
	})
	req := trading.NewWsApiCancelReplace(c)
	req.SetSymbol("BTCUSDT").SetType("MARKET").SetSide("BUY").SetQuantity("1").SetCancelReplaceMode("ALLOW_FAILURE").SetCancelOrderId(42)
	got, err := req.Send(ctx)
	if err != nil || got == nil || got.Result == nil || got.Result.CancelResponse == nil || got.Result.NewOrderResponse == nil ||
		got.Result.CancelResponse.CumulativeQuoteQty != "123.4500" || got.Result.NewOrderResponse.CumulativeQuoteQty != "0" {
		t.Fatalf("JSON WS result %#v; %v", got, err)
	}
}
