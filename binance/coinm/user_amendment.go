package coinm

import (
	"encoding/json"
	"errors"
)

// OrderAmendment is the order detail from an AMENDMENT execution event.
// Price and Quantity are the order's decimal strings, not fill amounts.
// ModifyID is a server-echoed caller value, not a unique event identifier.
// It is nil when absent or null; a non-nil "0" is distinct from absence.
type OrderAmendment struct {
	Symbol        string
	ClientOrderID string
	OrderID       int64
	Status        string
	Price         string
	Quantity      string
	ModifyID      *string
}

// OrderAmendment decodes the order details for ORDER_TRADE_UPDATE events whose
// execution type is AMENDMENT. It returns (nil, nil) for other events and
// leaves Raw unchanged. A decoding error does not affect stream delivery.
func (e UserEvent) OrderAmendment() (*OrderAmendment, error) {
	if e.Type != UserEventOrderTradeUpdate {
		return nil, nil
	}
	var frame struct {
		Order map[string]json.RawMessage `json:"o"`
	}
	if err := json.Unmarshal(e.Raw, &frame); err != nil || frame.Order == nil {
		return nil, errors.New("binance COIN-M: malformed order update")
	}
	var executionType string
	if err := json.Unmarshal(frame.Order["x"], &executionType); err != nil || executionType == "" {
		return nil, errors.New("binance COIN-M: malformed order execution type")
	}
	if executionType != "AMENDMENT" {
		return nil, nil
	}
	var out OrderAmendment
	// Locate values by exact keys: both x/X and M/m have distinct meanings.
	// Struct tag matching in encoding/json can fall back to the wrong case.
	for _, f := range []struct {
		key string
		dst any
	}{
		{"s", &out.Symbol}, {"c", &out.ClientOrderID}, {"i", &out.OrderID}, {"X", &out.Status},
		{"p", &out.Price}, {"q", &out.Quantity}, {"M", &out.ModifyID},
	} {
		if raw, ok := frame.Order[f.key]; ok {
			if err := json.Unmarshal(raw, f.dst); err != nil {
				return nil, errors.New("binance COIN-M: malformed order amendment field " + f.key)
			}
		}
	}
	return &out, nil
}
