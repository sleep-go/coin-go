package trading_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

const orderCap = "50.000000000000000009"

func peggedOrderOptions() trading.OrderOptions {
	zero := int64(0)
	return trading.OrderOptions{PegPriceType: "PRIMARY_PEG", PegOffsetType: "PRICE_LEVEL", PegOffsetValue: &zero, QuoteNotionalLimit: orderCap}
}

func TestRESTOrderOptionsAndResponseShapes(t *testing.T) {
	for _, tc := range []struct {
		name, path, fixture string
		responseType        enums.NewOrderRespType
		test, fees          bool
	}{
		{"ack", "/api/v3/order", `{"symbol":"BTCUSDT","orderId":9007199254740993,"orderListId":-1,"clientOrderId":"ack-id","transactTime":10}`, "ACK", false, false},
		{"result", "/api/v3/order", `{"symbol":"BTCUSDT","orderId":9007199254740993,"origQuoteOrderQty":"0.001","quoteNotionalLimit":"50.000000000000000009","pegPriceType":"PRIMARY_PEG","pegOffsetType":"PRICE_LEVEL","pegOffsetValue":0,"peggedPrice":"0.05","expiryReason":"INSUFFICIENT_LIQUIDITY"}`, "RESULT", false, false},
		{"full", "/api/v3/order", `{"symbol":"BTCUSDT","orderId":9007199254740993,"fills":[{"tradeId":42,"qty":"0.000001","price":"0.05","commission":"0.000000001","commissionAsset":"BTC"}]}`, "FULL", false, false},
		{"test", "/api/v3/order/test", `{}`, "FULL", true, false},
		{"test-fees", "/api/v3/order/test", `{"standardCommissionForOrder":{"maker":"0.01","taker":"0.02"},"specialCommissionForOrder":{"maker":"0.03","taker":"0.04"},"taxCommissionForOrder":{"maker":"0.05","taker":"0.06"},"discount":{"enabledForAccount":true,"enabledForSymbol":true,"discountAsset":"BNB","discount":"0.25"}}`, "FULL", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != http.MethodPost || r.URL.Path != tc.path || r.Header.Get("X-MBX-APIKEY") != "fixture" || q.Get("timestamp") == "" {
					t.Errorf("unexpected %s %s", r.Method, r.URL)
				}
				for k, v := range map[string]string{"symbol": "BTCUSDT", "type": "LIMIT", "newOrderRespType": string(tc.responseType), "pegPriceType": "PRIMARY_PEG", "pegOffsetType": "PRICE_LEVEL", "pegOffsetValue": "0", "quoteNotionalLimit": orderCap} {
					if q.Get(k) != v {
						t.Errorf("%s = %q; want %q", k, q.Get(k), v)
					}
				}
				if q.Has("price") || q.Has("computeCommissionRates") != tc.fees || tc.fees && q.Get("computeCommissionRates") != "true" {
					t.Errorf("optional request params %v", q)
				}
				sig := q.Get("signature")
				q.Del("signature")
				mac := hmac.New(sha256.New, []byte("test-secret"))
				_, _ = mac.Write([]byte(q.Encode()))
				if sig != hex.EncodeToString(mac.Sum(nil)) {
					t.Error("invalid REST HMAC signature")
				}
				_, _ = w.Write([]byte(tc.fixture))
			}))
			t.Cleanup(s.Close)
			c := binance.NewClient("fixture", "test-secret", s.URL)
			req := trading.NewOrderWithOptions(c, "BTCUSDT", peggedOrderOptions()).SetSide("BUY").SetType("LIMIT").
				SetTimeInForce("GTC").SetQuantity("1").SetNewOrderRespType(tc.responseType)
			ctx := context.Background()
			if tc.test {
				got, err := req.CallTest(ctx, tc.fees)
				if err != nil || got == nil {
					t.Fatalf("test order = %#v %v", got, err)
				}
				if tc.fees && (got.SpecialCommissionForOrder.Maker != "0.03" || got.SpecialCommissionForOrder.Taker != "0.04" || got.Discount.DiscountAsset != "BNB") {
					t.Fatalf("fee estimates = %#v", got)
				}
				return
			}
			got, err := req.Call(ctx)
			if err != nil || got == nil || int64(got.OrderId) != 9007199254740993 {
				t.Fatalf("new order = %#v %v", got, err)
			}
			switch tc.responseType {
			case "ACK":
				if got.ClientOrderId != "ack-id" || got.Fills != nil || got.PegOffsetValue != nil {
					t.Fatalf("ACK = %#v", got)
				}
			case "RESULT":
				if got.OrigQuoteOrderQty != "0.001" || got.QuoteNotionalLimit != orderCap || got.PegOffsetValue == nil || *got.PegOffsetValue != 0 || got.PeggedPrice != "0.05" || got.ExpiryReason != "INSUFFICIENT_LIQUIDITY" {
					t.Fatalf("RESULT = %#v", got)
				}
			case "FULL":
				if len(got.Fills) != 1 || got.Fills[0].TradeId != 42 || got.Fills[0].Qty != "0.000001" {
					t.Fatalf("FULL = %#v", got)
				}
			}
		})
	}
}

