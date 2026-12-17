package spot_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/official/spot"
)

func TestOfficialSpotWSLoopback(t *testing.T) {
	peer := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws-api/v3" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		defer close(peer)
		var req struct {
			ID, Method string
			Params     map[string]json.RawMessage
		}
		if err := ws.ReadJSON(&req); err != nil {
			t.Error(err)
			return
		}
		if req.Method != "time" || req.ID == "" || req.Params["apiKey"] != nil {
			t.Errorf("bad request %+v", req)
		}
		if err := ws.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": map[string]int64{"serverTime": 9007199254740993}}); err != nil {
			t.Error(err)
			return
		}
		ws.ReadMessage()
	}))
	defer s.Close()
	c, err := spot.NewWS(common.WithWsAPIBasePath("ws" + strings.TrimPrefix(s.URL, "http") + "/ws-api/v3"))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Connect(); err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = c.CloseWebSocketConnection()
		}
	}()
	replies, errs, err := c.GeneralAPI.Time().Id("loopback-time").ExecuteAsync()
	if err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-replies:
		if got == nil || got.Typed == nil || got.Typed.GetStatus() != 200 {
			t.Fatalf("bad reply %+v", got)
		}
		value := got.Typed.GetResult()
		if value.GetServerTime() != 9007199254740993 {
			t.Fatalf("server time %d", value.GetServerTime())
		}
	case err := <-errs:
		t.Fatal(err)
	case <-time.After(3 * time.Second):
		t.Fatal("local server time did not arrive")
	}
	if err := c.CloseWebSocketConnection(); err != nil {
		t.Fatal(err)
	}
	closed = true
	select {
	case <-peer:
	case <-time.After(time.Second):
		t.Fatal("peer did not observe client close")
	}
}

func TestOfficialSpotStreamsCombined(t *testing.T) {
	ready := make(chan struct{})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/stream" || r.URL.Query().Get("streams") != "btcusdt@referencePrice/ethusdt@avgPrice" {
			t.Errorf("unexpected route %s", r.URL)
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		select {
		case <-ready:
		case <-time.After(3 * time.Second):
			return
		}
		for _, payload := range []string{
			`{"stream":"btcusdt@referencePrice","data":{"e":"referencePrice","s":"BTCUSDT","r":"0.00000000001","t":123}}`,
			`{"stream":"ethusdt@avgPrice","data":{"e":"avgPrice","s":"ETHUSDT","w":"2.00000000001","E":126}}`,
		} {
			if err := ws.WriteMessage(websocket.TextMessage, []byte(payload)); err != nil {
				t.Error(err)
				return
			}
		}
		ws.ReadMessage()
	}))
	defer s.Close()
	c, err := spot.NewStreams(common.WithWsStreamsBasePath("ws" + strings.TrimPrefix(s.URL, "http") + "/stream"))
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Connect([]string{"btcusdt@referencePrice", "ethusdt@avgPrice"}); err != nil {
		t.Fatal(err)
	}
	defer c.CloseWebSocketStreamConnection()
	type event struct {
		stream string
		price  any
	}
	results := make(chan event, 2)
	for name, key := range map[string]string{"btcusdt@referencePrice": "r", "ethusdt@avgPrice": "w"} {
		if err := c.On(name, func(m map[string]interface{}) {
			if inner, ok := m["data"].(map[string]interface{}); ok {
				m = inner
			}
			results <- event{name, m[key]}
		}); err != nil {
			t.Fatal(err)
		}
	}
	close(ready)
	want := map[string]string{"btcusdt@referencePrice": "0.00000000001", "ethusdt@avgPrice": "2.00000000001"}
	for range 2 {
		select {
		case got := <-results:
			if got.price != want[got.stream] {
				t.Fatalf("bad event %+v", got)
			}
			delete(want, got.stream)
		case <-time.After(2 * time.Second):
			t.Fatal("stream message not dispatched")
		}
	}
}
