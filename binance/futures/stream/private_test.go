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

func TestPrivateRoutesAndExpiry(t *testing.T) {
	for _, events := range [][]string{nil, {"ACCOUNT_UPDATE"}} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(events) == 0 && r.URL.Path != "/private/ws/testKey" || len(events) > 0 && (r.URL.Path != "/private/ws" || r.URL.Query().Get("events") != "ACCOUNT_UPDATE" || r.URL.Query().Get("listenKey") != "testKey") {
				t.Errorf("bad URL %s", r.URL)
			}
			conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			conn.WriteMessage(websocket.TextMessage, []byte(`{"e":"ACCOUNT_UPDATE","E":10,"T":5,"a":{"m":"FUNDING_FEE","S":"BTCUSDT","B":[{"a":"USDT","wb":"0.0123345554321"}]}}`))
			conn.WriteMessage(websocket.TextMessage, []byte(`{"e":"listenKeyExpired","E":11,"listenKey":"testKey"}`))
		}))
		c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		var got []string
		err := c.UserData(ctx, "testKey", events, func(e stream.UserEvent) error {
			got = append(got, e.Type)
			if e.Type == "ACCOUNT_UPDATE" {
				a, err := e.DecodeAccountUpdate()
				if err != nil || a.Data.Balances[0].WalletBalance != "0.0123345554321" || a.Data.Symbol != "BTCUSDT" {
					t.Errorf("wrong account data %+v %v", a, err)
				}
			}
			return nil
		})
		cancel()
		s.Close()
		if !errors.Is(err, stream.ErrListenKeyExpired) || strings.Join(got, ",") != "ACCOUNT_UPDATE,listenKeyExpired" {
			t.Fatalf("events=%v err=%v", got, err)
		}
	}
}
func TestPrivateHandshakeDoesNotExposeKey(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	defer s.Close()
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := c.UserData(ctx, "testKey", nil, func(stream.UserEvent) error { return nil })
	if err == nil || strings.Contains(err.Error(), "testKey") {
		t.Fatal(err)
	}
}
