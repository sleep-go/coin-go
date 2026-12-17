package margin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMarginListenToken(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/userListenToken", map[string]string{"symbol": "ETHUSDT", "isIsolated": "true", "validity": "3601000"}, `{"token":"fixture+/=token","expirationTime":1758792204196}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CreateListenToken(ctx, c, margin.ListenTokenOptions{Isolated: true, Symbol: "ETHUSDT", Validity: time.Hour + time.Second})
			if err != nil || v.Token != "fixture+/=token" || v.ExpirationTime != 1758792204196 {
				t.Fatalf("%+v %v", v, err)
			}
			if strings.Contains(fmt.Sprintf("%#v %v", v, v), v.Token) {
				t.Fatal("listen token leaked in fmt")
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method+" "+r.URL.Path != tt.route || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(h, q.Encode())
				if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
					t.Error("invalid timestamp or signature")
				}
				q.Del("timestamp")
				q.Del("recvWindow")
				if len(q) != len(tt.params) {
					t.Errorf("unexpected parameters: %v", q)
				}
				for k, v := range tt.params {
					if q.Get(k) != v {
						t.Errorf("parameter %s = %q, want %q", k, q.Get(k), v)
					}
				}
				fmt.Fprint(w, tt.response)
			}))
			defer srv.Close()
			tt.call(t, context.Background(), binance.NewClient("test-key", "test-secret", srv.URL))
		})
	}
}

func TestSubscribeListenToken(t *testing.T) {
	upgrader := websocket.Upgrader{}
	const token = "fixture+/=token"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		for _, valid := range []bool{false, true} {
			var req struct {
				ID     string                     `json:"id"`
				Method string                     `json:"method"`
				Params map[string]json.RawMessage `json:"params"`
			}
			if err := ws.ReadJSON(&req); err != nil {
				t.Error(err)
				return
			}
			if req.ID == "" || req.Method != "userDataStream.subscribe.listenToken" || len(req.Params) != 1 || string(req.Params["listenToken"]) != `"fixture+/=token"` {
				t.Errorf("unexpected WS wire request: %+v", req)
			}
			if !valid {
				if err := ws.WriteJSON(map[string]any{"id": req.ID, "status": 400, "error": map[string]any{"code": -1209, "msg": "invalid listen token"}}); err != nil {
					t.Error(err)
					return
				}
				continue
			}
			if err := ws.WriteJSON(map[string]any{"id": req.ID, "status": 200, "result": map[string]int64{"subscriptionId": 0, "expirationTime": 1749094553955907}}); err != nil {
				t.Error(err)
				return
			}
		}
		if err := ws.WriteMessage(websocket.TextMessage, []byte(`{"subscriptionId":0,"event":{"e":"eventStreamTerminated","E":1759089357377}}`)); err != nil {
			t.Error(err)
		}
	}))
	defer s.Close()
	c := binance.NewWsApiHMACClient("must-not-be-sent", "must-not-be-used", "ws"+strings.TrimPrefix(s.URL, "http"))
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := margin.SubscribeListenToken(ctx, c, token)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1209 {
		t.Fatalf("expected typed -1209, got %v", err)
	}
	v, err := margin.SubscribeListenToken(ctx, c, token)
	if err != nil || v.ID != 0 || v.ExpirationTime != 1749094553955907 {
		t.Fatalf("subscribe: %+v %v", v, err)
	}
	event, err := c.NextUserDataEvent(ctx)
	if err != nil || event.SubscriptionID != 0 || !strings.Contains(string(event.Event), "eventStreamTerminated") {
		t.Fatalf("stream termination: %+v %v", event, err)
	}
}

func TestMarginListenTokenMigrationError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sapi/v1/userListenToken" {
			t.Errorf("unexpected fallback to %s", r.URL.Path)
		}
		if r.URL.Query().Has("isIsolated") || r.URL.Query().Has("validity") {
			t.Error("unexpected options for default cross stream")
		}
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":-3086,"msg":"Margin User Data Stream has been migrated"}`)
	}))
	defer s.Close()
	_, err := margin.CreateListenToken(context.Background(), binance.NewClient("key", "secret", s.URL), margin.ListenTokenOptions{})
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -3086 {
		t.Fatalf("expected typed -3086, got %v", err)
	}
}
