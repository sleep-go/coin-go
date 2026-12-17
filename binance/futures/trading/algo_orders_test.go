package trading_test

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/trading"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAlgoOrders(t *testing.T) {
	ctx := context.Background()
	id := trading.AlgoID{ID: 123}
	cid := trading.AlgoID{ClientID: "client-1"}
	for _, tc := range []struct {
		name, method, path, query, reply string
		call                             func(*binance.Client) error
	}{
		{"create", "POST", "algoOrder", "algoType=CONDITIONAL&clientAlgoId=client-1&quantity=0.1000&side=BUY&symbol=BTCUSDT&triggerPrice=500.01&type=STOP_MARKET", `{"algoId":123,"algoStatus":"NEW"}`, func(c *binance.Client) error {
			v, err := trading.PlaceAlgoOrder(ctx, c, trading.AlgoOrderParams{AlgoType: "CONDITIONAL", ClientAlgoID: "client-1", Symbol: "BTCUSDT", Side: "BUY", Type: "STOP_MARKET", Quantity: "0.1000", TriggerPrice: "500.01"})
			if err == nil && (v.AlgoID != 123 || v.AlgoStatus != "NEW") {
				t.Error("create response")
			}
			return err
		}},
		{"lookup", "GET", "algoOrder", "clientAlgoId=client-1", `{"algoId":123,"actualOrderId":"765"}`, func(c *binance.Client) error {
			v, err := trading.GetAlgoOrder(ctx, c, cid)
			if err == nil && v.ActualOrderID != "765" {
				t.Error("actual order ID")
			}
			return err
		}},
		{"cancel", "DELETE", "algoOrder", "algoId=123", `{"algoId":123,"code":"200"}`, func(c *binance.Client) error { _, err := trading.CancelAlgoOrder(ctx, c, id); return err }},
		{"cancel all", "DELETE", "algoOpenOrders", "symbol=BTCUSDT", `{"code":200}`, func(c *binance.Client) error { _, err := trading.CancelOpenAlgoOrders(ctx, c, "BTCUSDT"); return err }},
		{"history", "GET", "allAlgoOrders", "algoId=123&limit=2&symbol=BTCUSDT", `[{"algoId":123}]`, func(c *binance.Client) error {
			v, err := trading.GetAlgoOrders(ctx, c, trading.AlgoHistoryFilter{Symbol: "BTCUSDT", AlgoID: 123, Limit: 2})
			if err == nil && len(v) != 1 {
				t.Error("history")
			}
			return err
		}},
		{"open", "GET", "openAlgoOrders", "algoType=CONDITIONAL&symbol=BTCUSDT", `[]`, func(c *binance.Client) error {
			_, err := trading.GetOpenAlgoOrders(ctx, c, trading.OpenAlgoFilter{Symbol: "BTCUSDT", AlgoType: "CONDITIONAL"})
			return err
		}},
		{"tradfi", "POST", "stock/contract", "", `{"code":200}`, func(c *binance.Client) error { _, err := trading.SignTradFiPerpsAgreement(ctx, c); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Get("timestamp") == "" || q.Get("signature") == "" || r.Header.Get("X-MBX-APIKEY") != "key" {
					t.Error("missing auth")
				}
				q.Del("timestamp")
				q.Del("signature")
				if r.Method != tc.method || r.URL.Path != "/fapi/v1/"+tc.path || q.Encode() != tc.query {
					t.Errorf("unexpected %s %s %s", r.Method, r.URL.Path, q.Encode())
				}
				io.WriteString(w, tc.reply)
			}))
			defer s.Close()
			if err := tc.call(binance.NewClient("key", "test", s.URL)); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, invalid := range []trading.AlgoID{{}, {ID: 1, ClientID: "both"}} {
		if _, err := trading.CancelAlgoOrder(ctx, nil, invalid); err == nil {
			t.Error("expected rejected ambiguous ID")
		}
	}
}
