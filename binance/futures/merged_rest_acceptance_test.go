package futures_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/market"
	"github.com/sleep-go/coin-go/binance/futures/trading"
)

// Fixtures exercise the post-integration REST behavior on loopback. The
// immediate acknowledgement has no fill prices; a read supplies actual fills.
func TestUSDMOrderAcknowledgementAndFillRead(t *testing.T) {
	const id = 9007199254740993
	const fillPrice = "60000.012345678901234567"
	const cumQuote = "0.600000000000000012"
	calls := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.Method
		q := r.URL.Query()
		if r.URL.Path != "/fapi/v1/order" || q.Get("symbol") != "BTCUSDT" ||
			q.Get("signature") == "" || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
			t.Error("wrong signed route, symbol or credentials")
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodPost:
			if q.Get("newOrderRespType") != "ACK" || q.Get("newClientOrderId") != "mock-ack" {
				t.Error("missing expected acknowledgement options")
			}
			fmt.Fprintf(w, `{"symbol":"BTCUSDT","orderId":%d,"status":"NEW","executedQty":"0"}`, id)
		case http.MethodGet:
			if q.Get("orderId") != "9007199254740993" {
				t.Error("order ID lost precision before query")
			}
			fmt.Fprintf(w, `{"symbol":"BTCUSDT","orderId":%d,"status":"FILLED","executedQty":"0.00001","avgPrice":%q,"cumQuote":%q}`, id, fillPrice, cumQuote)
		default:
			t.Errorf("unexpected HTTP method %s", r.Method)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	client := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	client.HTTPClient = server.Client()
	ctx := context.Background()
	ack, err := trading.NewOrder(client, "BTCUSDT").SetSide("BUY").SetType("LIMIT").
		SetTimeInForce("GTC").SetPrice(fillPrice).SetQuantity("0.00001").
		SetNewClientOrderId("mock-ack").SetNewOrderRespType("ACK").Call(ctx)
	if err != nil || ack == nil || int64(ack.OrderId) != id ||
		ack.Status != "NEW" || ack.ExecutedQty != "0" || ack.AvgPrice != "" || ack.CumQuote != "" {
		t.Fatalf("acknowledgement = %+v, %v", ack, err)
	}
	got, err := trading.NewQueryOrder(client, "BTCUSDT").SetOrderId(int64(ack.OrderId)).Call(ctx)
	if err != nil || got == nil || int64(got.OrderId) != id || got.Status != "FILLED" ||
		got.ExecutedQty != "0.00001" || got.AvgPrice != fillPrice || got.CumQuote != cumQuote {
		t.Fatalf("order query = %+v, %v", got, err)
	}
	if len(calls) != 2 || <-calls != http.MethodPost || <-calls != http.MethodGet {
		t.Fatal("expected exactly one acknowledgement and one explicit query")
	}
}

func TestUSDMAssetIndexIncludesCOINMSettlementAsset(t *testing.T) {
	const coinIndex = "60000.012345678901234567"
	calls := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls <- r.URL.RawQuery
		if r.Method != http.MethodGet || r.URL.Path != "/fapi/v1/assetIndex" || r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("asset index should use an unsigned public route")
			http.NotFound(w, r)
			return
		}
		switch r.URL.RawQuery {
		case "":
			fmt.Fprintf(w, `[{"symbol":"USDCUSDT","index":"1.0001"},{"symbol":"BTCUSD","index":%q,"time":1797400000000}]`, coinIndex)
		case "symbol=BTCUSD":
			fmt.Fprintf(w, `{"symbol":"BTCUSD","index":%q,"time":1797400000000}`, coinIndex)
		default:
			t.Error("unexpected query")
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	client.HTTPClient = server.Client()
	idx := market.NewAssetIndex(client)
	ctx := context.Background()
	all, err := idx.CallAll(ctx)
	if err != nil || len(all) != 2 || all[0] == nil || all[1] == nil ||
		all[0].Symbol != "USDCUSDT" || all[1].Symbol != "BTCUSD" ||
		all[1].Index != coinIndex || all[1].Time != 1797400000000 {
		t.Fatalf("mixed asset index = %+v, %v", all, err)
	}
	one, err := idx.Call(ctx, "BTCUSD")
	if err != nil || one == nil || one.Symbol != "BTCUSD" ||
		one.Index != coinIndex || one.Time != 1797400000000 {
		t.Fatalf("BTCUSD asset index = %+v, %v", one, err)
	}
	if len(calls) != 2 {
		t.Fatal("expected two public requests")
	}
}
