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

func TestCombined(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/market/stream" || r.URL.Query().Get("streams") != "btcusdt@aggTrade/!markPrice@arr@1s" {
			t.Errorf("bad URL %s", r.URL)
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.WriteMessage(websocket.TextMessage, []byte(`{"stream":"!markPrice@arr@1s","data":[{"s":"BTCUSDT","p":"123.00000001"}]}`))
	}))
	defer s.Close()
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	terminal := errors.New("done")
	err := c.Combined(ctx, stream.MarketRoute, []string{"btcusdt@aggTrade", "!markPrice@arr@1s"}, func(e stream.CombinedEvent) error {
		if e.Stream != "!markPrice@arr@1s" || string(e.Data) != `[{"s":"BTCUSDT","p":"123.00000001"}]` {
			t.Errorf("bad event %+v", e)
		}
		return terminal
	})
	if !errors.Is(err, terminal) {
		t.Fatal(err)
	}
	if err := c.Combined(ctx, stream.PublicRoute, []string{"x/y"}, func(stream.CombinedEvent) error { return nil }); err == nil {
		t.Fatal("invalid stream accepted")
	}
}
