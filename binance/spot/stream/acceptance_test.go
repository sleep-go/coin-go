package stream_test

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/stream"
)

func TestSpotSessionAcceptance(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	c := fixture(t, func(ws *websocket.Conn) {
		take := func(want string) (message, bool) {
			var m message
			if err := ws.ReadJSON(&m); err != nil {
				t.Error(err)
				return m, false
			}
			if m.Method != want {
				t.Errorf("got %s want %s", m.Method, want)
				return m, false
			}
			return m, true
		}
		reply := func(m message, data any) {
			if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": data}); err != nil {
				t.Error(err)
			}
		}
		m, ok := take("session.logon")
		if !ok {
			return
		}
		var sig string
		if _, err := fmt.Sscanf(string(m.Params["signature"]), "%q", &sig); err != nil {
			t.Error(err)
			return
		}
		b, err := base64.StdEncoding.DecodeString(sig)
		if err != nil || !ed25519.Verify(pub, []byte("apiKey=fixture&timestamp="+string(m.Params["timestamp"])), b) {
			t.Error("invalid logon signature")
			return
		}
		reply(m, map[string]any{"serverTime": 1, "userDataStream": false})
		m, ok = take("userDataStream.subscribe")
		if !ok {
			return
		}
		if len(m.Params) != 0 {
			t.Errorf("unneeded auth fields: %v", m.Params)
		}
		reply(m, map[string]any{"subscriptionId": 0})
		pong := false
		ws.SetPongHandler(func(payload string) error {
			if payload != "heartbeat" {
				t.Errorf("wrong pong %q", payload)
			}
			pong = true
			return nil
		})
		if err := ws.WriteControl(websocket.PingMessage, []byte("heartbeat"), time.Now().Add(time.Second)); err != nil {
			t.Error(err)
			return
		}
		m, ok = take("session.status")
		if !ok {
			return
		}
		ws.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":0,"event":{"e":"outboundAccountPosition","E":2,"B":[{"a":"USDT","f":"0.00000000001","l":"0"}]}}`))
		reply(m, map[string]any{"serverTime": 2, "userDataStream": true})
		if _, ok := take("ping"); !ok {
			return
		}
		if !pong {
			t.Error("ping was not echoed")
		}
		ws.WriteMessage(websocket.TextMessage, []byte(`{"event":{"e":"serverShutdown","E":5}}`))
		ws.ReadMessage()
	})
	c.SecretKey = ""
	c.PrivateKey = key
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := stream.Logon(ctx, c); err != nil {
		t.Fatal(err)
	}
	if s, err := stream.Subscribe(ctx, c, nil); err != nil || s.ID != 0 {
		t.Fatalf("%+v %v", s, err)
	}
	if s, err := stream.SessionStatus(ctx, c); err != nil || s.UserDataStream == nil || !*s.UserDataStream {
		t.Fatalf("%+v %v", s, err)
	}
	e, err := c.NextUserDataEvent(ctx)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := stream.DecodeEvent(e)
	if err != nil {
		t.Fatal(err)
	}
	position, ok := decoded.(*stream.AccountPosition)
	if !ok || position.Balances[0].Free != "0.00000000001" {
		t.Fatalf("%+v", decoded)
	}
	if _, err := binance.WsApiHandler[binance.WsApiResponse](ctx, c, &binance.Request{Path: "ping"}); !errors.Is(err, binance.ErrWSServerShutdown) {
		t.Fatalf("pending call got %v", err)
	}
	if _, err := c.NextUserDataEvent(ctx); !errors.Is(err, binance.ErrWSServerShutdown) {
		t.Fatalf("event stream got %v", err)
	}
}
