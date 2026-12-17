package hkstocks_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/hkstocks"
)

func TestOrderStreamFiltersMarketsAndRetainsWireValues(t *testing.T) {
	const key = "local-only-123"
	stop := errors.New("fixture finished")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/equity/ws/"+key+"@orderReportV3" || r.URL.RawQuery != "" ||
			r.Header.Get("X-MBX-APIKEY") != "" {
			t.Errorf("wrong websocket request: %v, header %v", r.URL, r.Header.Get("X-MBX-APIKEY"))
		}
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		for _, frame := range []string{
			`{"ac":"us_equity","b":"EQ_MOCK","i":"US-1","S":"buy","s":"new"}`,
			`{"ac":"us_option","b":"US_OPT","i":"US-2","S":"buy","s":"new"}`,
			`{"ac":"hk_equity","b":"00700","i":9007199254740993,"S":"sell","s":"partially_filled","fq":0.25000001}`,
			`{"ac":"hk_equity","b":"EQ_HK_00700","i":"9007199254740993","S":"sell","s":"filled","ol":null}`,
			`{"ac":"hk_equity","b":"00700","i":"last","S":"sell","s":"filled","ol":false}`,
		} {
			if err := ws.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var reports []hkstocks.OrderReport
	client := hkstocks.OrderStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	err := client.Receive(ctx, key, func(r hkstocks.OrderReport) error {
		reports = append(reports, r)
		if len(reports) == 3 {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || len(reports) != 3 {
		t.Fatalf("reports: %+v, error: %v", reports, err)
	}
	first, second, third := reports[0], reports[1], reports[2]
	if first.Asset != "00700" || second.Asset != "EQ_HK_00700" ||
		string(first.OrderID) != "9007199254740993" || string(second.OrderID) != `"9007199254740993"` ||
		first.Side != "sell" || first.Status != "partially_filled" || second.Status != "filled" ||
		first.OddLot != nil || second.OddLot != nil || string(third.OddLot) != "false" ||
		!strings.Contains(string(first.Raw), "0.25000001") {
		t.Fatalf("wrong decoded reports: %+v", reports)
	}
}

func TestOrderStreamHidesKeyInWireErrors(t *testing.T) {
	const key = "synthetic-redact-me"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ws, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer ws.Close()
		ws.WriteMessage(websocket.TextMessage, []byte(`{"code":-1,"msg":"invalid `+key+`"}`))
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	client := hkstocks.OrderStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	err := client.Receive(ctx, key, func(hkstocks.OrderReport) error {
		t.Error("order handler must not receive server errors")
		return nil
	})
	if err == nil || strings.Contains(err.Error(), key) {
		t.Fatalf("expected redacted failure, got %v", err)
	}
	for _, key := range []string{"", "a@quote", "../private", "fake?query=1"} {
		if err := client.Receive(ctx, key, func(hkstocks.OrderReport) error { return nil }); err == nil {
			t.Error("accepted an invalid key")
		}
	}
}
