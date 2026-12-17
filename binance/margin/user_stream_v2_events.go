package margin

import (
	"encoding/json"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
	spotstream "github.com/sleep-go/coin-go/binance/spot/stream"
)

// MarginLevelChangeV2 reports a cross-margin level or warning status change.
type MarginLevelChangeV2 struct {
	Type      string `json:"e"`
	EventTime int64  `json:"E"`
	Level     string `json:"l"`
	Status    string `json:"s"`
}

// LiabilityChangeV2 reports changes to cross-margin liabilities. UpdateType
// can be BORROW, REPAY, INTEREST, or DEBT_CHANGE.
type LiabilityChangeV2 struct {
	Type        string        `json:"e"`
	EventTime   int64         `json:"E"`
	UpdateType  string        `json:"t"`
	Liabilities []LiabilityV2 `json:"L"`
}

// LiabilityV2 preserves decimal amounts from a liability-change event.
type LiabilityV2 struct {
	Asset     string `json:"a"`
	Principal string `json:"p"`
	Interest  string `json:"i"`
}

// UnknownUserDataEventV2 preserves an unrecognized Margin v2 event verbatim
// so callers can handle future event types without a client upgrade.
type UnknownUserDataEventV2 struct {
	Type    string
	Payload json.RawMessage
}

// DecodeUserDataEventV2 decodes a raw JSON frame from the dedicated
// Margin v2 stream (UserDataStreamV2.StreamURL). It does not open or renew a
// stream. It returns *MarginLevelChangeV2, *LiabilityChangeV2, or one of
// spotstream's shared event types (AccountPosition, BalanceUpdate,
// ExecutionReport, ListStatus, StreamTerminated). Other event types are
// preserved as *UnknownUserDataEventV2.
//
// See the Margin changelog:
// https://developers.binance.com/en/docs/products/margin-trading/change-log
func DecodeUserDataEventV2(payload []byte) (any, error) {
	// The protocol uses both e (type) and E (timestamp). A map to raw
	// fields avoids encoding/json's case-insensitive struct-tag fallback.
	var header map[string]json.RawMessage
	if err := json.Unmarshal(payload, &header); err != nil {
		return nil, err
	}
	var eventType string
	if raw := header["e"]; len(raw) != 0 {
		if err := json.Unmarshal(raw, &eventType); err != nil {
			return nil, err
		}
	}
	var event any
	switch eventType {
	case "marginLevelChange":
		event = &MarginLevelChangeV2{}
	case "liabilityChange":
		event = &LiabilityChangeV2{}
	case "outboundAccountPosition", "balanceUpdate", "executionReport", "listStatus", "eventStreamTerminated":
		// Binance uses the same payload fields as Spot for these event types.
		// The dedicated Margin stream sends them directly, not in a WS API envelope.
		return spotstream.DecodeEvent(binance.UserDataEvent{Event: payload})
	case "":
		return nil, fmt.Errorf("binance margin: missing v2 user-data event type")
	default:
		return &UnknownUserDataEventV2{Type: eventType, Payload: append(json.RawMessage(nil), payload...)}, nil
	}
	if err := json.Unmarshal(payload, event); err != nil {
		return nil, err
	}
	return event, nil
}
