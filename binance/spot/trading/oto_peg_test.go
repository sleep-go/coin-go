package trading_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
)

func TestOTOOTOCOPegAndQuoteCap(t *testing.T) {
	const capValue = "127.123456789012345678"
	for _, list := range []string{"oto", "otoco"} {
		t.Run(list, func(t *testing.T) {
			zero := int64(0)
			working := trading.OrderListPeg{PriceType: "PRIMARY_PEG", OffsetType: "PRICE_LEVEL", OffsetValue: &zero}
			pending := trading.OrderListPeg{PriceType: "MARKET_PEG"}
			basePending := "pending"
			if list == "otoco" {
				basePending = "pendingAbove"
			}
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != "POST" || r.URL.Path != "/api/v3/orderList/"+list || q.Get("workingPegOffsetValue") != "0" || q.Get("workingPegPriceType") != "PRIMARY_PEG" || q.Get("workingPegOffsetType") != "PRICE_LEVEL" || q.Get("workingQuoteNotionalLimit") != capValue || q.Get(basePending+"PegPriceType") != "MARKET_PEG" || q.Has(basePending+"PegOffsetValue") {
					t.Errorf("REST contract %s %v", r.URL.Path, q)
				}
				if list == "otoco" && q.Get("pendingBelowPegPriceType") != "MARKET_PEG" {
					t.Errorf("missing below peg fields")
				}
				fmt.Fprint(w, `{"orderListId":9}`)
			}))
			defer s.Close()
			rest := binance.NewClient("fixture", "test-secret", s.URL)
			ws, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
				var m orderWSMessage
				if err := ws.ReadJSON(&m); err != nil {
					t.Error(err)
					return
				}
				if m.Method != "orderList.place."+list || string(m.Params["workingPegOffsetValue"]) != "0" || string(m.Params["workingQuoteNotionalLimit"]) != `"`+capValue+`"` || string(m.Params[basePending+"PegPriceType"]) != `"MARKET_PEG"` || m.Params[basePending+"PegOffsetValue"] != nil {
					t.Errorf("WS contract %s %+v", m.Method, m.Params)
				}
				prefix := "pendingPegPriceType=MARKET_PEG&pendingQuantity=&pendingSide=&pendingType="
				if list == "otoco" {
					prefix = "pendingAbovePegPriceType=MARKET_PEG&pendingAboveType=&pendingBelowPegPriceType=MARKET_PEG&pendingQuantity=&pendingSide="
				}
				confirmOrderWSSignature(t, m, prefix+"&symbol=BTCUSDT&timestamp=@TIMESTAMP@&workingPegOffsetType=PRICE_LEVEL&workingPegOffsetValue=0&workingPegPriceType=PRIMARY_PEG&workingPrice=&workingQuantity=&workingQuoteNotionalLimit="+capValue+"&workingSide=&workingType=")
				ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"orderListId": 9}})
			})
			if list == "oto" {
				if got, err := trading.NewOTO(rest, "BTCUSDT").SetSymbol("BTCUSDT").SetWorkingPeg(working).SetPendingPeg(pending).SetWorkingQuoteNotionalLimit(capValue).Call(context.Background()); err != nil || got.OrderListId != 9 {
					t.Fatalf("REST %+v %v", got, err)
				}
				if got, err := trading.NewWsApiOTO(ws).SetSymbol("BTCUSDT").SetWorkingPeg(working).SetPendingPeg(pending).SetWorkingQuoteNotionalLimit(capValue).Send(ctx); err != nil || got.Result.OrderListId != 9 {
					t.Fatalf("WS %+v %v", got, err)
				}
			} else {
				if got, err := trading.NewOtoco(rest, "BTCUSDT").SetSymbol("BTCUSDT").SetWorkingPeg(working).SetPendingAbovePeg(pending).SetPendingBelowPeg(pending).SetWorkingQuoteNotionalLimit(capValue).Call(context.Background()); err != nil || got.OrderListId != 9 {
					t.Fatalf("REST %+v %v", got, err)
				}
				if got, err := trading.NewWsApiOTOCO(ws).SetSymbol("BTCUSDT").SetWorkingPeg(working).SetPendingAbovePeg(pending).SetPendingBelowPeg(pending).SetWorkingQuoteNotionalLimit(capValue).Send(ctx); err != nil || got.Result.OrderListId != 9 {
					t.Fatalf("WS %+v %v", got, err)
				}
			}
		})
	}
	invalid := int64(101)
	if _, err := trading.NewOTO(nil, "BTCUSDT").SetSymbol("BTCUSDT").SetPendingPeg(trading.OrderListPeg{OffsetValue: &invalid}).Call(context.Background()); err == nil || !strings.Contains(err.Error(), "peg offset") {
		t.Fatalf("invalid offset %v", err)
	}
}
