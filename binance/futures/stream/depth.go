package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
)

// DepthSpeed controls depth push frequency. The zero value uses Binance's default.
type DepthSpeed string

const (
	Depth100ms DepthSpeed = "100ms"
	Depth250ms DepthSpeed = "250ms"
	Depth500ms DepthSpeed = "500ms"
)

func (s DepthSpeed) suffix() (string, error) {
	switch s {
	case "":
		return "", nil
	case Depth100ms, Depth250ms, Depth500ms:
		return "@" + string(s), nil
	default:
		return "", fmt.Errorf("binance futures: invalid depth update speed %q", s)
	}
}

// PriceLevel preserves decimal precision. PartialDepth may leave Quantity
// empty for documented price-only rows; this is distinct from an explicit "0".
type PriceLevel struct{ Price, Quantity string }

func (p *PriceLevel) UnmarshalJSON(b []byte) error {
	var vals []string
	if err := json.Unmarshal(b, &vals); err != nil {
		return err
	}
	if len(vals) != 2 {
		return fmt.Errorf("binance futures: price level must contain price and quantity")
	}
	*p = PriceLevel{Price: vals[0], Quantity: vals[1]}
	return nil
}

// Depth is a partial snapshot or diff, depending on the subscribed stream.
type Depth struct {
	Event                 string       `json:"e"`
	EventTime             int64        `json:"E"`
	TransactionTime       int64        `json:"T"`
	Symbol                string       `json:"s"`
	FirstUpdateID         int64        `json:"U"`
	FinalUpdateID         int64        `json:"u"`
	PreviousFinalUpdateID int64        `json:"pu"`
	Bids                  []PriceLevel `json:"b"`
	Asks                  []PriceLevel `json:"a"`
	Pair                  string       `json:"ps"`
	SymbolType            int          `json:"st"`
}

// partialDepth tolerates the price-only rows in the official USD-M partial
// depth example, without relaxing the two-element tuple used by diff and RPI.
type partialDepth Depth

type partialPriceLevels []PriceLevel

func (levels *partialPriceLevels) UnmarshalJSON(b []byte) error {
	var rows [][]string
	if err := json.Unmarshal(b, &rows); err != nil {
		return err
	}
	if rows == nil {
		*levels = nil
		return nil
	}
	parsed := make(partialPriceLevels, len(rows))
	for i, row := range rows {
		switch len(row) {
		case 1:
			parsed[i] = PriceLevel{Price: row[0]}
		case 2:
			parsed[i] = PriceLevel{Price: row[0], Quantity: row[1]}
		default:
			return fmt.Errorf("binance futures: partial depth level must contain price and optionally quantity")
		}
	}
	*levels = parsed
	return nil
}

func (d *partialDepth) UnmarshalJSON(b []byte) error {
	type depthFields Depth
	var event Depth
	wire := struct {
		*depthFields
		Bids partialPriceLevels `json:"b"`
		Asks partialPriceLevels `json:"a"`
	}{depthFields: (*depthFields)(&event)}
	if err := json.Unmarshal(b, &wire); err != nil {
		return err
	}
	event.Bids, event.Asks = wire.Bids, wire.Asks
	*d = partialDepth(event)
	return nil
}

// DiffDepth delivers order book diffs. Callers must synchronize against their
// own REST snapshot and recover from gaps using the update IDs.
func (c Client) DiffDepth(ctx context.Context, symbol string, speed DepthSpeed, handle func(Depth) error) error {
	suffix, err := speed.suffix()
	if err != nil {
		return err
	}
	return symbolStream(ctx, c, "public", symbol, "depth"+suffix, handle)
}

// PartialDepth delivers top 5, 10 or 20 levels. A price-only row in the
// documented response shape leaves its quantity empty.
func (c Client) PartialDepth(ctx context.Context, symbol string, levels int, speed DepthSpeed, handle func(Depth) error) error {
	if levels != 5 && levels != 10 && levels != 20 {
		return fmt.Errorf("binance futures: partial depth levels must be 5, 10 or 20")
	}
	suffix, err := speed.suffix()
	if err != nil {
		return err
	}
	if handle == nil {
		return fmt.Errorf("binance futures: nil stream handler")
	}
	return symbolStream(ctx, c, "public", symbol, "depth"+strconv.Itoa(levels)+suffix, func(event partialDepth) error {
		return handle(Depth(event))
	})
}

// RPIDepth delivers the separate RPI book diff stream at its documented 500 ms cadence.
func (c Client) RPIDepth(ctx context.Context, symbol string, handle func(Depth) error) error {
	return symbolStream(ctx, c, "public", symbol, "rpiDepth@500ms", handle)
}
