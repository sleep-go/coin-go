package binance

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestStreamHandshakeError(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	err := NewWsClient(false, false).Serve("ws"+strings.TrimPrefix(server.URL, "http"), nil, nil)
	if !errors.Is(err, websocket.ErrBadHandshake) {
		t.Fatalf("Serve: got %v, want bad handshake", err)
	}
}

func TestStreamPingAndClose(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		ping := conn.PingHandler()
		conn.SetPingHandler(func(payload string) error {
			if err := ping(payload); err != nil {
				return err
			}
			return conn.WriteMessage(websocket.TextMessage, []byte("ok"))
		})
		conn.ReadMessage()
	}))
	defer server.Close()
	c := NewWsClient(false, false)
	var received string
	err := c.Serve("ws"+strings.TrimPrefix(server.URL, "http"), func(_ int, data []byte) {
		received = string(data)
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	}, nil)
	if err != nil || received != "ok" {
		t.Fatalf("Serve: got %q, %v", received, err)
	}
}

func TestStreamInvalidEventRecovery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		for _, msg := range []string{"null", "{", "42"} {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
				t.Error(err)
				return
			}
		}
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		conn.ReadMessage()
	}))
	defer server.Close()
	c := NewWsClient(false, false)
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	var received, bad int
	err := WsHandler(c, "ws"+strings.TrimPrefix(server.URL, "http"), func(value int) {
		received = value
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	}, func(mt int, err error) {
		if mt == websocket.TextMessage && err != nil {
			bad++
		}
	})
	if err != nil || received != 42 || bad != 2 {
		t.Fatalf("event=%d bad=%d err=%v", received, bad, err)
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
}
