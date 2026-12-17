package wsapi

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

type fixtureRequest struct {
	ID     string                     `json:"id"`
	Method string                     `json:"method"`
	Params map[string]json.RawMessage `json:"params"`
}

func loopback(t *testing.T, handler func(fixtureRequest) string) (*Client, context.Context) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws-fapi/v1" {
			t.Errorf("unexpected URL: %s", r.URL)
			http.NotFound(w, r)
			return
		}
		up := websocket.Upgrader{}
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Close()
		for {
			var req fixtureRequest
			if err := c.ReadJSON(&req); err != nil {
				return
			}
			body := strings.Replace(handler(req), "\"$id\"", "\""+req.ID+"\"", 1)
			if err := c.WriteMessage(websocket.TextMessage, []byte(body)); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	c, err := New("fixture-key", "fixture-secret", "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws-fapi/v1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	t.Cleanup(cancel)
	return c, ctx
}

func TestPublicMethods(t *testing.T) {
	c, ctx := loopback(t, func(r fixtureRequest) string {
		if r.ID == "" || r.Params["apiKey"] != nil || r.Params["signature"] != nil {
			t.Errorf("invalid public request metadata")
		}
		switch r.Method {
		case "depth":
			if string(r.Params["limit"]) != "100" || string(r.Params["symbol"]) != `"BTCUSDT"` {
				t.Errorf("invalid depth params: %s", r.Params)
			}
			return `{"id":"$id","status":200,"result":{"lastUpdateId":9007199254740993,"bids":[["90.01","0.1"]]}}`
		case "ticker.price":
			if string(r.Params["symbol"]) == `"BTCUSDT"` {
				return `{"id":"$id","status":200,"result":{"symbol":"BTCUSDT","price":"90.01000"}}`
			}
			return `{"id":"$id","status":200,"result":[{"symbol":"BTCUSDT","price":"90.01000"},{"symbol":"ETHUSDT","price":"39.27"}]}`
		case "ticker.book":
			return `{"id":"$id","status":429,"error":{"code":-1003,"msg":"Too many requests"},"rateLimits":[{"count":40}]}`
		default:
			t.Errorf("unexpected method: %s", r.Method)
			return `{"id":"$id","status":400}`
		}
	})
	d, err := c.Depth(ctx, "BTCUSDT", 100)
	if err != nil || d.Result.LastUpdateID != 9007199254740993 || d.Result.Bids[0][0] != "90.01" {
		t.Fatalf("result=%+v err=%v", d, err)
	}
	for symbol, n := range map[string]int{"BTCUSDT": 1, "": 2} {
		p, err := c.Prices(ctx, symbol)
		if err != nil || len(p.Result) != n || p.Result[0].Price != "90.01000" {
			t.Fatalf("result=%+v err=%v", p, err)
		}
	}
	p, err := c.BookTickers(ctx, "BTCUSDT")
	var exchange *APIError
	if !errors.As(err, &exchange) || exchange.Code != -1003 || exchange.Status != 429 || len(p.RateLimits) != 1 {
		t.Fatalf("result=%+v API error=%v", p, err)
	}
}

func TestEndpointValidation(t *testing.T) {
	for _, endpoint := range []string{"https://example.com/ws-fapi/v1", "ws://example.com/ws-fapi/v1", "wss://ws-api.binance.com/ws-api/v3", "wss://ws-api.binance.com/ws-fapi/v1", "wss://example.com"} {
		if _, err := New("", "", endpoint); err == nil {
			t.Errorf("unexpected endpoint accepted: %q", endpoint)
		}
	}
	c, err := New("", "", "")
	if err != nil || c.transport.BaseURL != "wss://ws-fapi.binance.com/ws-fapi/v1" {
		t.Fatalf("default endpoint invalid: %v", err)
	}
	defer c.Close()
}
