package trading

import (
	"bytes"
	"encoding/json"
)

const (
	binanceCancelReplaceQuoteKey = "cummulativeQuoteQty"
	legacyCancelReplaceQuoteKey  = "cumulativeQuoteQty"
)

func (r *cancelReplaceResponse) UnmarshalJSON(input []byte) error {
	normalized, err := normalizeCancelReplaceQuoteResponse(input)
	if err != nil {
		return err
	}
	return r.unmarshalCancelReplacePayload(normalized)
}

func (r *cancelReplaceResponse) unmarshalCancelReplacePayload(input []byte) error {
	type responseJSON cancelReplaceResponse
	return json.Unmarshal(input, (*responseJSON)(r))
}

func normalizeCancelReplaceQuoteResponse(input []byte) ([]byte, error) {
	var response map[string]json.RawMessage
	if err := json.Unmarshal(input, &response); err != nil {
		return nil, err
	}
	changed, err := normalizeCancelReplaceOrderQuotes(response)
	if err != nil {
		return nil, err
	}
	if raw := response["data"]; raw != nil {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(raw, &nested); err != nil {
			return nil, err
		}
		nestedChanged, err := normalizeCancelReplaceOrderQuotes(nested)
		if err != nil {
			return nil, err
		}
		if nestedChanged {
			response["data"], err = json.Marshal(nested)
			if err != nil {
				return nil, err
			}
			changed = true
		}
	}
	if !changed {
		return input, nil
	}
	return json.Marshal(response)
}

func normalizeCancelReplaceOrderQuotes(container map[string]json.RawMessage) (bool, error) {
	var changed bool
	for _, key := range [...]string{"cancelResponse", "newOrderResponse"} {
		raw := container[key]
		if raw == nil {
			continue
		}
		var order map[string]json.RawMessage
		if err := json.Unmarshal(raw, &order); err != nil {
			return false, err
		}
		if quantity, present := order[binanceCancelReplaceQuoteKey]; present {
			// Binance's documented spelling wins by presence, even for "0".
			// An explicit null clears the value; it never falls back to the
			// legacy alias, and the empty value is omitted when serialized.
			if bytes.Equal(quantity, []byte("null")) {
				quantity = json.RawMessage(`""`)
			}
			order[legacyCancelReplaceQuoteKey] = quantity
			delete(order, binanceCancelReplaceQuoteKey)
			encoded, err := json.Marshal(order)
			if err != nil {
				return false, err
			}
			container[key] = encoded
			changed = true
		}
	}
	return changed, nil
}
