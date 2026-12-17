package coinm_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/sleep-go/coin-go/binance/coinm"
)

func TestOrderAmendmentWireValues(t *testing.T) {
	zero, large := "0", "9007199254740993"
	for _, tc := range []struct {
		name  string
		extra string
		want  *string
	}{
		{"missing with maker flag", `,"m":false`, nil},
		{"tolerate null ID", `,"m":true,"M":null`, nil},
		{"explicit zero before maker", `,"M":"0","m":true`, &zero},
		{"exact identifier after maker", `,"m":false,"M":"9007199254740993"`, &large},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fmt.Sprintf(`{"e":"ORDER_TRADE_UPDATE","i":"account-alias","o":{"x":"AMENDMENT","s":"BTCUSD_PERP","c":"fixture","i":9007199254740993,"X":"NEW","p":"45000.01000000000001","q":"12.0000000000000000"%s}}`, tc.extra)
			e := coinm.UserEvent{Type: coinm.UserEventOrderTradeUpdate, Raw: json.RawMessage(raw)}
			got, err := e.OrderAmendment()
			if err != nil || got == nil {
				t.Fatalf("expected amendment: %v", err)
			}
			if got.OrderID != 9007199254740993 || got.Symbol != "BTCUSD_PERP" || got.ClientOrderID != "fixture" || got.Status != "NEW" || got.Price != "45000.01000000000001" || got.Quantity != "12.0000000000000000" {
				t.Fatalf("wire values changed: %+v", got)
			}
			if (got.ModifyID == nil) != (tc.want == nil) || tc.want != nil && *got.ModifyID != *tc.want {
				t.Fatal("uppercase M did not preserve exact value or absence")
			}
			if string(e.Raw) != raw {
				t.Fatal("accessor modified Raw")
			}
		})
	}
}

func TestOrderAmendmentFiltersAndErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ty      coinm.UserEventType
		raw     string
		wantErr bool
	}{
		{"unrelated event", coinm.UserEventAlgoUpdate, `{"o":{"x":"AMENDMENT","M":"0"}}`, false},
		{"ordinary update", coinm.UserEventOrderTradeUpdate, `{"o":{"x":"NEW","m":false}}`, false},
		{"ordinary update with M is not amendment", coinm.UserEventOrderTradeUpdate, `{"o":{"x":"TRADE","M":"0","m":false}}`, false},
		{"missing order", coinm.UserEventOrderTradeUpdate, `{"T":1797462200123}`, true},
		{"status is not execution type", coinm.UserEventOrderTradeUpdate, `{"o":{"X":"AMENDMENT","M":"0"}}`, true},
		{"malformed JSON", coinm.UserEventOrderTradeUpdate, `{"o":`, true},
		{"numeric M not string", coinm.UserEventOrderTradeUpdate, `{"o":{"x":"AMENDMENT","M":0}}`, true},
		{"malformed order ID", coinm.UserEventOrderTradeUpdate, `{"o":{"x":"AMENDMENT","i":"9007199254740993"}}`, true},
		{"malformed price", coinm.UserEventOrderTradeUpdate, `{"o":{"x":"AMENDMENT","p":12}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := coinm.UserEvent{Type: tc.ty, Raw: json.RawMessage(tc.raw)}
			got, err := e.OrderAmendment()
			if got != nil || (err != nil) != tc.wantErr {
				t.Fatalf("got %+v, %v; want nil with error=%t", got, err, tc.wantErr)
			}
		})
	}
}
