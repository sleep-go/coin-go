package derivws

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

func wsURL(server *httptest.Server) string {
	return "ws" + strings.TrimPrefix(server.URL, "http")
}

func TestCombinedPongAndContext(t *testing.T) {
	serverDone := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(serverDone)
		if r.URL.Path != "/namespace/stream" || r.URL.RawQuery != "streams=btcusd_perp@aggTrade/!ticker@arr" {
			t.Errorf("unexpected URL: %s", r.URL)
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		conn.SetPongHandler(func(payload string) error {
			if payload != "it" {
				t.Errorf("pong payload = %q", payload)
			}
			return conn.WriteMessage(websocket.TextMessage, []byte(`{"stream":"!ticker@arr","data":[{"p":"1.00000001"}]}`))
		})
		if err := conn.WriteControl(websocket.PingMessage, []byte("it"), time.Now().Add(time.Second)); err != nil {
			t.Error(err)
			return
		}
		_, _, _ = conn.ReadMessage()
	}))
	defer server.Close()
	type event struct {
		Stream string          `json:"stream"`
		Data   json.RawMessage `json:"data"`
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var called bool
	err := Combined(ctx, wsURL(server)+"/namespace/", []string{"btcusd_perp@aggTrade", "!ticker@arr"}, 2, func(e event) error {
		called = true
		if e.Stream != "!ticker@arr" || string(e.Data) != `[{"p":"1.00000001"}]` {
			t.Errorf("event = %+v", e)
		}
		cancel()
		return nil
	})
	if !called || !errors.Is(err, context.Canceled) {
		t.Fatalf("called %t, error %v", called, err)
	}
	select {
	case <-serverDone:
	case <-time.After(time.Second):
		t.Fatal("context did not close the connection")
	}
}

func TestCancellationWhileNoUpdates(t *testing.T) {
	ready := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	done := make(chan error, 1)
	go func() {
		done <- Raw(ctx, wsURL(server), "symbol@ticker", func(json.RawMessage) error {
			t.Error("unexpected callback")
			return nil
		})
	}()
	select {
	case <-ready:
	case <-ctx.Done():
		t.Fatal("no connection")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("context did not unblock read")
	}
}

func TestTerminalMessages(t *testing.T) {
	stop := errors.New("stop")
	for _, tc := range []struct {
		name, payload, want string
		kind                int
		called              bool
	}{
		{"handler error", `{"s":"BTC"}`, "stop", websocket.TextMessage, true},
		{"null", "null", "non-null JSON", websocket.TextMessage, false},
		{"binary", `{"s":"BTC"}`, "non-null JSON", websocket.BinaryMessage, false},
		{"invalid JSON", "{", "decode", websocket.TextMessage, false},
		{"API error", `{"error":{"code":2,"msg":"invalid symbol"}}`, "server error 2: invalid symbol", websocket.TextMessage, false},
		{"code", `{"code":-1121,"msg":"Invalid symbol."}`, "server error -1121: Invalid symbol.", websocket.TextMessage, false},
		{"normal close", "", "", websocket.CloseMessage, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err != nil {
					t.Error(err)
					return
				}
				defer conn.Close()
				data := []byte(tc.payload)
				if tc.kind == websocket.CloseMessage {
					data = websocket.FormatCloseMessage(websocket.CloseNormalClosure, "end")
				}
				if err := conn.WriteMessage(tc.kind, data); err != nil {
					t.Error(err)
				}
			}))
			defer server.Close()
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			called := false
			err := Raw(ctx, wsURL(server), "symbol@ticker", func(v struct {
				Symbol string `json:"s"`
			}) error { called = true; if v.Symbol != "BTC" {
				t.Errorf("symbol = %q", v.Symbol)
			}; return stop })
			if called != tc.called || (tc.want == "" && err != nil) || (tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want))) {
				t.Fatalf("called %t, error %v", called, err)
			}
			if tc.called && !errors.Is(err, stop) {
				t.Fatalf("handler error lost: %v", err)
			}
		})
	}
}

func TestInvalidStreamConfiguration(t *testing.T) {
	ctx := context.Background()
	onEvent := func(json.RawMessage) error { return nil }
	for _, base := range []string{"https://local", "ws://", "ws://user:secret@local", "ws://local?", "ws://local#frag", "ws://local?version=1"} {
		if err := Raw(ctx, base, "symbol@ticker", onEvent); err == nil || !strings.Contains(err.Error(), "base URL") {
			t.Fatalf("base %q: %v", base, err)
		}
	}
	for _, names := range [][]string{nil, {"a", "b"}, {"a/@b"}, {"a?b"}} {
		if err := Combined(ctx, "ws://example.invalid", names, 1, onEvent); err == nil || !strings.Contains(err.Error(), "stream name") {
			t.Fatalf("names %q: %v", names, err)
		}
	}
}
