package stream

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func dynamicFixture(t *testing.T, serve func(*websocket.Conn)) (Client, context.Context) {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/market/ws/btcusdt@aggTrade" {
			t.Errorf("dynamic stream path=%s", r.URL.Path)
		}
		up := websocket.Upgrader{}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		serve(conn)
	}))
	t.Cleanup(s.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}, ctx
}

func TestDynamicMarketControls(t *testing.T) {
	c, ctx := dynamicFixture(t, func(conn *websocket.Conn) {
		expected := []struct{ method, params, reply string }{
			{"SUBSCRIBE", `["ethusdt@aggTrade"]`, `"result":null`},
			{"LIST_SUBSCRIPTIONS", "", `"result":["btcusdt@aggTrade","ethusdt@aggTrade"]`},
			{"SET_PROPERTY", `["combined",true]`, `"result":null`},
			{"GET_PROPERTY", `["combined"]`, `"result":true`},
			{"UNSUBSCRIBE", `["ethusdt@aggTrade"]`, `"code":0,"msg":"Unknown property"`},
			{"UNSUBSCRIBE", `["ethusdt@aggTrade"]`, `"result":null`},
		}
		for i, e := range expected {
			var req struct {
				ID     uint64          `json:"id"`
				Method string          `json:"method"`
				Params json.RawMessage `json:"params"`
			}
			if err := conn.ReadJSON(&req); err != nil {
				t.Error(err)
				return
			}
			if req.ID != uint64(i+1) || req.Method != e.method || string(req.Params) != e.params {
				t.Errorf("invalid request: %+v", req)
			}
			if i == 0 {
				conn.WriteMessage(websocket.TextMessage, []byte(`{"e":"aggTrade","p":"0.0010000000000001"}`))
			}
			if i == 3 {
				conn.WriteMessage(websocket.TextMessage, []byte(`{"stream":"btcusdt@aggTrade","data":{"e":"aggTrade" }}`))
			}
			raw, _ := json.Marshal(req.ID)
			if err := conn.WriteMessage(websocket.TextMessage, []byte(`{"id":`+string(raw)+","+e.reply+"}")); err != nil {
				t.Error(err)
				return
			}
		}
	})
	session, err := c.OpenSubscriptions(ctx, MarketRoute, "btcusdt@aggTrade")
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if err := session.Subscribe(ctx, "ethusdt@aggTrade"); err != nil {
		t.Fatal(err)
	}
	names, err := session.Subscriptions(ctx)
	if err != nil || len(names) != 2 || names[1] != "ethusdt@aggTrade" {
		t.Fatalf("%v %v", names, err)
	}
	if err := session.SetCombined(ctx, true); err != nil {
		t.Fatal(err)
	}
	if enabled, err := session.Combined(ctx); err != nil || !enabled {
		t.Fatalf("combined=%t %v", enabled, err)
	}
	var reject *SubscriptionError
	if err := session.Unsubscribe(ctx, "ethusdt@aggTrade"); !errors.As(err, &reject) || reject.Code != 0 {
		t.Fatalf("error=%v", err)
	}
	if err := session.Unsubscribe(ctx, "ethusdt@aggTrade"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		select {
		case ev, ok := <-session.Events():
			if !ok || (i == 0 && (!strings.Contains(string(ev.Data), "0.0010000000000001") || ev.Stream != "")) || (i == 1 && ev.Stream != "btcusdt@aggTrade") {
				t.Fatalf("event=%+v open=%t", ev, ok)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}

func TestConcurrentControlsDecodeByID(t *testing.T) {
	c, ctx := dynamicFixture(t, func(conn *websocket.Conn) {
		var first, second subscriptionRequest
		if err := conn.ReadJSON(&first); err != nil {
			t.Error(err)
			return
		}
		if err := conn.ReadJSON(&second); err != nil {
			t.Error(err)
			return
		}
		for _, req := range []subscriptionRequest{second, first} {
			var result any
			if req.Method == "GET_PROPERTY" {
				result = true
			} else if req.Method == "LIST_SUBSCRIPTIONS" {
				result = []string{"btcusdt@aggTrade"}
			}
			if err := conn.WriteJSON(map[string]any{"id": req.ID, "result": result}); err != nil {
				t.Error(err)
				return
			}
		}
	})
	s, err := c.OpenSubscriptions(ctx, MarketRoute, "btcusdt@aggTrade")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	done := make(chan error, 2)
	go func() {
		b, err := s.Combined(ctx)
		if !b && err == nil {
			err = errors.New("wrong property")
		}
		done <- err
	}()
	go func() {
		n, err := s.Subscriptions(ctx)
		if len(n) != 1 && err == nil {
			err = errors.New("wrong subscriptions")
		}
		done <- err
	}()
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
}

func TestCloseUnblocksPendingControl(t *testing.T) {
	received := make(chan struct{})
	c, ctx := dynamicFixture(t, func(conn *websocket.Conn) {
		var req subscriptionRequest
		if err := conn.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		close(received)
		conn.ReadMessage()
	})
	s, err := c.OpenSubscriptions(ctx, MarketRoute, "btcusdt@aggTrade")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Subscribe(ctx, "ethusdt@aggTrade") }()
	select {
	case <-received:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; !errors.Is(err, ErrSubscriptionsClosed) {
		t.Fatalf("unexpected close error %v", err)
	}
	select {
	case _, ok := <-s.Events():
		if ok {
			t.Fatal("events not closed")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestCanceledControlDoesNotPoisonSession(t *testing.T) {
	firstRead := make(chan struct{})
	c, ctx := dynamicFixture(t, func(conn *websocket.Conn) {
		var first, second subscriptionRequest
		if err := conn.ReadJSON(&first); err != nil {
			t.Error(err)
			return
		}
		close(firstRead)
		if err := conn.ReadJSON(&second); err != nil {
			t.Error(err)
			return
		}
		// The exchange may still execute a canceled command. A late acknowledgment
		// must not be delivered as market data or matched to the next command.
		conn.WriteJSON(map[string]any{"id": first.ID, "result": nil})
		conn.WriteJSON(map[string]any{"id": second.ID, "result": []string{"btcusdt@aggTrade"}})
	})
	s, err := c.OpenSubscriptions(ctx, MarketRoute, "btcusdt@aggTrade")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	commandCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.Unsubscribe(commandCtx, "ethusdt@aggTrade") }()
	select {
	case <-firstRead:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("want canceled, got %v", err)
	}
	if n, err := s.Subscriptions(ctx); err != nil || len(n) != 1 {
		t.Fatalf("%v %v", n, err)
	}
	for event := range s.Events() {
		t.Fatalf("received control acknowledgment as event: %+v", event)
	}
}

func TestDynamicSessionOverflowClosesRatherThanDrops(t *testing.T) {
	c, ctx := dynamicFixture(t, func(conn *websocket.Conn) {
		for range 257 {
			if err := conn.WriteJSON(map[string]string{"e": "aggTrade"}); err != nil {
				t.Error(err)
				return
			}
		}
		conn.ReadMessage()
	})
	s, err := c.OpenSubscriptions(ctx, MarketRoute, "btcusdt@aggTrade")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	select {
	case <-s.Done():
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if !errors.Is(s.Err(), ErrSubscriptionOverflow) {
		t.Fatalf("want event overflow, got %v", s.Err())
	}
	var remaining int
	for range s.Events() {
		remaining++
	}
	if remaining != 256 {
		t.Fatalf("buffered=%d want 256", remaining)
	}
}

func TestDynamicSessionRejectsInvalidRoutesAndStreams(t *testing.T) {
	ctx := context.Background()
	c := Client{BaseURL: "ws://127.0.0.1:1"}
	for _, test := range []struct {
		route Route
		names []string
	}{
		{"private", []string{"btcusdt@aggTrade"}},
		{MarketRoute, []string{"BTCUSDT@aggTrade"}},
		{PublicRoute, []string{"btcusdt@depth", "btcusdt@depth"}},
		{PublicRoute, []string{"btcusdt@depth/ethusdt@depth"}},
		{MarketRoute, nil},
	} {
		if _, err := c.OpenSubscriptions(ctx, test.route, test.names...); err == nil || strings.Contains(err.Error(), "dial") {
			t.Errorf("expected validation before dial; got %v", err)
		}
	}
}

func TestDynamicPublicSessionMultipleInitialStreamsAndPong(t *testing.T) {
	const token = "futures-heartbeat"
	pong := make(chan string, 1)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Binance's Connect guide gives this multi-raw pattern explicitly for
		// migrated public sockets, distinct from /public/stream?streams=...
		if r.URL.Path != "/public/ws/bnbusdt@depth/ethusdt@depth" || r.URL.RawQuery != "" {
			t.Errorf("unexpected upgrade URL %s", r.URL)
		}
		up := websocket.Upgrader{}
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.SetPongHandler(func(s string) error { pong <- s; return nil })
		if err := conn.WriteControl(websocket.PingMessage, []byte(token), time.Now().Add(time.Second)); err != nil {
			t.Error(err)
			return
		}
		if err := conn.WriteJSON(map[string]string{"e": "depthUpdate", "s": "BNBUSDT"}); err != nil {
			t.Error(err)
			return
		}
		conn.ReadMessage()
	}))
	t.Cleanup(s.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c := Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	session, err := c.OpenSubscriptions(ctx, PublicRoute, "bnbusdt@depth", "ethusdt@depth")
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	select {
	case got := <-pong:
		if got != token {
			t.Fatalf("pong payload=%q", got)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case event := <-session.Events():
		if event.Stream != "" || !strings.Contains(string(event.Data), "BNBUSDT") {
			t.Fatalf("invalid raw event: %+v", event)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

type subscriptionRequest struct {
	ID     uint64 `json:"id"`
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
}
