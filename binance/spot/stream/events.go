package stream

import (
	"encoding/json"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
)

// EventMeta carries the Spot event name and exchange event timestamp.
type EventMeta struct {
	Type string `json:"e"`
	Time int64  `json:"E"`
}

// AccountPosition includes only assets possibly affected by the change.
type AccountPosition struct {
	EventMeta
	LastUpdate int64     `json:"u"`
	Balances   []Balance `json:"B"`
}

// Balance preserves the original decimal amounts for a single asset.
type Balance struct {
	Asset  string `json:"a"`
	Free   string `json:"f"`
	Locked string `json:"l"`
}

// BalanceUpdate describes a balance credit or debit.
type BalanceUpdate struct {
	EventMeta
	Asset     string `json:"a"`
	Delta     string `json:"d"`
	ClearTime int64  `json:"T"`
}

// ExternalLockUpdate describes a change caused by an external system.
type ExternalLockUpdate struct {
	EventMeta
	Asset           string `json:"a"`
	Delta           string `json:"d"`
	TransactionTime int64  `json:"T"`
}

// ExecutionReport describes one order lifecycle update. Amounts stay decimal
// strings. Optional numeric fields use pointers to distinguish missing from zero.
type ExecutionReport struct {
	EventMeta
	Symbol                  string  `json:"s"`
	ClientOrderID           string  `json:"c"`
	Side                    string  `json:"S"`
	OrderType               string  `json:"o"`
	TimeInForce             string  `json:"f"`
	Quantity                string  `json:"q"`
	Price                   string  `json:"p"`
	StopPrice               string  `json:"P"`
	IcebergQuantity         string  `json:"F"`
	OrderListID             int64   `json:"g"`
	OriginalClientOrderID   string  `json:"C"`
	ExecutionType           string  `json:"x"`
	OrderStatus             string  `json:"X"`
	RejectReason            string  `json:"r"`
	OrderID                 int64   `json:"i"`
	LastQuantity            string  `json:"l"`
	FilledQuantity          string  `json:"z"`
	LastPrice               string  `json:"L"`
	Commission              string  `json:"n"`
	CommissionAsset         *string `json:"N"`
	TransactionTime         int64   `json:"T"`
	TradeID                 int64   `json:"t"`
	ExecutionID             int64   `json:"I"`
	OnBook                  bool    `json:"w"`
	Maker                   bool    `json:"m"`
	Ignored                 bool    `json:"M"`
	CreationTime            int64   `json:"O"`
	FilledQuoteQuantity     string  `json:"Z"`
	LastQuoteQuantity       string  `json:"Y"`
	QuoteOrderQuantity      string  `json:"Q"`
	SelfTradePreventionMode string  `json:"V"`

	WorkingTime                      *int64 `json:"W,omitempty"`
	TrailingDelta                    *int64 `json:"d,omitempty"`
	TrailingTime                     *int64 `json:"D,omitempty"`
	StrategyID                       *int64 `json:"j,omitempty"`
	StrategyType                     *int64 `json:"J,omitempty"`
	PreventedMatchID                 *int64 `json:"v,omitempty"`
	PreventedQuantity                string `json:"A,omitempty"`
	LastPreventedQuantity            string `json:"B,omitempty"`
	TradeGroupID                     *int64 `json:"u,omitempty"`
	CounterOrderID                   *int64 `json:"U,omitempty"`
	CounterSymbol                    string `json:"Cs,omitempty"`
	PreventedExecutionQuantity       string `json:"pl,omitempty"`
	PreventedExecutionPrice          string `json:"pL,omitempty"`
	PreventedExecutionQuoteQuantity  string `json:"pY,omitempty"`
	QuoteNotionalLimit               string `json:"Qq,omitempty"`
	EffectiveSelfTradePreventionMode string `json:"eV,omitempty"`
	MatchType                        string `json:"b,omitempty"`
	AllocationID                     *int64 `json:"a,omitempty"`
	WorkingFloor                     string `json:"k,omitempty"`
	UsedSOR                          *bool  `json:"uS,omitempty"`
	PegPriceType                     string `json:"gP,omitempty"`
	PegOffsetType                    string `json:"gOT,omitempty"`
	PegOffsetValue                   *int64 `json:"gOV,omitempty"`
	PeggedPrice                      string `json:"gp,omitempty"`
	ExpiryReason                     string `json:"eR,omitempty"`
}

// ListStatus is an order-list lifecycle update.
type ListStatus struct {
	EventMeta
	Symbol            string      `json:"s"`
	OrderListID       int64       `json:"g"`
	ContingencyType   string      `json:"c"`
	StatusType        string      `json:"l"`
	OrderStatus       string      `json:"L"`
	RejectReason      string      `json:"r"`
	ListClientOrderID string      `json:"C"`
	TransactionTime   int64       `json:"T"`
	Orders            []ListOrder `json:"O"`
}

// ListOrder identifies a member of an order list.
type ListOrder struct {
	Symbol        string `json:"s"`
	OrderID       int64  `json:"i"`
	ClientOrderID string `json:"c"`
}

// StreamTerminated indicates a subscription ended, not necessarily a disconnect.
type StreamTerminated struct{ EventMeta }

// ListenKeyExpired indicates that a legacy listen key expired. Any key in
// the original envelope is deliberately not copied into the typed event.
type ListenKeyExpired struct{ EventMeta }

// DecodeEvent decodes a JSON push returned by Client.NextUserDataEvent into
// a pointer to the matching Spot event type. For an unknown event type, the
// result is *EventMeta and the caller can inspect the original envelope.Event.
func DecodeEvent(envelope binance.UserDataEvent) (any, error) {
	var meta EventMeta
	if err := json.Unmarshal(envelope.Event, &meta); err != nil {
		return nil, err
	}
	var dst any
	switch meta.Type {
	case "outboundAccountPosition":
		dst = &AccountPosition{}
	case "balanceUpdate":
		dst = &BalanceUpdate{}
	case "externalLockUpdate":
		dst = &ExternalLockUpdate{}
	case "executionReport":
		dst = &ExecutionReport{}
	case "listStatus":
		dst = &ListStatus{}
	case "eventStreamTerminated":
		dst = &StreamTerminated{}
	case "listenKeyExpired":
		dst = &ListenKeyExpired{}
	case "":
		return nil, fmt.Errorf("binance: missing user-data event type")
	default:
		return &meta, nil
	}
	if err := json.Unmarshal(envelope.Event, dst); err != nil {
		return nil, err
	}
	return dst, nil
}
