package margin_test

import (
	"reflect"
	"testing"

	"github.com/sleep-go/coin-go/binance/margin"
	spotstream "github.com/sleep-go/coin-go/binance/spot/stream"
)

func TestDecodeMarginV2UserDataEvent(t *testing.T) {
	for _, tt := range []struct {
		payload string
		want    any
	}{
		{`{"e":"marginLevelChange","E":1789055758837,"l":"1.20","s":"MARGIN_CALL"}`, &margin.MarginLevelChangeV2{Type: "marginLevelChange", EventTime: 1789055758837, Level: "1.20", Status: "MARGIN_CALL"}},
		{`{"e":"liabilityChange","E":1789024038062,"t":"BORROW","L":[{"a":"USDT","p":"520.00054700","i":"0.00000000"},{"a":"BNB","p":"0.00000000","i":"0.00000000000000000001"}]}`, &margin.LiabilityChangeV2{Type: "liabilityChange", EventTime: 1789024038062, UpdateType: "BORROW", Liabilities: []margin.LiabilityV2{{Asset: "USDT", Principal: "520.00054700", Interest: "0.00000000"}, {Asset: "BNB", Principal: "0.00000000", Interest: "0.00000000000000000001"}}}},
		{`{"e":"outboundAccountPosition","E":9007199254740992}`, &spotstream.AccountPosition{EventMeta: spotstream.EventMeta{Type: "outboundAccountPosition", Time: 9007199254740992}}},
		{`{"e":"balanceUpdate","E":9}`, &spotstream.BalanceUpdate{EventMeta: spotstream.EventMeta{Type: "balanceUpdate", Time: 9}}},
		{`{"e":"executionReport","E":10}`, &spotstream.ExecutionReport{EventMeta: spotstream.EventMeta{Type: "executionReport", Time: 10}}},
		{`{"e":"listStatus","E":11}`, &spotstream.ListStatus{EventMeta: spotstream.EventMeta{Type: "listStatus", Time: 11}}},
		{`{"e":"eventStreamTerminated","E":1793646860552}`, &spotstream.StreamTerminated{EventMeta: spotstream.EventMeta{Type: "eventStreamTerminated", Time: 1793646860552}}},
	} {
		got, err := margin.DecodeUserDataEventV2([]byte(tt.payload))
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("decode %s: got %+v, %v; want %+v", tt.payload, got, err, tt.want)
		}
	}
}

func TestDecodeMarginV2UserDataEventUnknownAndMalformed(t *testing.T) {
	const payload = `{"e":"futureMarginEvent","x":{"n":9007199254740995}}`
	b := []byte(payload)
	got, err := margin.DecodeUserDataEventV2(b)
	event, ok := got.(*margin.UnknownUserDataEventV2)
	b[0] = '0'
	if err != nil || !ok || event.Type != "futureMarginEvent" || string(event.Payload) != payload {
		t.Fatalf("unknown event did not keep independent raw bytes: %+v, %v", got, err)
	}
	for _, p := range []string{`null`, `{}`, `{"E":200}`, `{"e":5}`, `{"e":"liabilityChange","L":{}}`, `{"e":"marginLevelChange","l":1.2}`, `{"e":"executionReport","i":"garbled"}`} {
		if _, err := margin.DecodeUserDataEventV2([]byte(p)); err == nil {
			t.Errorf("accepted malformed frame %s", p)
		}
	}
}
