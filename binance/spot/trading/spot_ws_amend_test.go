package trading_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/trading"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

type orderWSMessage struct {
	ID     string
	Method string
	Params map[string]json.RawMessage
}

func tradeWSFixture(t *testing.T, serve func(*websocket.Conn)) (*binance.Client, context.Context) {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Close()
		serve(c)
	}))
	t.Cleanup(s.Close)
	c := binance.NewWsApiHMACClient("fixture", "test-secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	t.Cleanup(func() { c.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	t.Cleanup(cancel)
	return c, ctx
}

func confirmOrderWSSignature(t *testing.T, m orderWSMessage, fields string) {
	t.Helper()
	mac := hmac.New(sha256.New, []byte("test-secret"))
	fmt.Fprint(mac, "apiKey=fixture&"+strings.ReplaceAll(fields, "@TIMESTAMP@", string(m.Params["timestamp"])))
	if string(m.Params["apiKey"]) != `"fixture"` || string(m.Params["signature"]) != `"`+hex.EncodeToString(mac.Sum(nil))+`"` {
		t.Error("request had an invalid signature")
	}
}

func TestWSAmendKeepPriority(t *testing.T) {
	c, ctx := tradeWSFixture(t, func(ws *websocket.Conn) {
		for i := 0; i < 2; i++ {
			var m orderWSMessage
			if err := ws.ReadJSON(&m); err != nil {
				t.Error(err)
				return
			}
			if m.Method != "order.amend.keepPriority" || string(m.Params["orderId"]) != "9007199254740993" || string(m.Params["newQty"]) != `"0.00000000000001"` {
				t.Errorf("unexpected amend request: %s", m.Method)
			}
			confirmOrderWSSignature(t, m, "newQty=0.00000000000001&orderId=9007199254740993&symbol=BTCUSDT&timestamp=@TIMESTAMP@")
			reply := map[string]any{"id": m.ID, "status": 200, "result": map[string]any{"executionId": 7, "amendedOrder": map[string]any{"orderId": int64(9007199254740993), "qty": "0.00000000000001"}}}
			if i == 1 {
				delete(reply, "result")
				reply["status"] = 400
				reply["error"] = map[string]any{"code": -2010, "msg": "rejected"}
			}
			if err := ws.WriteJSON(reply); err != nil {
				t.Error(err)
				return
			}
		}
	})
	id := int64(9007199254740993)
	p := trading.AmendKeepPriorityParams{Symbol: "BTCUSDT", OrderID: &id, NewQty: "0.00000000000001"}
	got, err := trading.WSAmendKeepPriority(ctx, c, p)
	if err != nil || got.AmendedOrder.OrderID != id || got.AmendedOrder.Qty != p.NewQty {
		t.Fatalf("amend: %+v %v", got, err)
	}
	var apiErr *apierrors.Error
	if _, err := trading.WSAmendKeepPriority(ctx, c, p); !errors.As(err, &apiErr) || apiErr.Code != -2010 {
		t.Fatalf("expected typed error, got %v", err)
	}
	if _, err := trading.WSAmendKeepPriority(ctx, nil, trading.AmendKeepPriorityParams{}); err == nil {
		t.Fatal("accepted incomplete parameters")
	}
}
