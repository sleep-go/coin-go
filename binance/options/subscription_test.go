package options

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func optionsSocket(t *testing.T, path string, serve func(*websocket.Conn)) MarketStreams {
	t.Helper()
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(done)
		if r.RequestURI != path {
			t.Errorf("got %q want %q", r.RequestURI, path)
		}
		c, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer c.Close()
		c.SetReadDeadline(time.Now().Add(4 * time.Second))
		serve(c)
	}))
	t.Cleanup(func() {
		srv.Close()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("server stuck")
		}
	})
	return MarketStreams{BaseURL: "ws" + strings.TrimPrefix(srv.URL, "http") + "/"}
}

func TestOptionsSubscriptions(t *testing.T) {
	for _, tc := range []struct {
		route         Route
		name, payload string
	}{
		{PublicRoute, "btc-270123-126000-c@optionTrade", `{"e":"trade","t":9007199254740993,"p":"1.0000"}`},
		{MarketRoute, "btcusdt@optionMarkPrice", `[{"e":"markPrice","mp":"770.543"}]`},
		{MarketRoute, "!optionSymbol", `{"e":"optionSymbol","s":"BTC-270123-126000-C"}`},
	} {
		t.Run(string(tc.route), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			names := fmt.Sprintf("[%q]", tc.name)
			client := optionsSocket(t, "/"+string(tc.route)+"/stream", func(c *websocket.Conn) {
				pong := false
				c.SetPongHandler(func(data string) error { pong = data == "opt"; return nil })
				for i, cmd := range []struct{ method, params, result string }{
					{"SUBSCRIBE", names, "null"}, {"LIST_SUBSCRIPTIONS", "", names}, {"GET_PROPERTY", `["combined"]`, "true"}, {"SET_PROPERTY", `["combined",false]`, "null"}, {"UNSUBSCRIBE", names, "null"},
				} {
					var got struct {
						ID     uint64
						Method string
						Params json.RawMessage
					}
					if err := c.ReadJSON(&got); err != nil {
						t.Error(err)
						return
					}
					if got.ID != uint64(i+1) || got.Method != cmd.method || string(got.Params) != cmd.params {
						t.Errorf("unexpected request %+v", got)
					}
					if i == 0 {
						c.WriteMessage(websocket.PingMessage, []byte("opt"))
						c.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`{"stream":%q,"data":%s}`, tc.name, tc.payload)))
					}
					if i == 4 {
						c.WriteMessage(websocket.TextMessage, []byte(tc.payload))
					}
					c.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf(`{"result":%s,"id":%d}`, cmd.result, got.ID)))
				}
				if !pong {
					t.Error("missing pong")
				}
			})
			s, err := client.OpenSubscriptions(ctx, tc.route)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			if err = s.Subscribe(ctx, tc.name); err != nil {
				t.Fatal(err)
			}
			if got, err := s.Subscriptions(ctx); err != nil || len(got) != 1 || got[0] != tc.name {
				t.Fatalf("list %v %v", got, err)
			}
			if got, err := s.Combined(ctx); err != nil || !got {
				t.Fatalf("combined %v %v", got, err)
			}
			if err = s.SetCombined(ctx, false); err != nil {
				t.Fatal(err)
			}
			if err = s.Unsubscribe(ctx, tc.name); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{tc.name, ""} {
				ev := <-s.Events()
				if ev.Stream != name || string(ev.Data) != tc.payload {
					t.Fatalf("got %q %s", ev.Stream, ev.Data)
				}
			}
			if _, ok := <-s.Events(); ok {
				t.Error("unexpected event")
			}
		})
	}
}

func TestOptionsControlLimits(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	client := optionsSocket(t, "/public/stream", func(c *websocket.Conn) {
		for i, reply := range []string{`{"id":1,"error":{"code":0,"msg":"bad"}}`, `{"id":2,"result":null}`, `{"id":3,"result":null}`, `{"code":0,"msg":"bad"}`} {
			var req struct{ Params []string }
			if err := c.ReadJSON(&req); err != nil {
				t.Error(err)
				return
			}
			if i == 1 && len(req.Params) != 200 {
				t.Errorf("got %d", len(req.Params))
			}
			c.WriteMessage(websocket.TextMessage, []byte(reply))
		}
	})
	s, err := client.OpenSubscriptions(ctx, PublicRoute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	names := make([]string, 201)
	for i := range names {
		names[i] = fmt.Sprintf("btc-270123-%d-c@optionTrade", 100000+i)
	}
	for _, bad := range [][]string{nil, names, {"BTC@optionTrade"}, {"a@b/c"}, {names[0], names[0]}} {
		if err := s.Subscribe(ctx, bad...); err == nil {
			t.Fatal("accepted invalid names")
		}
	}
	var rejection *SubscriptionError
	if err := s.Subscribe(ctx, names[200]); !errors.As(err, &rejection) || rejection.Code != 0 {
		t.Fatalf("error = %v", err)
	}
	if err := s.Subscribe(ctx, names[:200]...); err != nil {
		t.Fatal(err)
	}
	if err := s.Subscribe(ctx, names[200]); err == nil {
		t.Fatal("accepted 201 streams")
	}
	if err := s.Unsubscribe(ctx, names[0]); err != nil {
		t.Fatal(err)
	}
	if err := s.Subscribe(ctx, names[200]); !errors.As(err, &rejection) || !errors.As(s.Err(), &rejection) {
		t.Fatalf("uncorrelated error %v %v", err, s.Err())
	}
}

func TestOptionsControlInterruption(t *testing.T) {
	for _, tc := range []struct{ name, reply string }{
		{"missing result", `{"id":1}`}, {"wrong id", `{"id":2,"result":null}`}, {"invalid envelope", `{"stream":"!index@arr","data":null}`}, {"cancel", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			life, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			call, stop := context.WithCancel(life)
			defer stop()
			client := optionsSocket(t, "/market/stream", func(c *websocket.Conn) {
				if _, _, err := c.ReadMessage(); err != nil {
					t.Error(err)
					return
				}
				if tc.reply == "" {
					stop()
				} else {
					c.WriteMessage(websocket.TextMessage, []byte(tc.reply))
				}
				if _, _, err := c.ReadMessage(); err == nil {
					t.Error("unexpected follow-on command")
				}
			})
			s, err := client.OpenSubscriptions(life, MarketRoute)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			err = s.Subscribe(call, "!index@arr")
			if err == nil || (tc.reply == "" && !errors.Is(err, context.Canceled)) {
				t.Fatalf("got %v", err)
			}
			if _, ok := <-s.Events(); ok || s.Err() == nil || life.Err() != nil {
				t.Fatalf("session not closed promptly: %v", s.Err())
			}
		})
	}
}

func TestOptionsControlOverflow(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	client := optionsSocket(t, "/market/stream", func(c *websocket.Conn) {
		for range 257 {
			if err := c.WriteMessage(websocket.TextMessage, []byte(`[]`)); err != nil {
				t.Error(err)
				return
			}
		}
		c.ReadMessage()
	})
	s, err := client.OpenSubscriptions(ctx, MarketRoute)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	<-s.ctx.Done()
	if !errors.Is(s.Err(), ErrSubscriptionOverflow) {
		t.Fatal(s.Err())
	}
}
