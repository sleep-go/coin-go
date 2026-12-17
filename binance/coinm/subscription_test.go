package coinm_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/coinm"
)

func TestDynamicMarketControls(t *testing.T) {
	const initial = "btcusd_perp@markPrice@1s"
	const added = "ethusd_perp@bookTicker"
	type frame struct {
		ID     uint64
		Method string
		Params json.RawMessage
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stream" || r.URL.Query().Get("streams") != initial || r.Header.Get("X-MBX-APIKEY") != "" {
			t.Errorf("unexpected dynamic endpoint or headers: %s", r.URL)
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		u := websocket.Upgrader{}
		conn, err := u.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		conn.SetReadDeadline(time.Now().Add(4 * time.Second))
		conn.SetWriteDeadline(time.Now().Add(4 * time.Second))
		for i, step := range []struct{ method, params, result string }{
			{"LIST_SUBSCRIPTIONS", "", `["` + initial + `"]`},
			{"SUBSCRIBE", `["` + added + `"]`, "null"},
			{"LIST_SUBSCRIPTIONS", "", `["` + initial + `","` + added + `"]`},
			{"GET_PROPERTY", `["combined"]`, "true"},
			{"SET_PROPERTY", `["combined",false]`, "null"},
			{"UNSUBSCRIBE", `["` + added + `"]`, "null"},
			{"LIST_SUBSCRIPTIONS", "", `["` + initial + `"]`},
		} {
			var f frame
			if err := conn.ReadJSON(&f); err != nil {
				t.Error(err)
				return
			}
			if f.ID != uint64(i+1) || f.Method != step.method || string(f.Params) != step.params {
				t.Errorf("unexpected control request: %+v, params %s", f, f.Params)
				return
			}
			if i == 1 {
				event := `{"stream":"` + added + `","data":{"e":"bookTicker","b":"123.00000001"}}`
				if err := conn.WriteMessage(websocket.TextMessage, []byte(event)); err != nil {
					t.Error(err)
					return
				}
			}
			if err := conn.WriteJSON(map[string]any{"id": f.ID, "result": json.RawMessage(step.result)}); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	m := coinm.MarketStreams{BaseURL: "ws" + strings.TrimPrefix(srv.URL, "http")}
	for _, invalid := range [][]string{{"BTCUSD_perp@depth"}, {initial, initial}, {"bad?auth=x"}} {
		if s, err := m.OpenSubscriptions(ctx, invalid...); err == nil {
			s.Close()
			t.Fatalf("accepted invalid names: %v", invalid)
		}
	}
	s, err := m.OpenSubscriptions(ctx, initial)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	list := func(want string) {
		t.Helper()
		names, err := s.Subscriptions(ctx)
		if err != nil || strings.Join(names, ",") != want {
			t.Fatalf("subscriptions %v: %v, want %s", names, err, want)
		}
	}
	list(initial)
	if err := s.Subscribe(ctx, added); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-s.Events():
		var data struct {
			Bid string `json:"b"`
		}
		if got.Stream != added || json.Unmarshal(got.Data, &data) != nil || data.Bid != "123.00000001" {
			t.Fatalf("market frame: %+v", got)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	list(initial + "," + added)
	if combined, err := s.Combined(ctx); err != nil || !combined {
		t.Fatalf("combined=%v, err=%v", combined, err)
	}
	if err := s.SetCombined(ctx, false); err != nil {
		t.Fatal(err)
	}
	if err := s.Unsubscribe(ctx, added); err != nil {
		t.Fatal(err)
	}
	list(initial)
}
