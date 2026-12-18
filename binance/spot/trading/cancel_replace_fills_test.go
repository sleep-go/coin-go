package trading_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

const fillObject = `{"price":"0.0123456789","qty":"0.000001","commission":"0.00000001","commissionAsset":"BNB","tradeId":9007199254740993}`

func TestRESTRoundTripCancelReplaceFills(t *testing.T) {
	for _, tc := range []struct {
		name, fills         string
		partial, typed, bad bool
	}{
		{"object", `[` + fillObject + `]`, false, true, false},
		{"partial object", `[` + fillObject + `]`, true, true, false},
		{"legacy", `["legacy-id"]`, false, false, false},
		{"partial legacy", `["legacy-id"]`, true, false, false},
		{"empty", `[]`, false, false, false},
		{"malformed", `[13]`, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status := http.StatusOK
			wire := `{"newOrderResult":"SUCCESS","cancelResponse":{"cumulativeQuoteQty":"11","cummulativeQuoteQty":"9.00"},"newOrderResponse":{"orderId":9007199254740994,"cumulativeQuoteQty":"1.2500","fills":` + tc.fills + `}}`
			if tc.partial {
				status = http.StatusConflict
				wire = `{"code":-2021,"msg":"partially failed","data":` + wire + `}`
			}
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/api/v3/order/cancelReplace" {
					t.Errorf("request %s %s", r.Method, r.URL)
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(wire))
			}))
			t.Cleanup(s.Close)
			c := binance.NewClient("fixture", "mock-only", s.URL)
			got, err := trading.NewCancelReplace(c, "BTCUSDT").SetSide("BUY").SetType("MARKET").SetQuantity("1").
				SetCancelReplaceMode("ALLOW_FAILURE").SetCancelOrderId(42).Call(context.Background())
			if tc.bad {
				if got != nil || err == nil {
					t.Fatalf("malformed: %#v %v", got, err)
				}
				return
			}
			if got == nil || err != nil {
				t.Fatalf("result %#v; %v", got, err)
			}
			var typed []trading.CancelReplaceFill
			var legacy []string
			if tc.partial {
				if got.Code != -2021 || got.Data == nil || got.Data.NewOrderResult != "SUCCESS" || got.Data.NewOrderResponse.OrderId != 9007199254740994 || got.Data.CancelResponse == nil || got.Data.CancelResponse.CumulativeQuoteQty != "9.00" || got.Data.NewOrderResponse.CumulativeQuoteQty != "1.2500" || got.NewOrderFillDetails != nil {
					t.Fatalf("partial result %#v", got)
				}
				typed = got.PartialNewOrderFillDetails
				legacy = got.Data.NewOrderResponse.Fills
			} else {
				if got.NewOrderResult != "SUCCESS" || got.NewOrderResponse == nil || got.NewOrderResponse.OrderId != 9007199254740994 || got.CancelResponse == nil || got.CancelResponse.CumulativeQuoteQty != "9.00" || got.NewOrderResponse.CumulativeQuoteQty != "1.2500" || got.PartialNewOrderFillDetails != nil {
					t.Fatalf("success result %#v", got)
				}
				typed = got.NewOrderFillDetails
				legacy = got.NewOrderResponse.Fills
			}
			switch {
			case tc.typed:
				if legacy != nil || len(typed) != 1 || typed[0].TradeID != 9007199254740993 || typed[0].Price != "0.0123456789" || typed[0].Qty != "0.000001" || typed[0].Commission != "0.00000001" || typed[0].CommissionAsset != "BNB" {
					t.Fatalf("typed %#v legacy %#v", typed, legacy)
				}
			case tc.fills == "[]":
				if legacy == nil || len(legacy) != 0 || typed != nil {
					t.Fatalf("typed %#v legacy %#v", typed, legacy)
				}
			default:
				if len(legacy) != 1 || legacy[0] != "legacy-id" || typed != nil {
					t.Fatalf("typed %#v legacy %#v", typed, legacy)
				}
			}
			encoded, err := json.Marshal(got)
			if err != nil || tc.fills != "[]" && !strings.Contains(string(encoded), `"fills":`+tc.fills) || strings.Contains(string(encoded), "FillDetails") || strings.Contains(string(encoded), "cummulativeQuoteQty") || !strings.Contains(string(encoded), `"cumulativeQuoteQty":"1.2500"`) {
				t.Fatalf("round trip %s; %v", encoded, err)
			}
		})
	}
}

func TestWSCancelReplaceObjectFills(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var m orderWSMessage
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if m.Method != "order.cancelReplace" {
			t.Errorf("method %q", m.Method)
		}
		result := json.RawMessage(`{"newOrderResult":"SUCCESS","newOrderResponse":{"cummulativeQuoteQty":"0","cumulativeQuoteQty":"3.50","fills":[` + fillObject + `]}}`)
		if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": result}); err != nil {
			t.Error(err)
		}
	})
	req := trading.NewWsApiCancelReplace(c)
	req.SetSymbol("BTCUSDT").SetType("MARKET").SetSide("BUY").SetQuantity("1").SetCancelReplaceMode("ALLOW_FAILURE").SetCancelOrderId(42)
	got, err := req.Send(ctx)
	if err != nil || got == nil || got.Result == nil || len(got.Result.NewOrderFillDetails) != 1 || got.Result.NewOrderFillDetails[0].TradeID != 9007199254740993 || got.Result.NewOrderResponse == nil || got.Result.NewOrderResponse.CumulativeQuoteQty != "0" {
		t.Fatalf("WS: %#v; %v", got, err)
	}
}
