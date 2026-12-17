package sbe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

const fakeKey = "FAKE-Ed25519-Key"

func loopback(t *testing.T, handler http.HandlerFunc) (string, *tls.Config) {
	t.Helper()
	srv := httptest.NewTLSServer(handler)
	t.Cleanup(srv.Close)
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())
	return "wss" + strings.TrimPrefix(srv.URL, "https"), &tls.Config{RootCAs: pool}
}

func TestStream(t *testing.T) {
	pong := make(chan string, 1)
	payloads := [][]byte{fixture(t, btc), fixture(t, tradesFixture), fixture(t, snapshotFixture), fixture(t, diffFixture)}
	origin, config := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/stream?streams=btcusdt@bestBidAsk/%E5%B8%81usdt@trade/ethusdt@depth20/%E5%B8%81eth@depth" || r.Header.Get("X-MBX-APIKEY") != fakeKey || r.Header.Get("Authorization") != "" {
			t.Error("bad request")
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		ws.SetPongHandler(func(s string) error { pong <- s; return nil })
		ws.WriteMessage(websocket.PingMessage, []byte{0, 255})
		for _, p := range payloads {
			ws.WriteMessage(websocket.BinaryMessage, p)
		}
		ws.WriteMessage(websocket.TextMessage, []byte(`{"code":2,"msg":"control"}`))
		ws.WriteMessage(websocket.TextMessage, []byte(`{"e":"serverShutdown","E":1,"T":22}`))
		ws.SetReadDeadline(time.Now().Add(4 * time.Second))
		ws.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, config, fakeKey, "BTCUSDT@bestBidAsk", "币USDT@trade", "ETHUSDT@depth20", "币ETH@depth")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for i := 0; i < 6; i++ {
		e, err := c.Read()
		if err != nil {
			t.Fatal(err)
		}
		switch i {
		case 0:
			if e.BestBidAsk == nil {
				t.Fatal(i)
			}
		case 1:
			if e.Trades == nil {
				t.Fatal(i)
			}
		case 2:
			if e.DepthSnapshot == nil {
				t.Fatal(i)
			}
		case 3:
			if e.DepthDiff == nil {
				t.Fatal(i)
			}
		case 4:
			if len(e.Control) == 0 || e.Shutdown != nil {
				t.Fatal(i)
			}
		case 5:
			if e.Shutdown == nil || e.Shutdown.T != 22 {
				t.Fatal(i)
			}
		}
	}
	select {
	case s := <-pong:
		if s != "\x00\xff" {
			t.Error("pong")
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Read(); !errors.Is(err, context.Canceled) && !errors.Is(err, ErrServerShutdown) {
				t.Error(err)
			}
		}()
	}
	cancel()
	wg.Wait()
}

func TestStreamValidation(t *testing.T) {
	path, err := streamPath([]string{"BTCUSDT@bestBidAsk"})
	if path != "/ws/btcusdt@bestBidAsk" || err != nil {
		t.Fatal(path, err)
	}
	for _, in := range [][]string{nil, make([]string, 1025), {"a@bestbidask"}, {"@trade"}, {"a@depth5"}, {"a/b@trade"}, {"a?x@trade"}, {"a@trade", "A@trade"}, {"a@trade@trade"}} {
		if _, err := streamPath(in); err == nil {
			t.Error("invalid stream accepted")
		}
	}
	for _, key := range []string{"", "\r\nx: y", "with space"} {
		if _, err := dial(context.Background(), "wss://127.0.0.1:0", nil, key, "btc@trade"); err == nil {
			t.Error("bad key")
		}
	}
}

func TestStreamRedirect(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/ws/btc@trade" {
			t.Error("followed redirect")
		}
		http.Redirect(w, r, "/leak/"+fakeKey, http.StatusFound)
	})
	_, err := dial(context.Background(), origin, cfg, fakeKey, "btc@trade")
	if err == nil || !strings.Contains(err.Error(), "HTTP 302") || strings.Contains(err.Error(), fakeKey) {
		t.Fatal(err)
	}
}

func TestStreamBadMessage(t *testing.T) {
	for _, p := range [][]byte{nil, make([]byte, 8), fixture(t, btc), make([]byte, maxMessage+1)} {
		origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
			ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer ws.Close()
			ws.WriteMessage(websocket.BinaryMessage, p)
		})
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		c, err := dial(ctx, origin, cfg, fakeKey, "btc@trade")
		if err != nil {
			t.Fatal(err)
		}
		_, err = c.Read()
		if err == nil || ctx.Err() != nil {
			t.Fatal(err)
		}
		c.Close()
		cancel()
	}
}

func TestStreamCancelDuringUpgrade(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		cancel()
		select {
		case <-r.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("upgrade left open")
		}
	})
	if _, err := dial(ctx, origin, cfg, fakeKey, "BTC@trade"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestStreamPeerClose(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(1000, fakeKey))
	})
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "btc@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err = c.Read(); err == nil || strings.Contains(err.Error(), fakeKey) || ctx.Err() != nil {
		t.Fatal(err)
	}
}

func TestStreamTerminalRead(t *testing.T) {
	origin, cfg := loopback(t, func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		ws.Close()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	c, err := dial(ctx, origin, cfg, fakeKey, "btc@trade")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for range 1050 {
		if _, err := c.Read(); err == nil {
			t.Fatal("unexpected success")
		}
	}
}
