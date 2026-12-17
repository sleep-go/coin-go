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

func TestOCOCurrentLegFieldsREST(t *testing.T) {
	zero := int64(0)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v3/orderList/oco" || r.Header.Get("X-MBX-APIKEY") != "offline" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		q := r.URL.Query()
		if q.Get("signature") == "" || q.Get("timestamp") == "" {
			t.Error("signed request missing")
		}
		expected := map[string]string{"symbol": "BTCUSDT", "aboveIcebergQty": "0.001", "belowIcebergQty": "0.0123", "abovePegPriceType": "PRIMARY_PEG", "abovePegOffsetType": "PRICE_LEVEL", "abovePegOffsetValue": "0", "aboveQuoteNotionalLimit": "250.00000000", "belowPegPriceType": "MARKET_PEG", "belowPegOffsetType": "PRICE_LEVEL", "belowPegOffsetValue": "0", "belowQuoteNotionalLimit": "300.01234567"}
		if q.Get("quantity") == "5" {
			expected = map[string]string{"aboveIcebergQty": "2", "belowIcebergQty": "3", "abovePegOffsetValue": "", "belowQuoteNotionalLimit": ""}
		}
		for k, v := range expected {
			if q.Get(k) != v {
				t.Errorf("%s = %q; want %q", k, q.Get(k), v)
			}
			if v == "" && q.Has(k) {
				t.Errorf("unexpected optional %s", k)
			}
		}
		_, _ = w.Write([]byte(`{"orderListId":41,"orderReports":[{"quoteNotionalLimit":"250.00000000","icebergQty":"0.001","pegPriceType":"PRIMARY_PEG","pegOffsetType":"PRICE_LEVEL","pegOffsetValue":0,"peggedPrice":"0.39"}]}`))
	}))
	t.Cleanup(server.Close)
	client := binance.NewClient("offline", "no-real-secret", server.URL)
	ctx := context.Background()

	opts := trading.OCOOptions{
		Above: trading.OCOLegOptions{IcebergQty: "0.001", PegPriceType: "PRIMARY_PEG", PegOffsetType: "PRICE_LEVEL", PegOffsetValue: &zero, QuoteNotionalLimit: "250.00000000"},
		Below: trading.OCOLegOptions{IcebergQty: "0.0123", PegPriceType: "MARKET_PEG", PegOffsetType: "PRICE_LEVEL", PegOffsetValue: &zero, QuoteNotionalLimit: "300.01234567"},
	}
	got, err := trading.NewOcoWithOptions(client, "BTCUSDT", opts).SetSide("BUY").SetQuantity("1").SetAboveType("STOP_LOSS_LIMIT").SetBelowType("TAKE_PROFIT_LIMIT").Call(ctx)
	if err != nil || got == nil || got.OrderListId != 41 || len(got.OrderReports) != 1 {
		t.Fatalf("result %#v; %v", got, err)
	}
	report := got.OrderReports[0]
	if report.IcebergQty != "0.001" || report.QuoteNotionalLimit != "250.00000000" || report.PegPriceType != "PRIMARY_PEG" || report.PegOffsetValue == nil || *report.PegOffsetValue != 0 || report.PeggedPrice != "0.39" {
		t.Fatalf("incomplete order report %+v", report)
	}

	if _, err = trading.NewOco(client, "BTCUSDT").SetSide("BUY").SetQuantity("5").SetAboveType("STOP_LOSS_LIMIT").SetBelowType("TAKE_PROFIT_LIMIT").SetAboveIcebergQty(2).SetBelowIcebergQty(3).Call(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestOCOCurrentLegFieldsWS(t *testing.T) {
	zero := int64(0)
	client, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		var m orderWSMessage
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if m.Method != "orderList.place.oco" {
			t.Errorf("method %q", m.Method)
		}
		for k, v := range map[string]string{"aboveIcebergQty": `"0.001"`, "abovePegOffsetValue": "0", "belowQuoteNotionalLimit": `"300.01234567"`} {
			if string(m.Params[k]) != v {
				t.Errorf("%s: %s; want %s", k, m.Params[k], v)
			}
		}
		if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"orderListId": 41}}); err != nil {
			t.Error(err)
		}
	})
	opts := trading.OCOOptions{Above: trading.OCOLegOptions{IcebergQty: "0.001", PegOffsetValue: &zero}, Below: trading.OCOLegOptions{QuoteNotionalLimit: "300.01234567"}}
	request := trading.NewWsApiOCOWithOptions(client, opts)
	request.SetSymbol("BTCUSDT").SetSide("BUY").SetQuantity("1").SetAboveType("STOP_LOSS_LIMIT").SetBelowType("TAKE_PROFIT_LIMIT")
	if got, err := request.Send(ctx); err != nil || got == nil || got.Result == nil || got.Result.OrderListId != 41 {
		t.Fatalf("result %#v; %v", got, err)
	}
}
