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
	"github.com/sleep-go/coin-go/binance/spot/account"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

const orderQueryFixture = `{"orderId":12569099453,"price":"87523.83710000","trailingDelta":10,"trailingTime":-1,"usedSor":false,"workingFloor":"SOR","pegPriceType":"PRIMARY_PEG","pegOffsetType":"PRICE_LEVEL","pegOffsetValue":0,"peggedPrice":"87523.83710000","expiryReason":"INSUFFICIENT_LIQUIDITY"}`
const orderListQueryFixture = `[` + orderQueryFixture + `,{"orderId":42,"trailingDelta":"20"},{"orderId":43}]`

func checkSpotOrderDetails(t *testing.T, got any) {
	t.Helper()
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{
		"orderId": "12569099453", "price": `"87523.83710000"`, "trailingDelta": `"10"`, "trailingTime": "-1",
		"usedSor": "false", "workingFloor": `"SOR"`, "pegPriceType": `"PRIMARY_PEG"`, "pegOffsetType": `"PRICE_LEVEL"`,
		"pegOffsetValue": "0", "peggedPrice": `"87523.83710000"`, "expiryReason": `"INSUFFICIENT_LIQUIDITY"`,
	} {
		if string(fields[k]) != want {
			t.Errorf("%s = %s; want %s", k, fields[k], want)
		}
	}
}

func TestSpotOrderDetailsREST(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/order":
			fmt.Fprint(w, orderQueryFixture)
		case "/api/v3/openOrders", "/api/v3/allOrders":
			fmt.Fprint(w, orderListQueryFixture)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	c := binance.NewClient("fixture", "test-secret", server.URL)
	ctx := context.Background()
	order := trading.NewQueryOrder(c, "BTCUSDT").SetOrderId(12569099453)
	single, err := order.Call(ctx)
	if err != nil {
		t.Fatal(err)
	}
	checkSpotOrderDetails(t, single)
	open, err := order.CallOpenOrders(ctx)
	if err != nil || len(open) != 3 {
		t.Fatalf("openOrders: %+v, %v", open, err)
	}
	checkSpotOrderDetails(t, open[0])
	all, err := account.NewAllOrders(c, "BTCUSDT", 0).Call(ctx)
	if err != nil || len(all) != 3 {
		t.Fatalf("allOrders: %+v, %v", all, err)
	}
	checkSpotOrderDetails(t, all[0])
	if open[1].TrailingDelta != "20" || all[1].TrailingDelta != "20" || open[2].TrailingDelta != "" || all[2].TrailingDelta != "" {
		t.Fatal("quoted and omitted trailingDelta must preserve legacy Go string values")
	}
}

func TestSpotOrderDetailsWS(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		for _, method := range []string{"order.status", "openOrders.status", "allOrders"} {
			var req orderWSMessage
			if err := ws.ReadJSON(&req); err != nil {
				return // The client closes here if a preceding response failed to decode.
			}
			if req.Method != method {
				t.Errorf("got %s, want %s", req.Method, method)
			}
			body := orderListQueryFixture
			if method == "order.status" {
				body = orderQueryFixture
			}
			if err := ws.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": json.RawMessage(body)}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	order := trading.NewWsApiQueryOrder(c)
	single, err := order.SetSymbol("BTCUSDT").SetOrderId(12569099453).Send(ctx)
	if err != nil {
		t.Fatal(err)
	}
	checkSpotOrderDetails(t, single.Result)
	open, err := order.SendOpenOrders(ctx)
	if err != nil || len(open.Result) != 3 {
		t.Fatalf("openOrders.status: %+v, %v", open, err)
	}
	checkSpotOrderDetails(t, open.Result[0])
	all, err := account.NewWsApiAllOrders(c).SetSymbol("BTCUSDT").Send(ctx)
	if err != nil || len(all.Result) != 3 {
		t.Fatalf("allOrders: %+v, %v", all, err)
	}
	checkSpotOrderDetails(t, all.Result[0])
}
