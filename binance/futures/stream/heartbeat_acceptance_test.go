package stream_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestUSDmPrivateStreamHeartbeatAndExpiry(t *testing.T) {
	const pingPayload = "fixture-heartbeat"
	pongReceived := make(chan string, 1)
	serviceErr := make(chan error, 1)
	closeRead := errors.New("fixture received pong")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			serviceErr <- err
			return
		}
		defer conn.Close()
		conn.SetPongHandler(func(data string) error { pongReceived <- data; return closeRead })
		deadline := time.Now().Add(3 * time.Second)
		if err := conn.WriteControl(websocket.PingMessage, []byte(pingPayload), deadline); err != nil {
			serviceErr <- err
			return
		}
		if err := conn.SetReadDeadline(deadline); err != nil {
			serviceErr <- err
			return
		}
		if _, _, err := conn.ReadMessage(); !errors.Is(err, closeRead) {
			serviceErr <- err
			return
		}
		err = conn.WriteMessage(websocket.TextMessage, []byte(`{"e":"listenKeyExpired","E":101,"listenKey":"testKey"}`))
		serviceErr <- err
	}))
	defer s.Close()
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	var kind string
	err := c.UserData(ctx, "testKey", nil, func(event stream.UserEvent) error { kind = event.Type; return nil })
	if !errors.Is(err, stream.ErrListenKeyExpired) || kind != "listenKeyExpired" {
		t.Errorf("unexpected private stream completion: event=%s error=%v", kind, err)
	}
	select {
	case data := <-pongReceived:
		if data != pingPayload {
			t.Errorf("pong did not echo server ping")
		}
	case <-ctx.Done():
		t.Error("server did not receive a pong")
	}
	select {
	case err := <-serviceErr:
		if err != nil {
			t.Errorf("fixture transport: %v", err)
		}
	case <-ctx.Done():
		t.Error("fixture did not complete")
	}
}
