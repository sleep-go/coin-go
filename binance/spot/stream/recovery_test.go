package stream_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/stream"
)

func TestSubscriptionRecoverySequence(t *testing.T) {
	c := fixture(t, func(ws *websocket.Conn) {
		for i, payload := range []any{
			[]any{map[string]int{"subscriptionId": 0}, map[string]int{"subscriptionId": 7}},
			map[string]any{},
			[]any{map[string]int{"subscriptionId": 7}},
			[]any{map[string]int{}},
		} {
			var m message
			if err := ws.ReadJSON(&m); err != nil {
				t.Error(err)
				return
			}
			want := "session.subscriptions"
			if i == 1 {
				want = "userDataStream.unsubscribe"
			}
			if m.Method != want {
				t.Errorf("method %s, want %s", m.Method, want)
			}
			if i == 1 {
				if string(m.Params["subscriptionId"]) != "0" {
					t.Error("did not unsubscribe ID zero")
				}
				for _, frame := range []string{
					`{"subscriptionId":0,"event":{"e":"eventStreamTerminated","E":1728973001334}}`,
					`{"subscriptionId":7,"event":{"e":"balanceUpdate","E":1728973001335,"a":"BTC","d":"0.0001","T":1}}`,
					`{"subscriptionId":7,"event":{"e":"listenKeyExpired","E":1728973001336,"listenKey":"fixture"}}`,
				} {
					if err := ws.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
						t.Error(err)
						return
					}
				}
			}
			if err := ws.WriteJSON(map[string]any{"id": m.ID, "status": 200, "result": payload}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if got, err := stream.Subscriptions(ctx, c); err != nil || len(got) != 2 || got[0].ID != 0 {
		t.Fatalf("list %+v %v", got, err)
	}
	if err := stream.Unsubscribe(ctx, c, 0); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int64{0, 7, 7} {
		e, err := c.NextUserDataEvent(ctx)
		if err != nil || e.SubscriptionID != want {
			t.Fatalf("event %+v %v", e, err)
		}
		typed, err := stream.DecodeEvent(e)
		if err != nil {
			t.Fatal(err)
		}
		switch i {
		case 0:
			if tEvent, ok := typed.(*stream.StreamTerminated); !ok || tEvent.Time != 1728973001334 {
				t.Fatalf("%+v", typed)
			}
		case 1:
			if b, ok := typed.(*stream.BalanceUpdate); !ok || b.Delta != "0.0001" {
				t.Fatalf("%+v", typed)
			}
		case 2:
			if exp, ok := typed.(*stream.ListenKeyExpired); !ok || exp.Time != 1728973001336 {
				t.Fatalf("%+v", typed)
			}
		}
	}
	if got, err := stream.Subscriptions(ctx, c); err != nil || len(got) != 1 || got[0].ID != 7 {
		t.Fatalf("remaining list %+v %v", got, err)
	}
	if got, err := stream.Subscriptions(ctx, c); err == nil || got != nil {
		t.Fatalf("accepted missing subscription ID %+v %v", got, err)
	}
}

func TestServerShutdownMetadata(t *testing.T) {
	c := fixture(t, func(ws *websocket.Conn) {
		var m message
		if err := ws.ReadJSON(&m); err != nil {
			t.Error(err)
			return
		}
		if err := ws.WriteMessage(websocket.TextMessage, []byte(`{"event":{"e":"serverShutdown","E":1770123456789,"T":1770124000000}}`)); err != nil {
			t.Error(err)
			return
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, err := stream.SessionStatus(ctx, c)
	notice, ok := c.WSServerShutdownNotice()
	if err != binance.ErrWSServerShutdown || !errors.Is(err, binance.ErrWSServerShutdown) || !ok || notice.EventTime != 1770123456789 || notice.ShutdownTime == nil || *notice.ShutdownTime != 1770124000000 {
		t.Fatalf("shutdown %+v %v", notice, err)
	}
	if _, err := c.NextUserDataEvent(ctx); err != binance.ErrWSServerShutdown {
		t.Fatalf("event reader did not preserve sentinel identity: %v", err)
	}
	*notice.ShutdownTime = -1
	again, ok := c.WSServerShutdownNotice()
	if !ok || again.ShutdownTime == nil || *again.ShutdownTime != 1770124000000 {
		t.Fatalf("accessor returned shared mutable data: %+v", again)
	}
}
