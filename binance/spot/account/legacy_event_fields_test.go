package account_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/account"
	"github.com/sleep-go/coin-go/binance/spot/stream"
)

const execution = `{"e":"executionReport","E":101,"s":"BTCUSDT","i":105,"I":9007199254740993,"m":false,"M":true,"D":-1,"v":0,"V":"EXPIRE_MAKER","A":"0.0040000","B":"0.0020000","u":12,"U":9007199254740995,"Cs":"BTCUSDT","pl":"0.0020001","pL":"1.00100001","pY":"0.0020002","Qq":"90.00000000","eV":"DECREMENT","b":"ONE_PARTY_TRADE_REPORT","a":0,"k":"SOR","uS":false,"gP":"PRIMARY_PEG","gOT":"PRICE_LEVEL","gOV":0,"gp":"1.000000000001","eR":"INSUFFICIENT_LIQUIDITY"}`
const absent = `{"e":"executionReport","E":102,"s":"BTCUSDT","i":106,"I":11,"M":false}`
const list = `{"e":"listStatus","E":103,"s":"BTCUSDT","g":57,"c":"OTO","l":"EXEC_STARTED","L":"EXECUTING","T":99,"O":[{"s":"BTCUSDT","i":108,"c":"leg"}]}`

func legacyEventsServer(t *testing.T, combined bool, frames ...string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if combined && (r.URL.Path != "/stream" || r.URL.Query().Get("streams") != "local-fixture") ||
			!combined && r.URL.Path != "/ws/local-fixture" {
			t.Errorf("unexpected stream target: %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		peer, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer peer.Close()
		deadline := time.Now().Add(3 * time.Second)
		peer.SetWriteDeadline(deadline)
		for _, frame := range frames {
			if combined {
				frame = `{"stream":"local-fixture","data":` + frame + `}`
			}
			if err := peer.WriteMessage(websocket.TextMessage, []byte(frame)); err != nil {
				t.Error(err)
				return
			}
		}
		msg := websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")
		if err := peer.WriteControl(websocket.CloseMessage, msg, deadline); err != nil {
			t.Error(err)
			return
		}
		peer.SetReadDeadline(deadline)
		_, _, _ = peer.ReadMessage()
	}))
}

func TestLegacyUserDataCallbackFields(t *testing.T) {
	for _, combined := range []bool{false, true} {
		t.Run(fmt.Sprintf("combined=%t", combined), func(t *testing.T) {
			server := legacyEventsServer(t, combined, execution, absent, list)
			defer server.Close()
			c := binance.NewWsClient(combined, false, "ws"+strings.TrimPrefix(server.URL, "http"))
			defer c.Close()
			run := account.NewWsUserData
			if combined {
				run = account.NewStreamUserData
			}
			var reports []*account.WsExecutionReportEvent
			var lists []*account.WsListStatusEvent
			err := run(c, "local-fixture", nil, nil,
				func(e *account.WsExecutionReportEvent) { reports = append(reports, e) },
				func(e *account.WsListStatusEvent) { lists = append(lists, e) },
				nil, nil)
			if err != nil || len(reports) != 2 || len(lists) != 1 {
				t.Fatalf("stream: %d reports, %d lists, %v", len(reports), len(lists), err)
			}
			r := reports[0]
			if r.Id != 105 || r.IsMaker || r.SelfTradePreventionMode != "EXPIRE_MAKER" || r.TrailingTime != -1 {
				t.Errorf("legacy fields overwritten by case-folding: %+v", r)
			}
			if lists[0].Time != 103 || lists[0].OrderListId != 57 || len(lists[0].Orders) != 1 || lists[0].Orders[0].OrderId != 108 {
				t.Errorf("legacy list changed: %+v", lists[0])
			}
		})
	}
}

func TestLegacyExecutionReportUsesExactWireKeys(t *testing.T) {
	for _, tc := range []struct {
		name, json string
		id         int64
		maker      bool
		stp        string
	}{
		{name: "prevented match only", json: `{"v":0}`},
		{name: "STP mode only", json: `{"V":"EXPIRE_MAKER"}`, stp: "EXPIRE_MAKER"},
		{name: "execution ID only", json: `{"I":9007199254740993}`},
		{name: "reserved maker flag only", json: `{"M":true}`},
		{name: "maker before reserved", json: `{"m":false,"M":true}`},
		{name: "reserved before maker", json: `{"M":false,"m":true}`, maker: true},
		{name: "order before execution", json: `{"i":42,"I":9007199254740993}`, id: 42},
		{name: "execution before order", json: `{"I":9007199254740993,"i":42}`, id: 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var event account.WsExecutionReportEvent
			if err := json.Unmarshal([]byte(tc.json), &event); err != nil {
				t.Fatal(err)
			}
			if event.Id != tc.id || event.IsMaker != tc.maker || string(event.SelfTradePreventionMode) != tc.stp {
				t.Errorf("got order ID %d, maker %t, STP %q; want %d, %t, %q",
					event.Id, event.IsMaker, event.SelfTradePreventionMode, tc.id, tc.maker, tc.stp)
			}
		})
	}
}

func TestLegacyTypedOrderCallbacks(t *testing.T) {
	for _, combined := range []bool{false, true} {
		t.Run(fmt.Sprintf("combined=%t", combined), func(t *testing.T) {
			server := legacyEventsServer(t, combined, execution, absent, list)
			defer server.Close()
			c := binance.NewWsClient(combined, false, "ws"+strings.TrimPrefix(server.URL, "http"))
			defer c.Close()
			run := account.NewWsUserDataOrderEvents
			if combined {
				run = account.NewStreamUserDataOrderEvents
			}
			var reports []*stream.ExecutionReport
			var lists []*stream.ListStatus
			err := run(c, "local-fixture",
				func(e *stream.ExecutionReport) { reports = append(reports, e) },
				func(e *stream.ListStatus) { lists = append(lists, e) },
				nil)
			if err != nil || len(reports) != 2 || len(lists) != 1 {
				t.Fatalf("stream: %d reports, %d lists, %v", len(reports), len(lists), err)
			}
			expectLegacyEventFields(t, reports[0], execution)
			expectLegacyEventFields(t, lists[0], list)
			fields := legacyEventFields(t, reports[1])
			for _, key := range []string{"v", "u", "U", "a", "uS", "gOV", "Qq", "eV", "eR"} {
				if _, ok := fields[key]; ok {
					t.Errorf("omitted optional field %s was materialized", key)
				}
			}
		})
	}
}

func expectLegacyEventFields(t *testing.T, event any, input string) {
	t.Helper()
	got := legacyEventFields(t, event)
	var expect map[string]json.RawMessage
	if err := json.Unmarshal([]byte(input), &expect); err != nil {
		t.Fatal(err)
	}
	for key, want := range expect {
		if string(got[key]) != string(want) {
			t.Errorf("%s = %s, want %s", key, got[key], want)
		}
	}
}

func legacyEventFields(t *testing.T, event any) map[string]json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}