func TestWSOrderOptionsAndFeeEstimates(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		for _, method := range []string{"order.place", "order.test"} {
			var m orderWSMessage
			if err := ws.ReadJSON(&m); err != nil {
				t.Error(err)
				return
			}
			if m.Method != method || string(m.Params["pegOffsetValue"]) != "0" || string(m.Params["quoteNotionalLimit"]) != `"`+orderCap+`"` || string(m.Params["newOrderRespType"]) != `"RESULT"` {
				t.Errorf("unexpected %s %v", m.Method, m.Params)
			}
			fields := "newOrderRespType=RESULT&pegOffsetType=PRICE_LEVEL&pegOffsetValue=0&pegPriceType=PRIMARY_PEG&quantity=1&quoteNotionalLimit=" + orderCap + "&side=BUY&symbol=BTCUSDT&timeInForce=GTC&timestamp=@TIMESTAMP@&type=LIMIT"
			result := map[string]any{"symbol": "BTCUSDT", "orderId": int64(9007199254740993), "quoteNotionalLimit": orderCap}
			if method == "order.test" {
				if string(m.Params["computeCommissionRates"]) != "true" {
					t.Error("expected true boolean")
				}
				fields = "computeCommissionRates=true&" + fields
				result = map[string]any{"specialCommissionForOrder": map[string]string{"maker": "0.1", "taker": "0.2"}}
			}
			confirmOrderWSSignature(t, m, fields)
			if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": result}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	req := trading.NewWsApiCreateOrderWithOptions(c, peggedOrderOptions())
	req.SetSymbol("BTCUSDT").SetSide("BUY").SetType("LIMIT").SetTimeInForce("GTC").SetQuantity("1").SetNewOrderRespType("RESULT")
	got, err := req.Send(ctx)
	if err != nil || got == nil || got.Result == nil || got.Result.QuoteNotionalLimit != orderCap {
		t.Fatalf("order.place = %#v %v", got, err)
	}
	fees, err := req.SendTest(ctx, true)
	if err != nil || fees == nil || fees.Result == nil || fees.Result.SpecialCommissionForOrder.Taker != "0.2" {
		t.Fatalf("order.test = %#v %v", fees, err)
	}
}

func TestOrderOptionsRejectIncompletePegOffset(t *testing.T) {
	req := trading.NewOrderWithOptions(nil, "BTCUSDT", trading.OrderOptions{PegPriceType: "PRIMARY_PEG", PegOffsetType: "PRICE_LEVEL"})
	if _, err := req.CallTest(context.Background(), false); err == nil {
		t.Fatal("incomplete peg offset accepted")
	}
}
