package binance

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWSAPIEventOrderAndClose(t *testing.T) {
	c := testWSAPI(t, func(conn *websocket.Conn) {
		var msg WsReqMsg
		if conn.ReadJSON(&msg) != nil {
			return
		}
		conn.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":0,"event":{"e":"executionReport","i":9007199254740993}}`))
		conn.WriteJSON(msg)
		conn.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":1,"event":{"e":"balanceUpdate"}}`))
		conn.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := c.sendWsApiMsg(ctx, &Request{Path: "ping"}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{`{"e":"executionReport","i":9007199254740993}`, `{"e":"balanceUpdate"}`} {
		event, err := c.NextUserDataEvent(ctx)
		if err != nil || event.SubscriptionID != int64(i) || string(event.Event) != want {
			t.Fatalf("got %#v, %v", event, err)
		}
	}
	wait, stop := context.WithCancel(ctx)
	stop()
	if _, err := c.NextUserDataEvent(wait); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	c.Close()
	if _, err := c.NextUserDataEvent(ctx); !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
}

func TestWSAPIEventOverflow(t *testing.T) {
	c := testWSAPI(t, func(conn *websocket.Conn) {
		var msg WsReqMsg
		if conn.ReadJSON(&msg) != nil {
			return
		}
		for i := 0; i <= userDataBuffer; i++ {
			if conn.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":1,"event":{"e":"balanceUpdate"}}`)) != nil {
				return
			}
		}
		conn.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := c.sendWsApiMsg(ctx, &Request{Path: "ping"}); !errors.Is(err, ErrUserDataOverflow) {
		t.Fatalf("got %v", err)
	}
	for i := 0; i < userDataBuffer; i++ {
		if _, err := c.NextUserDataEvent(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.NextUserDataEvent(ctx); !errors.Is(err, ErrUserDataOverflow) {
		t.Fatal(err)
	}
}
