package sbe

import (
	"context"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestDynamicInterleave(t *testing.T) {
	payload := fixture(t, btc)
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		var request [2]struct {
			Method string
			Params []string
			ID     int64
		}
		for i := range request {
			if err := ws.ReadJSON(&request[i]); err != nil {
				t.Error(err)
				return
			}
		}
		if request[0].ID <= 0 || request[1].ID <= 0 || request[0].ID == request[1].ID {
			t.Error("bad ID")
		}
		ws.WriteJSON(map[string]any{"id": 972234, "result": nil})
		ws.WriteMessage(websocket.BinaryMessage, payload)
		for i := 1; i >= 0; i-- {
			q := request[i]
			if q.Method == "LIST_SUBSCRIPTIONS" {
				if q.Params != nil {
					t.Error("LIST has params")
				}
				ws.WriteJSON(map[string]any{"id": q.ID, "result": []string{"btcusdt@bestBidAsk"}})
			} else {
				if q.Method != "SUBSCRIBE" || !reflect.DeepEqual(q.Params, []string{"btcusdt@bestBidAsk"}) {
					t.Error("bad subscribe")
				}
				ws.WriteJSON(map[string]any{"id": q.ID, "result": nil})
			}
		}
		ws.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "ethusdt@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	subscribe := make(chan error, 1)
	go func() { subscribe <- c.Subscribe(ctx, "BTCUSDT@bestBidAsk") }()
	names, err := c.ListSubscriptions(ctx)
	if err != nil || !reflect.DeepEqual(names, []string{"btcusdt@bestBidAsk"}) {
		t.Fatal(names, err)
	}
	if err := <-subscribe; err != nil {
		t.Fatal(err)
	}
	event, err := c.Read()
	if err != nil || event.BestBidAsk == nil {
		t.Fatal(event, err)
	}
}

func TestDynamicShutdownReleasesWaiters(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		for range 2 {
			if _, _, err := ws.ReadMessage(); err != nil {
				t.Error(err)
				return
			}
		}
		ws.WriteMessage(websocket.TextMessage, []byte(`{"e":"serverShutdown","E":11,"T":22}`))
		ws.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "ethusdt@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	result := make(chan error, 1)
	go func() { result <- c.Unsubscribe(ctx, "ETHUSDT@trade") }()
	if _, err := c.ListSubscriptions(ctx); !errors.Is(err, ErrServerShutdown) {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, ErrServerShutdown) {
		t.Fatal(err)
	}
	event, err := c.Read()
	if err != nil || event.Shutdown == nil {
		t.Fatal(event, err)
	}
}

func TestDynamicCanceledAfterSend(t *testing.T) {
	seen := make(chan struct{})
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		if _, _, err = ws.ReadMessage(); err == nil {
			close(seen)
		}
		ws.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "ethusdt@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	request, cancelRequest := context.WithCancel(ctx)
	defer cancelRequest()
	go func() {
		select {
		case <-seen:
			cancelRequest()
		case <-ctx.Done():
		}
	}()
	if err := c.Subscribe(request, "btc@trade"); !errors.Is(err, ErrOutcomeUnknown) || !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := c.ListSubscriptions(ctx); !errors.Is(err, ErrOutcomeUnknown) {
		t.Fatal(err)
	}
}

func TestDynamicRejectedDoesNotRemove(t *testing.T) {
	payload := fixture(t, btc)
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		var cmd struct {
			ID     int64
			Method string
			Params []string
		}
		if ws.ReadJSON(&cmd) != nil || cmd.Method != "UNSUBSCRIBE" || !reflect.DeepEqual(cmd.Params, []string{"btcusdt@bestBidAsk"}) {
			t.Error("bad unsubscribe")
			return
		}
		ws.WriteJSON(map[string]any{"id": cmd.ID, "code": 2, "msg": fakeKey})
		ws.WriteMessage(websocket.BinaryMessage, payload)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "BTCUSDT@bestBidAsk")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Unsubscribe(ctx, "BTCUSDT@bestBidAsk"); !errors.Is(err, ErrRejected) || strings.Contains(err.Error(), fakeKey) {
		t.Fatal(err)
	}
	e, err := c.Read()
	if err != nil || e.BestBidAsk == nil {
		t.Fatal(e, err)
	}
}

func TestDynamicSubscriptionCapacityReservations(t *testing.T) {
	c := &Conn{streams: map[string]bool{}, touched: make(map[string]string), pending: map[int64]*command{}}
	for i := 0; i < 1023; i++ {
		c.streams[fmt.Sprintf("s%d@trade", i)] = true
	}
	ctx := context.Background()
	cmd := func(name string) *command {
		return &command{method: subscribe, names: []string{name}, result: make(chan commandResult, 1)}
	}
	var wg sync.WaitGroup
	result := make(chan error, 2)
	for _, name := range []string{"eth@trade", "btc@trade"} {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := c.reserve(ctx, cmd(name)); result <- err }()
	}
	wg.Wait()
	success := 0
	for range 2 {
		if <-result == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatal(success)
	}
	if handled, err := c.handleReply([]byte(`{"id":1,"code":2}`)); !handled || err != nil {
		t.Fatal(handled, err)
	}
	if _, err := c.reserve(ctx, cmd("foo@trade")); err != nil {
		t.Fatal(err)
	}
}

func TestDynamicEventQueueOverflow(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		for range 17 {
			if ws.WriteMessage(websocket.TextMessage, []byte(`{"code":2,"msg":"unmatched"}`)) != nil {
				return
			}
		}
		ws.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "btc@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	select {
	case <-c.done:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := c.reason(); !errors.Is(err, ErrEventOverflow) {
		t.Fatal(err)
	}
}

func TestDynamicDisconnectReleasesWaiters(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		for range 2 {
			if _, _, err := ws.ReadMessage(); err != nil {
				t.Error(err)
				return
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "btc@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	pending := make(chan error, 1)
	go func() { pending <- c.Subscribe(ctx, "ETH@trade") }()
	_, err = c.ListSubscriptions(ctx)
	if !errors.Is(err, ErrOutcomeUnknown) || !errors.Is(<-pending, ErrOutcomeUnknown) || ctx.Err() != nil {
		t.Fatal(err)
	}
}

func TestDynamicUnsubscribeSuccess(t *testing.T) {
	payload := fixture(t, btc)
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		var request struct {
			ID     int64
			Method string
		}
		if ws.ReadJSON(&request) != nil || request.Method != "UNSUBSCRIBE" {
			t.Error("invalid unsubscribe")
			return
		}
		ws.WriteMessage(websocket.BinaryMessage, payload)
		ws.WriteJSON(map[string]any{"id": request.ID, "result": nil})
		ws.WriteMessage(websocket.BinaryMessage, payload)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "BTCUSDT@bestBidAsk")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.Unsubscribe(ctx, "BTCUSDT@bestBidAsk"); err != nil {
		t.Fatal(err)
	}
	if e, err := c.Read(); err != nil || e.BestBidAsk == nil {
		t.Fatal(e, err)
	}
	if _, err := c.Read(); err == nil || !strings.Contains(err.Error(), "unexpected stream") {
		t.Fatal(err)
	}
}
