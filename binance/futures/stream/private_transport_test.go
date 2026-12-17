package stream_test

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestPrivatePlaintextIsLimitedToLoopback(t *testing.T) {
	for _, test := range []struct {
		url  string
		dial bool
	}{
		{"ws://example.invalid", false},
		{"ws://localhost.example.invalid", false},
		{"ws://127.0.0.1", true},
		{"ws://[::1]", true},
		{"wss://example.invalid", true},
	} {
		t.Run(test.url, func(t *testing.T) {
			called := false
			d := websocket.Dialer{NetDialContext: func(context.Context, string, string) (net.Conn, error) {
				called = true
				return nil, errors.New("mock dial")
			}}
			c := stream.Client{BaseURL: test.url, Dialer: &d}
			err := c.UserData(context.Background(), "fixtureToken", nil, func(stream.UserEvent) error { return nil })
			if called != test.dial || err == nil || strings.Contains(err.Error(), "fixtureToken") {
				t.Fatalf("dialled=%v, error=%v", called, err)
			}
		})
	}
}
