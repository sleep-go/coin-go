package derivrest

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Candle decodes a Binance 12-column candle without converting prices to floats.
// In COIN-M the second volume is in base units. In Options it is quote volume.
type Candle struct {
	OpenTime                                        int64
	Open, High, Low, Close                          string
	Volume                                          string
	CloseTime                                       int64
	SecondaryVolume                                 string
	TradeCount                                      int64
	TakerBuyVolume, TakerBuySecondaryVolume, Ignore string
}

func (c *Candle) UnmarshalJSON(b []byte) error {
	var row []json.RawMessage
	if err := json.Unmarshal(b, &row); err != nil {
		return err
	}
	var v Candle
	fields := []any{&v.OpenTime, &v.Open, &v.High, &v.Low, &v.Close, &v.Volume, &v.CloseTime, &v.SecondaryVolume, &v.TradeCount, &v.TakerBuyVolume, &v.TakerBuySecondaryVolume, &v.Ignore}
	if len(row) != len(fields) {
		return fmt.Errorf("binance: candle has %d columns, want %d", len(row), len(fields))
	}
	for i, f := range fields {
		if bytes.Equal(row[i], []byte("null")) {
			return fmt.Errorf("binance: null candle column %d", i)
		}
		if err := json.Unmarshal(row[i], f); err != nil {
			return fmt.Errorf("binance: candle column %d: %w", i, err)
		}
	}
	*c = v
	return nil
}
