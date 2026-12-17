package stream_test

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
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
	"github.com/sleep-go/coin-go/binance/spot/stream"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

type message struct {
	ID     string                     `json:"id"`
	Method string                     `json:"method"`
	Params map[string]json.RawMessage `json:"params"`
}

func fixture(t *testing.T, serve func(*websocket.Conn)) *binance.Client {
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
	c := binance.NewWsApiHMACClient("fixture", "secret", "ws"+strings.TrimPrefix(s.URL, "http"))
	t.Cleanup(func() { c.Close() })
	return c
}

func TestWSUserDataLifecycle(t *testing.T) {
	c := fixture(t, func(conn *websocket.Conn) {
		for i, method := range []string{"userDataStream.subscribe.signature", "session.subscriptions", "userDataStream.unsubscribe", "userDataStream.unsubscribe"} {
			var m message
			if err := conn.ReadJSON(&m); err != nil {
				return
			}
			if m.Method != method {
				t.Errorf("got %s, want %s", m.Method, method)
				return
			}
			var result any = struct{}{}
			switch method {
			case "userDataStream.subscribe.signature":
				const want = `{"a":["USDT"],"e":["executionReport"],"s":["BTCUSDT"],"x":["TRADE"]}`
				if string(m.Params["filter"]) != want {
					t.Errorf("filter: %s", m.Params["filter"])
				}
				mac := hmac.New(sha256.New, []byte("secret"))
				fmt.Fprintf(mac, "apiKey=fixture&filter=%s&timestamp=%s", want, m.Params["timestamp"])
				if string(m.Params["signature"]) != `"`+hex.EncodeToString(mac.Sum(nil))+`"` {
					t.Error("bad signature")
				}
				result = map[string]int{"subscriptionId": 0}
			case "session.subscriptions":
				if len(m.Params) != 0 {
					t.Errorf("list got %v", m.Params)
				}
				result = []map[string]int{{"subscriptionId": 0}, {"subscriptionId": 3}}
			case "userDataStream.unsubscribe":
				if i == 2 && (len(m.Params) != 1 || string(m.Params["subscriptionId"]) != "0") || i == 3 && len(m.Params) != 0 {
					t.Errorf("unsubscribe got %v", m.Params)
				}
			}
			conn.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": result})
			if method == "userDataStream.subscribe.signature" {
				conn.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":0,"event":{"e":"executionReport","i":42}}`))
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s, err := stream.SubscribeSignature(ctx, c, &stream.Filter{Symbols: []string{"BTCUSDT"}, Events: []string{"executionReport"}, Assets: []string{"USDT"}, ExecutionTypes: []string{"TRADE"}})
	if err != nil || s.ID != 0 {
		t.Fatalf("subscribe %+v %v", s, err)
	}
	event, err := c.NextUserDataEvent(ctx)
	if err != nil || event.SubscriptionID != 0 || string(event.Event) != `{"e":"executionReport","i":42}` {
		t.Fatalf("event %+v %v", event, err)
	}
	subs, err := stream.Subscriptions(ctx, c)
	if err != nil || len(subs) != 2 || subs[1].ID != 3 {
		t.Fatalf("list %+v %v", subs, err)
	}
	if err := stream.Unsubscribe(ctx, c, s.ID); err != nil {
		t.Fatal(err)
	}
	if err := stream.UnsubscribeAll(ctx, c); err != nil {
		t.Fatal(err)
	}
}

func TestWSAuthenticatedSession(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := fixture(t, func(conn *websocket.Conn) {
		for _, method := range []string{"session.logon", "session.status", "userDataStream.subscribe", "session.logout"} {
			var m message
			if conn.ReadJSON(&m) != nil {
				return
			}
			if m.Method != method {
				t.Errorf("method %q", m.Method)
			}
			if method == "session.logon" {
				sig, err := base64.StdEncoding.DecodeString(strings.Trim(string(m.Params["signature"]), `"`))
				if err != nil || !ed25519.Verify(pub, []byte("apiKey=fixture&timestamp="+string(m.Params["timestamp"])), sig) {
					t.Error("bad Ed25519 logon")
				}
			} else if len(m.Params) != 0 {
				t.Errorf("unexpected credentials for %s", method)
			}
			result := map[string]any{"serverTime": 123}
			if method == "userDataStream.subscribe" {
				result = map[string]any{"subscriptionId": 8}
			}
			conn.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": result})
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := stream.Logon(ctx, c); err == nil {
		t.Fatal("accepted HMAC session logon")
	}
	c.SecretKey = ""
	c.PrivateKey = priv
	if _, err := stream.Logon(ctx, c); err != nil {
		t.Fatal(err)
	}
	if s, err := stream.SessionStatus(ctx, c); err != nil || s.ServerTime != 123 {
		t.Fatalf("%v %v", s, err)
	}
	if s, err := stream.Subscribe(ctx, c, nil); err != nil || s.ID != 8 {
		t.Fatalf("%v %v", s, err)
	}
	if _, err := stream.Logout(ctx, c); err != nil {
		t.Fatal(err)
	}
}

func TestWSUserDataErrors(t *testing.T) {
	c := fixture(t, func(conn *websocket.Conn) {
		var m message
		if conn.ReadJSON(&m) != nil {
			return
		}
		conn.WriteJSON(map[string]any{"id": m.ID, "status": 400, "error": map[string]any{"code": -1121, "msg": "invalid symbol"}})
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, f := range []*stream.Filter{{}, {Events: []string{"a", "a"}}, {Assets: []string{}}} {
		if _, err := stream.SubscribeSignature(ctx, c, f); err == nil {
			t.Fatal("accepted invalid filter")
		}
	}
	_, err := stream.SubscribeSignature(ctx, c, nil)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1121 {
		t.Fatalf("wrong error: %v", err)
	}
}
