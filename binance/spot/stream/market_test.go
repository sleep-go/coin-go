package stream_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/spot/market"
	"github.com/sleep-go/coin-go/binance/spot/stream"
)

func marketFixture(t *testing.T, serve func(*websocket.Conn)) (context.Context, *stream.MarketSession) {
	t.Helper()
	done := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		if r.RequestURI != "/ws" || r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("unexpected handshake", r.RequestURI)
			return
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		ws.SetReadDeadline(time.Now().Add(5 * time.Second))
		serve(ws)
	}))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	s, err := (stream.MarketClient{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}).OpenSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(); <-done })
	return ctx, s
}

type marketRequest struct {
	ID     int64
	Method string
	Params json.RawMessage
}

func TestSpotDynamicMarket(t *testing.T) {
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		// Deliberately send a raw event before SET_PROPERTY is acknowledged, then
		// a combined trade before LIST_SUBSCRIPTIONS has replied.
		for i, step := range []struct{ method, params, reply string }{
			{"SUBSCRIBE", `["btcusdt@trade"]`, "null"},
			{"SET_PROPERTY", `["combined",true]`, "null"},
			{"GET_PROPERTY", `["combined"]`, "true"},
			{"LIST_SUBSCRIPTIONS", "", `["btcusdt@trade"]`},
			{"UNSUBSCRIBE", `["btcusdt@trade"]`, "null"},
			{"LIST_SUBSCRIPTIONS", "", "[]"},
		} {
			var req marketRequest
			if err := ws.ReadJSON(&req); err != nil {
				t.Error(err)
				return
			}
			if req.ID != int64(i+1) || req.Method != step.method || string(req.Params) != step.params {
				t.Errorf("bad command %d: %+v params=%s", i, req, req.Params)
				return
			}
			if i == 1 {
				ws.WriteMessage(websocket.TextMessage, []byte(`{"e":"trade","s":"BTCUSDT","p":"21.00","t":1}`))
			}
			if i == 3 {
				ws.WriteMessage(websocket.TextMessage, []byte(`{"stream":"btcusdt@trade","data":{"e":"trade","s":"BTCUSDT","p":"21.00000009","t":9007199254740993}}`))
			}
			if err := ws.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`{"id":%d,"result":%s}`, req.ID, step.reply))); err != nil {
				t.Error(err)
				return
			}
		}
		ws.ReadMessage()
	})
	for _, name := range []string{"BTCUSDT@trade", "!!!?", "#", "a/b", ""} {
		if err := s.Subscribe(ctx, name); err == nil {
			t.Fatalf("accepted %q", name)
		}
	}
	if err := s.Subscribe(ctx, "btcusdt@trade"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCombined(ctx, true); err != nil {
		t.Fatal(err)
	}
	if v, err := s.Combined(ctx); err != nil || !v {
		t.Fatal(v, err)
	}
	if names, err := s.Subscriptions(ctx); err != nil || len(names) != 1 || names[0] != "btcusdt@trade" {
		t.Fatal(names, err)
	}
	for i, want := range []string{"", "btcusdt@trade"} {
		select {
		case ev := <-s.Events():
			var trade market.WsTradeEvent
			if err := json.Unmarshal(ev.Data, &trade); err != nil || ev.Stream != want || trade.Event != "trade" || trade.Symbol != "BTCUSDT" {
				t.Fatalf("event %+v %v", ev, err)
			}
			if i == 1 && (trade.TradeID != 9007199254740993 || trade.Price != "21.00000009") {
				t.Fatalf("precision lost: %+v", trade)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	if err := s.Unsubscribe(ctx, "btcusdt@trade"); err != nil {
		t.Fatal(err)
	}
	if names, err := s.Subscriptions(ctx); err != nil || len(names) != 0 {
		t.Fatal(names, err)
	}
}

func TestSpotMarketCanceledAckAndRejection(t *testing.T) {
	ctx1, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		var first, second marketRequest
		if err := ws.ReadJSON(&first); err != nil {
			t.Error(err)
			return
		}
		cancel()
		if err := ws.ReadJSON(&second); err != nil {
			t.Error(err)
			return
		}
		ws.WriteJSON(map[string]any{"id": first.ID, "result": true})
		ws.WriteJSON(map[string]any{"id": second.ID, "code": 0, "msg": "Unknown property"})
		ws.WriteMessage(websocket.TextMessage, []byte(`[{"s":"测试USDT"}]`))
		ws.ReadMessage()
	})
	if _, err := s.Combined(ctx1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	var rejected *stream.MarketError
	if _, err := s.Combined(ctx); !errors.As(err, &rejected) || rejected.Code != 0 || rejected.Message != "Unknown property" {
		t.Fatal(err)
	}
	select {
	case ev := <-s.Events():
		if string(ev.Data) != `[{"s":"测试USDT"}]` {
			t.Fatal(string(ev.Data))
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestSpotMarketShutdownAndCancellation(t *testing.T) {
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		ws.ReadMessage()
		ws.WriteMessage(websocket.TextMessage, []byte(`{"stream":"!serverShutdown","data":{"e":"serverShutdown","T":123}}`))
		ws.ReadMessage()
	})
	if _, err := s.Subscriptions(ctx); !errors.Is(err, stream.ErrMarketShutdown) {
		t.Fatal(err)
	}
	ev, ok := <-s.Events()
	if !ok || ev.Stream != "!serverShutdown" {
		t.Fatalf("shutdown event %+v", ev)
	}
	if _, ok := <-s.Events(); ok || !errors.Is(s.Err(), stream.ErrMarketShutdown) {
		t.Fatal(s.Err())
	}
}

func TestSpotMarketRejectsUnsafeEndpoints(t *testing.T) {
	for _, base := range []string{"ws://example.invalid", "https://example.invalid", "wss://key@example.invalid", "wss://example.invalid?a=1", "wss://example.invalid/stream"} {
		dialer := &websocket.Dialer{NetDialContext: func(context.Context, string, string) (net.Conn, error) { t.Fatal("unexpected dial"); return nil, nil }}
		if _, err := (stream.MarketClient{BaseURL: base, Dialer: dialer}).OpenSubscriptions(context.Background()); err == nil {
			t.Fatal(base)
		}
	}
}

func TestSpotMarketPingAndUnicode(t *testing.T) {
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		var req marketRequest
		if err := ws.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		if string(req.Params) != `["测试usdt@kline_1M@+08:00","!miniTicker@arr"]` {
			t.Error(string(req.Params))
			return
		}
		ws.SetPongHandler(func(data string) error {
			if data != "heartbeat" {
				t.Error("wrong pong")
			}
			return ws.WriteJSON(map[string]any{"id": req.ID, "result": nil})
		})
		if err := ws.WriteControl(websocket.PingMessage, []byte("heartbeat"), time.Now().Add(time.Second)); err != nil {
			t.Error(err)
			return
		}
		ws.ReadMessage()
	})
	if err := s.Subscribe(ctx, "测试usdt@kline_1M@+08:00", "!miniTicker@arr"); err != nil {
		t.Fatal(err)
	}
}

func TestSpotMarketOverflow(t *testing.T) {
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		ws.ReadMessage()
		for i := 0; i < 300; i++ {
			if err := ws.WriteMessage(websocket.TextMessage, []byte(`{"e":"trade","s":"BTCUSDT"}`)); err != nil {
				return
			}
		}
		ws.ReadMessage()
	})
	if _, err := s.Subscriptions(ctx); !errors.Is(err, stream.ErrMarketOverflow) {
		t.Fatal(err)
	}
}

