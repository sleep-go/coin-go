package stream_test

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
	"github.com/sleep-go/coin-go/binance/futures/stream"
)

func TestMarginCallRiskEventOverSocket(t *testing.T) {
	const price = "187.17127000000000001"
	const margin = "1.61444500000000000003"
	frames := []string{
		`{"e":"MARGIN_CALL","E":1790000000000,"cw":"0.000000000000000001","p":[{"s":"ETHUSDT","ps":"LONG","pa":"1.327","mt":"CROSSED","iw":"0","mp":"` + price + `","up":"-1.166074000000000001","mm":"` + margin + `"}]}`,
		`{"e":"MARGIN_CALL","E":1790000000001,"p":[{"s":"BTCUSDT","ps":"SHORT","mt":"ISOLATED","iw":"3.00000000","pa":"-0.01000","mp":"25000.10","up":"-1.00","mm":"0.15"}]}`,
		`{"e":"listenKeyExpired","E":1790000000002}`,
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/private/ws" || q.Get("events") != "MARGIN_CALL" || q.Get("listenKey") != "fixture-risk-key" {
			t.Errorf("incorrect route: %s", r.URL)
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		for _, frame := range frames {
			if err := conn.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	t.Cleanup(s.Close)
	c := stream.Client{BaseURL: "ws" + strings.TrimPrefix(s.URL, "http")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	seen := 0
	err := c.UserData(ctx, "fixture-risk-key", []string{"MARGIN_CALL"}, func(e stream.UserEvent) error {
		if e.Type != "MARGIN_CALL" {
			return nil
		}
		if seen >= 2 || string(e.Raw) != frames[seen] || e.EventTime != 1790000000000+int64(seen) {
			t.Errorf("wrong ordering or mutated Raw")
		}
		seen++
		got, err := e.DecodeMarginCall()
		if err != nil || len(got.Positions) != 1 {
			t.Errorf("bad decode: %+v %v", got, err)
			return nil
		}
		p := got.Positions[0]
		if seen == 1 {
			if got.CrossWalletBalance == nil || *got.CrossWalletBalance != "0.000000000000000001" || p.MarkPrice != price || p.MaintenanceMargin != margin || p.UnrealizedPnL != "-1.166074000000000001" || p.Symbol != "ETHUSDT" || p.MarginType != "CROSSED" || p.Amount != "1.327" {
				t.Errorf("incorrect crossed report: %+v", got)
			}
		} else if got.CrossWalletBalance != nil || p.IsolatedWallet != "3.00000000" || p.PositionSide != "SHORT" || p.Amount != "-0.01000" || p.MarginType != "ISOLATED" {
			t.Errorf("incorrect isolated report: %+v", got)
		}
		return nil
	})
	if !errors.Is(err, stream.ErrListenKeyExpired) || seen != 2 {
		t.Fatalf("received %d risk events: %v", seen, err)
	}
}

func TestMarginCallDecoderInvalidInputs(t *testing.T) {
	for _, tc := range []struct{ kind, raw string }{
		{"ACCOUNT_UPDATE", `{"p":[]}`},
		{"MARGIN_CALL", `null`},
		{"MARGIN_CALL", `{"p":[{"mp":12.34}]}`},
	} {
		ev := stream.UserEvent{Type: tc.kind, Raw: json.RawMessage(tc.raw)}
		if _, err := ev.DecodeMarginCall(); err == nil {
			t.Errorf("accepted invalid input %s %s", tc.kind, tc.raw)
		}
	}
}
