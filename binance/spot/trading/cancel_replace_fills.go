package trading

import "encoding/json"

// CancelReplaceFill describes a replacement-order fill without rounding decimal values or trade IDs.
type CancelReplaceFill struct {
	Price           string `json:"price"`
	Qty             string `json:"qty"`
	Commission      string `json:"commission"`
	CommissionAsset string `json:"commissionAsset"`
	TradeID         int64  `json:"tradeId"`
}

type cancelReplaceResponseJSON cancelReplaceResponse

var cancelReplaceFillPaths = [2][]string{
	{"newOrderResponse", "fills"},
	{"data", "newOrderResponse", "fills"},
}

func (r *cancelReplaceResponse) unmarshalCancelReplacePayload(input []byte) error {
	// Successfully decoded legacy responses retain string fills as before.
	var legacy cancelReplaceResponseJSON
	legacyErr := json.Unmarshal(input, &legacy)
	if legacyErr == nil {
		*r = cancelReplaceResponse(legacy)
		return nil
	}
	// Remove recognized object arrays before decoding the legacy fields.
	var detailed [2][]CancelReplaceFill
	for i, path := range cancelReplaceFillPaths {
		data, _, err := editCancelReplaceJSONField(input, path, func(raw json.RawMessage) (json.RawMessage, bool, error) {
			if err := json.Unmarshal(raw, &detailed[i]); err != nil || len(detailed[i]) == 0 {
				detailed[i] = nil
				return raw, false, nil
			}
			return nil, true, nil
		})
		if err != nil {
			return legacyErr
		}
		input = data
	}
	if detailed[0] == nil && detailed[1] == nil {
		return legacyErr
	}
	var decoded cancelReplaceResponseJSON
	if err := json.Unmarshal(input, &decoded); err != nil {
		return legacyErr
	}
	*r = cancelReplaceResponse(decoded)
	r.NewOrderFillDetails = detailed[0]
	r.PartialNewOrderFillDetails = detailed[1]
	return nil
}

func (r cancelReplaceResponse) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(cancelReplaceResponseJSON(r))
	if err != nil {
		return nil, err
	}
	for i, fills := range [2][]CancelReplaceFill{r.NewOrderFillDetails, r.PartialNewOrderFillDetails} {
		if fills == nil {
			continue
		}
		data, _, err = editCancelReplaceJSONField(data, cancelReplaceFillPaths[i], func(_ json.RawMessage) (json.RawMessage, bool, error) {
			encoded, err := json.Marshal(fills)
			return encoded, true, err
		})
		if err != nil {
			return nil, err
		}
	}
	return data, nil
}

// editCancelReplaceJSONField edits only the declared field. Raw JSON preserves
// integer precision on unrelated fields. A nil replacement deletes the field.
func editCancelReplaceJSONField(input json.RawMessage, path []string, edit func(json.RawMessage) (json.RawMessage, bool, error)) (json.RawMessage, bool, error) {
	if len(input) == 0 {
		return input, false, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(input, &obj); err != nil || obj == nil {
		return input, false, err
	}
	key := path[0]
	var result json.RawMessage
	var changed bool
	var err error
	if len(path) == 1 {
		result, changed, err = edit(obj[key])
	} else {
		result, changed, err = editCancelReplaceJSONField(obj[key], path[1:], edit)
	}
	if err != nil || !changed {
		return input, false, err
	}
	if result == nil {
		delete(obj, key)
	} else {
		obj[key] = result
	}
	encoded, err := json.Marshal(obj)
	return encoded, true, err
}
