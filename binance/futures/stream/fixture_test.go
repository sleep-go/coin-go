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

func assertStream[T any](t *testing.T, path, payload string, call func(context.Context, stream.Client, func(T) error) error, check func(T)) {
	t.Helper()
	terminal := errors.New("test handler done")
	err := runStreamFixture(t, path, payload, call, func(e T) error { check(e); return terminal })
	if !errors.Is(err, terminal) {
		t.Fatalf("got %v; wanted handler error", err)
	}
}

func runStreamFixture[T any](t *testing.T, path, payload string, call func(context.Context, stream.Client, func(T) error) error, handle func(T) error) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			t.Errorf("got route %v; want %v", r.URL.Path, path)
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer ws.Close()
		ws.WriteMessage(websocket.TextMessage, []byte(payload))
		ws.ReadMessage()
	}))
	defer s.Close()
	return call(ctx, stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}, handle)
}
