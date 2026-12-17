package stream

import (
	"encoding/json"
	"testing"
)

func TestPrivateOrderModificationID(t *testing.T) {
	for _, test := range []struct{ raw, want string }{
		{`{"o":{"x":"AMENDMENT","M":"9007199254740993"}}`, "9007199254740993"},
		{`{"o":{"x":"AMENDMENT","M":"0"}}`, "0"},
		{`{"o":{"x":"NEW"}}`, ""},
	} {
		event := UserEvent{Type: "ORDER_TRADE_UPDATE", Raw: json.RawMessage(test.raw)}
		got, err := event.DecodeOrderTradeUpdate()
		if err != nil || got.Order.ModifyID != test.want {
			t.Fatalf("%+v %v", got, err)
		}
	}
}
