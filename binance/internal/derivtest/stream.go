package derivtest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// CheckStream validates the raw URL and typed callback through a localhost
// WebSocket server, without creating or using any exchange account.
func CheckStream[T any](t *testing.T, path, payload string, run func(context.Context, string, func(T) error) error, verify func(T) bool) {
	t.Helper()
	handled := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(handled)
		if r.URL.RequestURI() != path {
			t.Errorf("route = %q, want %q", r.URL.RequestURI(), path)
		}
		if r.Header.Get("X-MBX-APIKEY") != "" {
			t.Error("public connection included credentials")
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		if err := conn.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	stop := errors.New("handled")
	got := false
	err := run(ctx, "ws"+strings.TrimPrefix(server.URL, "http"), func(e T) error {
		got = verify(e)
		if !got {
			t.Errorf("unexpected event %+v", e)
		}
		return stop
	})
	if !errors.Is(err, stop) || !got {
		t.Fatalf("callback verified = %t, error = %v", got, err)
	}
	select {
	case <-handled:
	case <-ctx.Done():
		t.Fatal("server did not return")
	}
}
