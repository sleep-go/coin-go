package coinm_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/coinm"
)

const testCOINMKey = "Synthetic-CM-ListenKey_123"

func TestCOINMPrivateStreamDelivery(t *testing.T) {
	frames := []struct {
		kind   coinm.UserEventType
		fields string
	}{
		{coinm.UserEventMarginCall, `"p":[{"s":"BTCUSD_PERP","iw":"0.000003"}]`},
		{coinm.UserEventAccountUpdate, `"T":1797462200122,"i":"mock-alias","a":{"B":[{"a":"BTC","wb":"0.0010000000000000001"}]}`},
		{coinm.UserEventOrderTradeUpdate, `"T":1797462200123,"i":"mock-alias","o":{"s":"BTCUSD_PERP","i":9007199254740993,"x":"AMENDMENT","M":"0","m":true}`},
		{coinm.UserEventAccountConfigUpdate, `"T":1797462200124,"ac":{"s":"BTCUSD_PERP","l":10}`},
		{coinm.UserEventAlgoUpdate, `"T":1797462200125,"o":{"aid":9007199254740993}`},
		{coinm.UserEventConditionalOrderTriggerReject, `"T":1797462200126,"or":{"s":"BTCUSD_PERP"}`},
		{coinm.UserEventStrategyUpdate, `"T":1797462200127,"su":{"si":1234}`},
		{coinm.UserEventGridUpdate, `"T":1797462200128,"gu":{}`},
		{"FUTURE_EVENT", `"custom":1`},
		{coinm.UserEventListenKeyExpired, `"listenKey":"` + testCOINMKey + `"`},
	}
	var upgrades atomic.Int32
	var rawFrames []string
	for i, f := range frames {
		rawFrames = append(rawFrames, fmt.Sprintf(`{"e":%q,"E":%d,%s}`, f.kind, 1797462200120+i, f.fields))
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrades.Add(1)
		if got := r.URL.RequestURI(); got != "/ws/"+testCOINMKey {
			t.Errorf("wrong COIN-M private route: %q", got)
		}
		if r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("private stream leaked an API key header")
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		for _, data := range rawFrames {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(data)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var kinds []coinm.UserEventType
	stream := coinm.UserDataStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	err := stream.Receive(ctx, testCOINMKey, func(event coinm.UserEvent) error {
		i := len(kinds)
		kinds = append(kinds, event.Type)
		if i >= len(frames) || string(event.Raw) != rawFrames[i] || event.EventTime != 1797462200120+int64(i) {
			t.Errorf("incorrect event metadata at %d", i)
		}
		if event.Type == coinm.UserEventOrderTradeUpdate {
			var msg struct {
				Order struct {
					ID int64 `json:"i"`
				} `json:"o"`
			}
			if err := json.Unmarshal(event.Raw, &msg); err != nil || msg.Order.ID != 9007199254740993 || event.TransactionTime != 1797462200123 {
				t.Errorf("order frame lost precision: %v", err)
			}
			amendment, err := event.OrderAmendment()
			if err != nil || amendment == nil || amendment.OrderID != 9007199254740993 || amendment.ModifyID == nil || *amendment.ModifyID != "0" {
				t.Errorf("could not read delivered amendment: %v", err)
			}
		}
		return nil
	})
	var want []coinm.UserEventType
	for _, frame := range frames {
		want = append(want, frame.kind)
	}
	if !errors.Is(err, coinm.ErrListenKeyExpired) || !reflect.DeepEqual(kinds, want) || upgrades.Load() != 1 {
		t.Fatalf("kinds=%v, upgrades=%d, error=%v", kinds, upgrades.Load(), err)
	}
}

func TestCOINMPrivateStreamCancellationUnblocksRead(t *testing.T) {
	ready := make(chan struct{})
	finished := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(finished)
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		close(ready)
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, _, _ = conn.ReadMessage()
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	stream := coinm.UserDataStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	result := make(chan error, 1)
	go func() {
		result <- stream.Receive(ctx, testCOINMKey, func(coinm.UserEvent) error { t.Error("unexpected event"); return nil })
	}()
	select {
	case <-ready:
	case <-ctx.Done():
		t.Fatal("connection not opened")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error=%v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled read did not return")
	}
	select {
	case <-finished:
	case <-time.After(time.Second):
		t.Fatal("connection did not close")
	}
}

func TestCOINMPrivateStreamEndpointAndKeyValidation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	onEvent := func(coinm.UserEvent) error { return nil }
	for _, base := range []string{"ws://outside.invalid", "https://outside.invalid", "wss://user:password@outside.invalid", "wss://outside.invalid?listenKey=x", "wss://outside.invalid#fragment", "wss://outside.invalid/unexpected-path"} {
		if err := (coinm.UserDataStreams{BaseURL: base}).Receive(ctx, testCOINMKey, onEvent); err == nil || strings.Contains(err.Error(), testCOINMKey) {
			t.Errorf("bad origin error: %v", err)
		}
	}
	for _, key := range []string{"", "../escape", "x?secret", "x%2f", "x@y", "two words"} {
		if err := (coinm.UserDataStreams{}).Receive(ctx, key, onEvent); err == nil || !strings.Contains(err.Error(), "invalid listen key") {
			t.Errorf("bad key accepted: %v", err)
		}
	}
}

func TestCOINMPrivateStreamRedactsKeyFromCloseReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		p := websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "reject "+testCOINMKey)
		if err := conn.WriteControl(websocket.CloseMessage, p, time.Now().Add(time.Second)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := (coinm.UserDataStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}).Receive(ctx, testCOINMKey, func(coinm.UserEvent) error { t.Error("unexpected event"); return nil })
	if err == nil || err.Error() != "binance COIN-M: private WebSocket failed" {
		t.Fatal("expected non-nil redacted error")
	}
}