func TestSpotMarketClosePending(t *testing.T) {
	received := make(chan struct{})
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		ws.ReadMessage()
		close(received)
		ws.ReadMessage()
	})
	result := make(chan error, 1)
	go func() { _, err := s.Combined(ctx); result <- err }()
	select {
	case <-received:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	s.Close()
	if err := <-result; !errors.Is(err, net.ErrClosed) {
		t.Fatal(err)
	}
	if _, ok := <-s.Events(); ok {
		t.Error("unexpected event")
	}
}

func TestSpotMarketMalformedResponses(t *testing.T) {
	ctx, s := marketFixture(t, func(ws *websocket.Conn) {
		for _, reply := range []string{`{"id":1,"result":null}`, `{"id":2}`, `{"id":3,"result":false}`, `{"code":2,"msg":"Invalid request"}`} {
			if _, _, err := ws.ReadMessage(); err != nil {
				t.Error(err)
				return
			}
			if err := ws.WriteMessage(websocket.TextMessage, []byte(reply)); err != nil {
				t.Error(err)
				return
			}
		}
		ws.ReadMessage()
	})
	if _, err := s.Combined(ctx); err == nil {
		t.Error("accepted null combined")
	}
	if err := s.SetCombined(ctx, true); err == nil {
		t.Error("accepted absent ack")
	}
	if err := s.Subscribe(ctx, "btcusdt@trade"); err == nil {
		t.Error("accepted false ack")
	}
	var e *stream.MarketError
	if _, err := s.Subscriptions(ctx); !errors.As(err, &e) || e.Code != 2 || s.Err() == nil {
		t.Fatal(err)
	}
}
