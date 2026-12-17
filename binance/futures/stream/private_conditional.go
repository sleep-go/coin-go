package stream

import "fmt"

// AlgoOrderUpdate contains the typed body of an ALGO_UPDATE user event.
type AlgoOrderUpdate struct {
	Order AlgoOrderEvent `json:"o"`
}

// AlgoOrderEvent describes one conditional order lifecycle update.
// Prices and quantities remain decimal strings as received.
type AlgoOrderEvent struct {
	ClientAlgoID string `json:"caid"`
	AlgoID       int64  `json:"aid"`
	AlgoType     string `json:"at"`
	OrderType    string `json:"o"`
	Symbol       string `json:"s"`
	Side         string `json:"S"`
	PositionSide string `json:"ps"`
	TimeInForce  string `json:"f"`
	Quantity     string `json:"q"`
	Status       string `json:"X"`
	// ActualOrderID may be empty before the order reaches the matching engine.
	ActualOrderID           string `json:"ai"`
	AverageFillPrice        string `json:"ap"`
	ExecutedQuantity        string `json:"aq"`
	ActualOrderType         string `json:"act"`
	TriggerPrice            string `json:"tp"`
	Price                   string `json:"p"`
	SelfTradePreventionMode string `json:"V"`
	WorkingType             string `json:"wt"`
	PriceMatch              string `json:"pm"`
	ClosePosition           bool   `json:"cp"`
	PriceProtect            bool   `json:"pP"`
	ReduceOnly              bool   `json:"R"`
	TriggerTime             int64  `json:"tt"`
	GoodTillDate            int64  `json:"gtd"`
	FailureReason           string `json:"rm"`
	// Activated distinguishes absent from false, and only has meaning for
	// trailing orders. Status can remain NEW as Activated changes to true.
	Activated *bool `json:"ia,omitempty"`
	// Chase orders can include these three sub-price fields.
	SubPriceType       string `json:"spt,omitempty"`
	SubPriceValue      string `json:"spv,omitempty"`
	SubPriceLimitValue string `json:"splv,omitempty"`
}

// DecodeAlgoOrderUpdate decodes a private conditional order update.
func (e UserEvent) DecodeAlgoOrderUpdate() (AlgoOrderUpdate, error) {
	data, err := decodeUserEvent[struct {
		Order *AlgoOrderEvent `json:"o"`
	}](e, "ALGO_UPDATE")
	if err != nil {
		return AlgoOrderUpdate{}, err
	}
	if data.Order == nil {
		return AlgoOrderUpdate{}, fmt.Errorf("binance futures: missing ALGO_UPDATE order payload")
	}
	return AlgoOrderUpdate{Order: *data.Order}, nil
}

// ConditionalOrderTriggerReject contains a TP/SL order rejected after triggering.
type ConditionalOrderTriggerReject struct {
	Order ConditionalOrderRejection `json:"or"`
}

// ConditionalOrderRejection identifies the rejected order and explains why it failed.
type ConditionalOrderRejection struct {
	Symbol  string `json:"s"`
	OrderID int64  `json:"i"`
	Reason  string `json:"r"`
}

// DecodeConditionalOrderTriggerReject decodes the rejection of a triggered
// take-profit or stop-loss order from a private user event.
func (e UserEvent) DecodeConditionalOrderTriggerReject() (ConditionalOrderTriggerReject, error) {
	data, err := decodeUserEvent[struct {
		Order *ConditionalOrderRejection `json:"or"`
	}](e, "CONDITIONAL_ORDER_TRIGGER_REJECT")
	if err != nil {
		return ConditionalOrderTriggerReject{}, err
	}
	if data.Order == nil {
		return ConditionalOrderTriggerReject{}, fmt.Errorf("binance futures: missing CONDITIONAL_ORDER_TRIGGER_REJECT order payload")
	}
	return ConditionalOrderTriggerReject{Order: *data.Order}, nil
}
