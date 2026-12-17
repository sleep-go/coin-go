package trading_test

import (
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

func wsOPOBase() trading.OPOBase {
	zero := int64(0)
	return trading.OPOBase{Symbol: "BTCUSDT", WorkingSide: "BUY", PendingSide: "SELL", WorkingQuantity: "0.0001", Working: trading.WorkingOrder{Type: "LIMIT", Price: "101496.12345", TimeInForce: "GTC", PegOffsetValue: &zero}}
}

func TestWSPlaceOPO(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var m orderWSMessage
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if m.Method != "orderList.place.opo" {
			t.Errorf("method %q", m.Method)
		}
		for k, want := range map[string]string{"workingPrice": `"101496.12345"`, "workingQuantity": `"0.0001"`, "workingPegOffsetValue": "0", "pendingTrailingDelta": "250.125"} {
			if string(m.Params[k]) != want {
				t.Errorf("%s: %s", k, m.Params[k])
			}
		}
		confirmOrderWSSignature(t, m, "pendingSide=SELL&pendingTrailingDelta=250.125&pendingType=STOP_LOSS&symbol=BTCUSDT&timestamp=@TIMESTAMP@&workingPegOffsetValue=0&workingPrice=101496.12345&workingQuantity=0.0001&workingSide=BUY&workingTimeInForce=GTC&workingType=LIMIT")
		if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"orderListId": int64(9007199254740993), "orderReports": []any{map[string]any{"price": "101496.12345"}}}}); err != nil {
			t.Error(err)
		}
	})
	p := trading.OPOParams{OPOBase: wsOPOBase(), Pending: trading.PendingOrder{Type: "STOP_LOSS", TrailingDelta: "250.125"}}
	got, err := trading.WSPlaceOPO(ctx, c, p)
	if err != nil || got.OrderListID != 9007199254740993 || len(got.OrderReports) != 1 || got.OrderReports[0].Price != "101496.12345" {
		t.Fatalf("result: %+v %v", got, err)
	}
	p.Pending.TrailingDelta = "not-a-number"
	if _, err := trading.WSPlaceOPO(ctx, nil, p); err == nil {
		t.Fatal("invalid decimal accepted")
	}
}

func TestWSPlaceOPOCO(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var m orderWSMessage
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if m.Method != "orderList.place.opoco" {
			t.Errorf("method %q", m.Method)
		}
		for k, want := range map[string]string{"pendingAboveType": `"LIMIT_MAKER"`, "pendingAbovePrice": `"110"`, "pendingBelowType": `"STOP_LOSS"`, "pendingBelowTrailingDelta": "30.125", "pendingAbovePegOffsetValue": "4"} {
			if string(m.Params[k]) != want {
				t.Errorf("%s: %s", k, m.Params[k])
			}
		}
		confirmOrderWSSignature(t, m, "pendingAbovePegOffsetValue=4&pendingAbovePrice=110&pendingAboveType=LIMIT_MAKER&pendingBelowTrailingDelta=30.125&pendingBelowType=STOP_LOSS&pendingSide=SELL&symbol=BTCUSDT&timestamp=@TIMESTAMP@&workingPegOffsetValue=0&workingPrice=101496.12345&workingQuantity=0.0001&workingSide=BUY&workingTimeInForce=GTC&workingType=LIMIT")
		if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"orderListId": 7, "orders": []any{map[string]any{"orderId": int64(9007199254740993)}}}}); err != nil {
			t.Error(err)
		}
	})
	offset := int64(4)
	p := trading.OPOCOParams{OPOBase: wsOPOBase(), PendingAbove: trading.PendingOrder{Type: "LIMIT_MAKER", Price: "110", PegOffsetValue: &offset}, PendingBelow: trading.PendingOrder{Type: "STOP_LOSS", TrailingDelta: "30.125"}}
	got, err := trading.WSPlaceOPOCO(ctx, c, p)
	if err != nil || got.OrderListID != 7 || len(got.Orders) != 1 || got.Orders[0].OrderID != 9007199254740993 {
		t.Fatalf("result: %+v %v", got, err)
	}
	p.PendingAbove.Type = ""
	if _, err := trading.WSPlaceOPOCO(ctx, nil, p); err == nil {
		t.Fatal("missing pending-above type accepted")
	}
}
