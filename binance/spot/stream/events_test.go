package stream_test

import (
	"encoding/json"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/stream"
)

func TestDecodeUserData(t *testing.T) {
	for _, tt := range []struct {
		raw   string
		check func(any) bool
	}{
		{`{"e":"executionReport","E":20,"s":"ETHUSDT","S":"SELL","i":9007199254740993,"I":57,"p":"1.00000000000000009","P":"10","x":"TRADE","X":"FILLED","N":null,"gP":"PRIMARY_PEG","gp":"1.25"}`, func(v any) bool {
			r := v.(*stream.ExecutionReport)
			return r.Time == 20 && r.Symbol == "ETHUSDT" && r.Side == "SELL" && r.OrderID == 9007199254740993 && r.ExecutionID == 57 && r.Price == "1.00000000000000009" && r.StopPrice == "10" && r.ExecutionType == "TRADE" && r.OrderStatus == "FILLED" && r.CommissionAsset == nil && r.PegPriceType == "PRIMARY_PEG" && r.PeggedPrice == "1.25"
		}},
		{`{"e":"listStatus","l":"EXEC_STARTED","L":"EXECUTING","O":[{"s":"BTCUSDT","i":41}]}`, func(v any) bool { return v.(*stream.ListStatus).Orders[0].OrderID == 41 }},
		{`{"e":"outboundAccountPosition","B":[{"a":"ETH","f":"0","l":"1.03"}]}`, func(v any) bool { return v.(*stream.AccountPosition).Balances[0].Locked == "1.03" }},
		{`{"e":"balanceUpdate","d":"-1.03"}`, func(v any) bool { return v.(*stream.BalanceUpdate).Delta == "-1.03" }},
		{`{"e":"externalLockUpdate","T":42}`, func(v any) bool { return v.(*stream.ExternalLockUpdate).TransactionTime == 42 }},
		{`{"e":"eventStreamTerminated","E":51}`, func(v any) bool { return v.(*stream.StreamTerminated).Time == 51 }},
		{`{"e":"futureType","E":42}`, func(v any) bool { return v.(*stream.EventMeta).Type == "futureType" }},
	} {
		v, err := stream.DecodeEvent(binance.UserDataEvent{Event: json.RawMessage(tt.raw)})
		if err != nil || !tt.check(v) {
			t.Errorf("decode %s: %#v %v", tt.raw, v, err)
		}
	}
	for _, raw := range []string{"null", "{}", `{"E":10}`, `{"e":"listStatus","O":false}`} {
		if _, err := stream.DecodeEvent(binance.UserDataEvent{Event: json.RawMessage(raw)}); err == nil {
			t.Errorf("accepted invalid event %s", raw)
		}
	}
}
