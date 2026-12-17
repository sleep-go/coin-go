package account_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/account"
	"github.com/sleep-go/coin-go/binance/spot/general"
)

func TestWSAccountAndExchangeInfo(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		for _, method := range []string{"exchangeInfo", "order.amendments", "myFilters"} {
			var m struct {
				ID, Method string
				Params     map[string]json.RawMessage
			}
			if err := ws.ReadJSON(&m); err != nil {
				t.Error(err)
				return
			}
			if m.Method != method {
				t.Errorf("method %s, want %s", m.Method, method)
			}
			var result any
			switch method {
			case "exchangeInfo":
				if string(m.Params["permissions"]) != `["SPOT","MARGIN"]` || string(m.Params["showPermissionSets"]) != "false" || m.Params["signature"] != nil {
					t.Errorf("metadata query %v", m.Params)
				}
				result = map[string]any{"timezone": "UTC"}
			case "order.amendments":
				if string(m.Params["fromExecutionId"]) != "0" || string(m.Params["orderId"]) != "9007199254740993" {
					t.Errorf("amendments query %v", m.Params)
				}
				result = []any{map[string]any{"executionId": 5, "newQty": "0.00000000001"}}
			case "myFilters":
				result = map[string]any{"assetFilters": []any{map[string]any{"filterType": "MAX_ASSET"}}}
			}
			if method != "exchangeInfo" {
				var data string
				switch method {
				case "order.amendments":
					data = "apiKey=fixture&fromExecutionId=0&orderId=9007199254740993&symbol=BTCUSDT&timestamp=" + string(m.Params["timestamp"])
				case "myFilters":
					data = "apiKey=fixture&symbol=BTCUSDT&timestamp=" + string(m.Params["timestamp"])
				}
				mac := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(mac, data)
				if string(m.Params["signature"]) != `"`+hex.EncodeToString(mac.Sum(nil))+`"` {
					t.Error("wrong signature")
				}
			}
			ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": result})
		}
	}))
	defer s.Close()
	c := binance.NewWsApiHMACClient("fixture", "test-secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	display := false
	if got, err := general.WSExchangeInfo(ctx, c, general.ExchangeInfoFilter{Permissions: []string{"SPOT", "MARGIN"}, ShowPermissionSets: &display}); err != nil || got == nil {
		t.Fatalf("exchange info %v %v", got, err)
	}
	zero := int64(0)
	if got, err := account.WSOrderAmendments(ctx, c, account.OrderAmendmentsQuery{Symbol: "BTCUSDT", OrderID: 9007199254740993, FromExecutionID: &zero}); err != nil || len(got) != 1 || got[0].NewQty != "0.00000000001" {
		t.Fatalf("amendment %v %v", got, err)
	}
	if got, err := account.WSMyFilters(ctx, c, "BTCUSDT"); err != nil || len(got.AssetFilters) != 1 {
		t.Fatalf("filters %v %v", got, err)
	}
}
