package binance

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestWSStreamControlFramesAndClose(t *testing.T) {
	const payload = "server-heartbeat"
	ping := make(chan string, 1)
	pong := make(chan string, 1)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetPingHandler(func(s string) error {
			select {
			case ping <- s:
			default:
			}
			return conn.WriteControl(websocket.PongMessage, []byte(s), time.Now().Add(time.Second))
		})
		conn.SetPongHandler(func(s string) error {
			select {
			case pong <- s:
			default:
			}
			return nil
		})
		conn.WriteControl(websocket.PingMessage, []byte(payload), time.Now().Add(time.Second))
		conn.ReadMessage()
	}))
	defer s.Close()

	c := NewWsClient(false, false)
	defer c.Close()
	wsURL := "ws" + strings.TrimPrefix(s.URL, "http")
	result := make(chan error, 1)
	go func() { result <- c.Serve(wsURL, nil, nil) }()
	for label, ch := range map[string]<-chan string{"ping": ping, "pong": pong} {
		select {
		case got := <-ch:
			if label == "pong" && got != payload {
				t.Fatalf("pong payload = %q, want %q", got, payload)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("server did not receive %s", label)
		}
	}
	duplicate := make(chan error, 1)
	go func() { duplicate <- c.Serve(wsURL, nil, nil) }()
	select {
	case err := <-duplicate:
		if err == nil {
			t.Error("second Serve succeeded")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second Serve was not rejected")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve did not exit after Close")
	}
}
