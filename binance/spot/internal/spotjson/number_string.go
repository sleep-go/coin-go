// Package spotjson handles Spot response decoding while preserving legacy SDK types.
package spotjson

import "encoding/json"

// NumberString accepts a JSON number or the legacy string form without
// converting through a floating-point representation.
type NumberString string

func (s *NumberString) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*s = NumberString(text)
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	*s = NumberString(number)
	return nil
}
