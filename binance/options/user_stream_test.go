package options_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/options"
)

const optKey = "Options-Test_Secret123"

func localPrivate(t *testing.T, serve func(*websocket.Conn)) options.UserDataStreams {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/private/ws/"+optKey || r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("incorrect private route or credentials")
		}
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Close()
		c.SetReadDeadline(time.Now().Add(3 * time.Second))
		serve(c)
	}))
	t.Cleanup(server.Close)
	return options.UserDataStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
}

func TestOptionsUserStreamDelivery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	const account = `{"e":"ACCOUNT_UPDATE","E":1700000000000,"x":9007199254740993,"balance":"0.00100000000000000001"}`
	socket := localPrivate(t, func(c *websocket.Conn) {
		for _, frame := range []string{
			`{"stream":"` + optKey + `","data":` + account + `}`,
			`{"e":"BALANCE_POSITION_UPDATE","E":2}`,
			`{"e":"ORDER_TRADE_UPDATE","E":3,"T":4,"t":8}`,
			`{"e":"GREEK_UPDATE","E":4}`, `{"e":"RISK_LEVEL_CHANGE","E":5}`, `{"e":"FUTURE_EVENT","x":42}`,
			`{"stream":"` + optKey + `","data":{"e":"listenKeyExpired","E":6,"listenKey":"` + optKey + `"}}`,
		} {
			if err := c.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
		// Expiry must be detected before the server closes.
		c.ReadMessage()
	})
	var got []options.UserEventType
	err := socket.Receive(ctx, optKey, func(event options.UserEvent) error {
		got = append(got, event.Type)
		if strings.Contains(string(event.Raw), optKey) {
			t.Error("key exposed in private data")
		}
		if event.Type == options.UserEventAccountUpdate && (string(event.Raw) != account || event.EventTime != 1700000000000) {
			t.Error("lost account metadata or numeric precision")
		}
		if event.Type == options.UserEventOrderTradeUpdate && event.TransactionTime != 4 {
			t.Error("trade timestamp not preserved")
		}
		return nil
	})
	want := []options.UserEventType{options.UserEventAccountUpdate, options.UserEventBalancePositionUpdate, options.UserEventOrderTradeUpdate, options.UserEventGreekUpdate, options.UserEventRiskLevelChange, "FUTURE_EVENT", options.UserEventListenKeyExpired}
	if !errors.Is(err, options.ErrListenKeyExpired) || !slices.Equal(got, want) {
		t.Fatalf("unexpected delivery or expiration: %v %v", got, err)
	}
}
func TestOptionsUserStreamHeartbeatAndCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	pong := make(chan string, 1)
	socket := localPrivate(t, func(c *websocket.Conn) {
		c.SetPongHandler(func(payload string) error { pong <- payload; cancel(); return nil })
		if err := c.WriteControl(websocket.PingMessage, []byte("opt-ping"), time.Now().Add(time.Second)); err != nil {
			t.Error(err)
			return
		}
		c.ReadMessage()
	})
	err := socket.Receive(ctx, optKey, func(options.UserEvent) error { t.Error("unexpected event"); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case got := <-pong:
		if got != "opt-ping" {
			t.Error("pong payload changed")
		}
	default:
		t.Fatal("missing pong")
	}
}
func TestOptionsUserStreamInvalidFramesAndRedaction(t *testing.T) {
	for _, frame := range []string{"", `{"stream":"` + optKey + `","data":null}`, `{"code":-1125,"msg":"` + optKey + `"}`, `{"e":"ACCOUNT_UPDATE","E":1,"x":"` + optKey + `"}`, `{"E":1}`, `{"e":"ORDER_TRADE_UPDATE","T":"abc"}`} {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		socket := localPrivate(t, func(c *websocket.Conn) {
			if frame == "" {
				c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, optKey), time.Now().Add(time.Second))
				return
			}
			c.WriteMessage(websocket.TextMessage, []byte(frame))
		})
		err := socket.Receive(ctx, optKey, func(options.UserEvent) error { t.Error("invalid event delivered"); return nil })
		cancel()
		if err == nil || errors.Is(err, options.ErrListenKeyExpired) || strings.Contains(err.Error(), optKey) {
			t.Error("unexpected error or key disclosure")
		}
	}
}
func TestOptionsUserStreamOrigin(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, base := range []string{"ws://outside.invalid", "https://outside.invalid", "wss://user:pass@outside.invalid", "wss://outside.invalid?x=y", "wss://outside.invalid/private", "wss://outside.invalid#f"} {
		err := (options.UserDataStreams{BaseURL: base}).Receive(ctx, optKey, func(options.UserEvent) error { return nil })
		if err == nil || strings.Contains(err.Error(), optKey) {
			t.Error("bad origin accepted or key disclosed")
		}
	}
	for _, key := range []string{"", "../a", "foo?query", "bad%2f", "user@host", "a b"} {
		if err := (options.UserDataStreams{}).Receive(ctx, key, func(options.UserEvent) error { return nil }); err == nil || !strings.Contains(err.Error(), "invalid listen key") {
			t.Error("bad key not rejected")
		}
	}
}

func TestOptionsListenKeyContract(t *testing.T) {
	calls := make(chan string, 4)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/eapi/v1/listenKey" || r.Header.Get("X-MBX-APIKEY") != "local" {
			t.Error("incorrect Options listen key auth or path")
		}
		calls <- r.Method
		if r.Method == "POST" {
			fmt.Fprintf(w, `{"listenKey":%q,"expiration":1762855900452}`, optKey)
			return
		}
		fmt.Fprint(w, `{}`)
	}))
	defer s.Close()
	c := options.NewClient(binance.NewClient("local", "", s.URL))
	ctx := context.Background()
	key, err := c.StartUserStream(ctx)
	if err != nil || key.ListenKey != optKey || key.Expiration != 1762855900452 {
		t.Fatalf("start: %v", err)
	}
	if _, err := c.KeepAliveUserStream(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.CloseUserStream(ctx); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 || <-calls != "POST" || <-calls != "PUT" || <-calls != "DELETE" {
		t.Error("unexpected listen-key lifecycle")
	}
}

func TestOptionsExpiryStringTimestamp(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	socket := localPrivate(t, func(c *websocket.Conn) {
		c.WriteMessage(websocket.TextMessage, []byte(`{"e":"listenKeyExpired","E":"1700000000001","listenKey":"`+optKey+`"}`))
	})
	var got options.UserEvent
	err := socket.Receive(ctx, optKey, func(e options.UserEvent) error { got = e; return nil })
	if !errors.Is(err, options.ErrListenKeyExpired) || got.EventTime != 1700000000001 || got.Raw != nil {
		t.Fatalf("expected redacted expiry with string timestamp: %v", err)
	}
}
