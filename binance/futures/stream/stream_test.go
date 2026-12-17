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

func TestUSDMStreamRoutesAndCancellation(t *testing.T) {
	for _, tt := range []struct {
		path, fixture string
		call          func(context.Context, stream.Client, context.CancelFunc) error
	}{
		{"/public/ws/btcusdt@bookTicker", `{"s":"BTCUSDT","u":9007199254740993,"b":"1.00000000001","A":"2"}`, func(ctx context.Context, c stream.Client, cancel context.CancelFunc) error {
			return c.BookTicker(ctx, "BTCUSDT", func(e stream.BookTicker) error {
				if e.UpdateID != 9007199254740993 || e.BidPrice != "1.00000000001" || e.AskQuantity != "2" {
					t.Errorf("%+v", e)
				}
				cancel()
				return nil
			})
		}},
		{"/market/ws/btcusdt@ticker", `{"s":"BTCUSDT","c":"1.01","n":42}`, func(ctx context.Context, c stream.Client, cancel context.CancelFunc) error {
			return c.Ticker(ctx, "BTCUSDT", func(e stream.Ticker) error {
				if e.LastPrice != "1.01" || e.Trades != 42 {
					t.Errorf("%+v", e)
				}
				cancel()
				return nil
			})
		}},
		{"/market/ws/!markPrice@arr@1s", `[{"s":"ETHUSDT","p":"23","ap":"22.5","st":1}]`, func(ctx context.Context, c stream.Client, cancel context.CancelFunc) error {
			return c.AllMarkPrices(ctx, true, func(e []stream.MarkPrice) error {
				if len(e) != 1 || e[0].MovingAverage != "22.5" || e[0].SymbolType != 1 {
					t.Errorf("%+v", e)
				}
				cancel()
				return nil
			})
		}},
	} {
		if tt.call == nil {
			continue
		}
		t.Run(tt.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tt.path {
					t.Errorf("route %s want %s", r.URL.Path, tt.path)
				}
				conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
				if err != nil {
					return
				}
				defer conn.Close()
				conn.WriteMessage(websocket.TextMessage, []byte(tt.fixture))
				conn.ReadMessage()
			}))
			defer s.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := tt.call(ctx, stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}, cancel); !errors.Is(err, context.Canceled) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestInvalidSymbol(t *testing.T) {
	c := stream.Client{BaseURL: "ws://unused.invalid"}
	if err := c.BookTicker(context.Background(), "BTC/USDT", func(stream.BookTicker) error { return nil }); err == nil || !strings.Contains(err.Error(), "symbol") {
		t.Fatal(err)
	}
}

func TestStreamCancelsBlockedRead(t *testing.T) {
	received := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		close(received)
		conn.ReadMessage()
	}))
	defer s.Close()
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- c.MarkPrice(ctx, "BTCUSDT", false, func(stream.MarkPrice) error { return nil }) }()
	select {
	case <-received:
		cancel()
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not interrupt read")
	}
}
