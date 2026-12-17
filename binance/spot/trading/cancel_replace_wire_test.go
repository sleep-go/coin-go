package trading_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

func TestCancelReplaceWireREST(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodPost || r.URL.Path != "/api/v3/order/cancelReplace" || q.Get("signature") == "" || q.Get("timestamp") == "" {
			t.Errorf("unexpected %s %s", r.Method, r.URL)
		}
		if q.Get("strategyType") != "1000007" || q.Get("cancelOrderId") != "9007199254740993" || q.Get("cancelReplaceMode") != "ALLOW_FAILURE" {
			t.Errorf("incorrect strategy/cancel params %s", q.Encode())
		}
		if q.Get("type") == "MARKET" {
			if q.Has("quantity") || q.Get("quoteOrderQty") != "20.01234000" {
				t.Errorf("market order must send only quote quantity: %s", q.Encode())
			}
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"code":-2021,"msg":"Order cancel-replace partially failed.","data":{"cancelResult":"SUCCESS","newOrderResult":"FAILURE","cancelResponse":{"orderId":9007199254740993,"cummulativeQuoteQty":"13.01"},"newOrderResponse":{"code":-2010,"msg":"Rejected"}}}`))
			return
		}
		for k, v := range map[string]string{"quantity": "1", "pegPriceType": "PRIMARY_PEG", "pegOffsetType": "PRICE_LEVEL", "pegOffsetValue": "0", "quoteNotionalLimit": "21.01234000"} {
			if q.Get(k) != v {
				t.Errorf("%s = %q; want %q", k, q.Get(k), v)
			}
		}
		_, _ = w.Write([]byte(`{"cancelResult":"SUCCESS","newOrderResult":"SUCCESS","cancelResponse":{"orderId":9007199254740993,"cummulativeQuoteQty":"8.001"},"newOrderResponse":{"orderId":9007199254740994,"cummulativeQuoteQty":"7.002"}}`))
	}))
	t.Cleanup(server.Close)
	client := binance.NewClient("offline", "mock-only", server.URL)
	got, err := trading.NewCancelReplace(client, "BTCUSDT").
		SetSide("BUY").SetType("MARKET").SetQuoteOrderQty("20.01234000").SetStrategyType(1000007).
		SetCancelOrderId(9007199254740993).SetCancelReplaceMode("ALLOW_FAILURE").Call(ctx)
	// A partial HTTP failure remains an inspectable outcome, as in the existing API.
	if err != nil || got == nil || got.Code != -2021 || got.Data == nil || got.Data.CancelResponse == nil ||
		got.Data.CancelResponse.OrderId != 9007199254740993 || got.Data.CancelResponse.CumulativeQuoteQty != "13.01" || got.Data.NewOrderResponse.Code != -2010 {
		t.Fatalf("partial cancel-replace result %#v; %v", got, err)
	}

	zero := int64(0)
	opts := trading.CancelReplaceOptions{PegPriceType: "PRIMARY_PEG", PegOffsetType: "PRICE_LEVEL", PegOffsetValue: &zero, QuoteNotionalLimit: "21.01234000"}
	got, err = trading.NewCancelReplaceWithOptions(client, "BTCUSDT", opts).
		SetSide("BUY").SetType("LIMIT").SetQuantity("1").SetTimeInForce("GTC").SetStrategyType(1000007).
		SetCancelOrderId(9007199254740993).SetCancelReplaceMode("ALLOW_FAILURE").Call(ctx)
	if err != nil || got == nil || got.CancelResponse == nil || got.NewOrderResponse == nil ||
		got.CancelResponse.CumulativeQuoteQty != "8.001" || got.NewOrderResponse.CumulativeQuoteQty != "7.002" {
		t.Fatalf("successful cancel-replace result %#v; %v", got, err)
	}
}

func TestCancelReplaceWireWS(t *testing.T) {
	zero := int64(0)
	client, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var m orderWSMessage
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if m.Method != "order.cancelReplace" {
			t.Errorf("method %q", m.Method)
		}
		for k, v := range map[string]string{"strategyType": "1000007", "pegOffsetValue": "0", "quoteNotionalLimit": `"21.01234000"`} {
			if string(m.Params[k]) != v {
				t.Errorf("%s = %s; want %s", k, m.Params[k], v)
			}
		}
		confirmOrderWSSignature(t, m, "cancelOrderId=9007199254740993&cancelReplaceMode=ALLOW_FAILURE&pegOffsetType=PRICE_LEVEL&pegOffsetValue=0&pegPriceType=PRIMARY_PEG&quantity=1&quoteNotionalLimit=21.01234000&side=BUY&strategyType=1000007&symbol=BTCUSDT&timeInForce=GTC&timestamp=@TIMESTAMP@&type=LIMIT")
		if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"cancelResult": "SUCCESS", "newOrderResult": "SUCCESS"}}); err != nil {
			t.Error(err)
		}
	})
	opts := trading.CancelReplaceOptions{PegPriceType: "PRIMARY_PEG", PegOffsetType: "PRICE_LEVEL", PegOffsetValue: &zero, QuoteNotionalLimit: "21.01234000"}
	req := trading.NewWsApiCancelReplaceWithOptions(client, opts)
	req.SetSymbol("BTCUSDT").SetSide("BUY").SetType("LIMIT").SetQuantity("1").SetTimeInForce("GTC").SetStrategyType(1000007).
		SetCancelOrderId(9007199254740993).SetCancelReplaceMode("ALLOW_FAILURE")
	got, err := req.Send(ctx)
	if err != nil || got == nil || got.Result == nil || got.Result.NewOrderResult != "SUCCESS" {
		t.Fatalf("result %#v; %v", got, err)
	}
}
