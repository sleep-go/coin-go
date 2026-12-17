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

// PriceLevel preserves decimal precision. Zero quantity represents removal in a diff.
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

// DiffDepth delivers order book diffs. Callers must synchronize against their
// own REST snapshot and recover from gaps using the update IDs.
func (c Client) DiffDepth(ctx context.Context, symbol string, speed DepthSpeed, handle func(Depth) error) error {
	suffix, err := speed.suffix()
	if err != nil {
		return err
	}
	return symbolStream(ctx, c, "public", symbol, "depth"+suffix, handle)
}

// PartialDepth delivers top 5, 10 or 20 levels.
func (c Client) PartialDepth(ctx context.Context, symbol string, levels int, speed DepthSpeed, handle func(Depth) error) error {
	if levels != 5 && levels != 10 && levels != 20 {
		return fmt.Errorf("binance futures: partial depth levels must be 5, 10 or 20")
	}
	suffix, err := speed.suffix()
	if err != nil {
		return err
	}
	return symbolStream(ctx, c, "public", symbol, "depth"+strconv.Itoa(levels)+suffix, handle)
}

// RPIDepth delivers the separate RPI book diff stream at its documented 500 ms cadence.
func (c Client) RPIDepth(ctx context.Context, symbol string, handle func(Depth) error) error {
	return symbolStream(ctx, c, "public", symbol, "rpiDepth@500ms", handle)
}
