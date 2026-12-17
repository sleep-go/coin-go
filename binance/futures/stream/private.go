package stream

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ErrListenKeyExpired indicates that the caller must create a new listen key.
var ErrListenKeyExpired = errors.New("binance futures: listen key expired")

// UserEvent is one private user-data event. Do not log Raw: it can contain
// financial data or a listen key.
type UserEvent struct {
	Type            string
	EventTime       int64
	TransactionTime int64
	Raw             json.RawMessage
}

// UserData receives the user stream identified by a key obtained from Start.
// Pass nil events for the full stream, or select documented event names.
// Custom endpoints must use wss unless they point to a loopback address.
// The caller owns the key: keep it active with KeepAlive, then use Close when
// done with the key. Transport cancellation does not invalidate a shared key.
// Reconcile with REST after disconnect before applying further updates.
func (c Client) UserData(ctx context.Context, listenKey string, events []string, handle func(UserEvent) error) error {
	if listenKey == "" || strings.ContainsFunc(listenKey, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) {
		return fmt.Errorf("binance futures: invalid listen key")
	}
	if handle == nil {
		return fmt.Errorf("binance futures: nil private stream handler")
	}
	seen := make(map[string]bool, len(events))
	for _, event := range events {
		if !validStreamName(event) || strings.ContainsAny(event, "!@") || seen[event] {
			return fmt.Errorf("binance futures: invalid or duplicate private event filter")
		}
		seen[event] = true
	}
	path := "/private/ws/" + listenKey
	var query url.Values
	if len(events) > 0 {
		path = "/private/ws"
		query = url.Values{"listenKey": {listenKey}, "events": {strings.Join(events, "/")}}
	}
	err := receivePath(ctx, c, path, query, true, func(raw json.RawMessage) error {
		var m struct {
			Type            string `json:"e"`
			EventTime       int64  `json:"E"`
			TransactionTime int64  `json:"T"`
		}
		if err := json.Unmarshal(raw, &m); err != nil {
			return fmt.Errorf("binance futures: decode private event header")
		}
		if m.Type == "" {
			return fmt.Errorf("binance futures: missing private event type")
		}
		if err := handle(UserEvent{m.Type, m.EventTime, m.TransactionTime, raw}); err != nil {
			return err
		}
		if m.Type == "listenKeyExpired" {
			return ErrListenKeyExpired
		}
		return nil
	})
	if err != nil && strings.Contains(err.Error(), listenKey) {
		return fmt.Errorf("binance futures: private WebSocket failed")
	}
	return err
}

// AccountUpdate contains the changed balances or positions, not a full snapshot.
type AccountUpdate struct {
	Data AccountChanges `json:"a"`
}

// AccountChanges contains the reason and affected assets and positions.
type AccountChanges struct {
	Reason    string         `json:"m"`
	Symbol    string         `json:"S"`
	Balances  []UserBalance  `json:"B"`
	Positions []UserPosition `json:"P"`
}

// UserBalance is one balance delta.
type UserBalance struct {
	Asset              string `json:"a"`
	WalletBalance      string `json:"wb"`
	CrossWalletBalance string `json:"cw"`
	Change             string `json:"bc"`
}

// UserPosition is one changed position.
type UserPosition struct {
	Symbol                 string `json:"s"`
	Amount                 string `json:"pa"`
	EntryPrice             string `json:"ep"`
	BreakEvenPrice         string `json:"bep"`
	AccumulatedRealizedPnL string `json:"cr"`
	UnrealizedPnL          string `json:"up"`
	MarginType             string `json:"mt"`
	IsolatedWallet         string `json:"iw"`
	Side                   string `json:"ps"`
}

// DecodeAccountUpdate decodes an ACCOUNT_UPDATE event.
func (e UserEvent) DecodeAccountUpdate() (AccountUpdate, error) {
	return decodeUserEvent[AccountUpdate](e, "ACCOUNT_UPDATE")
}

// OrderTradeUpdate describes changes to one order.
type OrderTradeUpdate struct {
	Order UserOrder `json:"o"`
}

// UserOrder preserves the order identifiers and amounts in an order update.
type UserOrder struct {
	Symbol        string `json:"s"`
	ClientOrderID string `json:"c"`
	OrderID       int64  `json:"i"`
	// ModifyID is a string in AMENDMENT events and absent otherwise.
	ModifyID           string `json:"M,omitempty"`
	TradeID            int64  `json:"t"`
	Side               string `json:"S"`
	Type               string `json:"o"`
	TimeInForce        string `json:"f"`
	ExecutionType      string `json:"x"`
	Status             string `json:"X"`
	Quantity           string `json:"q"`
	Price              string `json:"p"`
	AveragePrice       string `json:"ap"`
	LastFilledQuantity string `json:"l"`
	FilledQuantity     string `json:"z"`
	LastFilledPrice    string `json:"L"`
	ReduceOnly         bool   `json:"R"`
	RealizedPnL        string `json:"rp"`
	PositionSide       string `json:"ps"`
	TradeTime          int64  `json:"T"`
}

// DecodeOrderTradeUpdate decodes an ORDER_TRADE_UPDATE event. Fields not
// modeled here remain available in Raw along with all other event types.
func (e UserEvent) DecodeOrderTradeUpdate() (OrderTradeUpdate, error) {
	return decodeUserEvent[OrderTradeUpdate](e, "ORDER_TRADE_UPDATE")
}

func decodeUserEvent[T any](e UserEvent, kind string) (T, error) {
	var dst T
	if e.Type != kind {
		return dst, fmt.Errorf("binance futures: expected %s", kind)
	}
	return dst, json.Unmarshal(e.Raw, &dst)
}
