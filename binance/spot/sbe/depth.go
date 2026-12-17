package sbe

import (
	"encoding/binary"
	"fmt"
	"math"
)

// DepthLevel is one price and its associated quantity.
type DepthLevel struct {
	Price, Qty Decimal
}

// DepthSnapshot is a partial order book snapshot. EventTimeMicros is Unix
// time in microseconds.
type DepthSnapshot struct {
	Symbol          string
	EventTimeMicros int64
	BookUpdateID    int64
	Bids, Asks      []DepthLevel
}

// DepthDiff is an incremental update. EventTimeMicros is Unix time in
// microseconds. Zero quantities are preserved; synchronization is the caller's
// responsibility.
type DepthDiff struct {
	Symbol                              string
	EventTimeMicros                     int64
	FirstBookUpdateID, LastBookUpdateID int64
	Bids, Asks                          []DepthLevel
}

// DecodeDepthSnapshot decodes exactly one <symbol>@depth20 binary payload
// without WebSocket framing. The caller may reuse the buffer after return.
func DecodeDepthSnapshot(payload []byte) (DepthSnapshot, error) {
	const root = 18
	body, err := payloadBody(payload, 10002, root)
	if err != nil {
		return DepthSnapshot{}, err
	}
	event, id := wireInt64(body), wireInt64(body[8:])
	if event == math.MinInt64 || id == math.MinInt64 {
		return DepthSnapshot{}, fmt.Errorf("%w: null depth snapshot field", ErrMalformed)
	}
	bids, asks, symbol, err := readDepth(body[root:], int8(body[16]), int8(body[17]))
	if err != nil {
		return DepthSnapshot{}, err
	}
	return DepthSnapshot{Symbol: symbol, EventTimeMicros: event, BookUpdateID: id, Bids: bids, Asks: asks}, nil
}

// DecodeDepthDiff decodes exactly one <symbol>@depth binary payload without
// WebSocket framing. The caller may reuse the buffer after return.
func DecodeDepthDiff(payload []byte) (DepthDiff, error) {
	const root = 26
	body, err := payloadBody(payload, 10003, root)
	if err != nil {
		return DepthDiff{}, err
	}
	event, first, last := wireInt64(body), wireInt64(body[8:]), wireInt64(body[16:])
	if event == math.MinInt64 || first == math.MinInt64 || last == math.MinInt64 {
		return DepthDiff{}, fmt.Errorf("%w: null depth diff field", ErrMalformed)
	}
	bids, asks, symbol, err := readDepth(body[root:], int8(body[24]), int8(body[25]))
	if err != nil {
		return DepthDiff{}, err
	}
	return DepthDiff{Symbol: symbol, EventTimeMicros: event, FirstBookUpdateID: first, LastBookUpdateID: last, Bids: bids, Asks: asks}, nil
}

const depthEntry = 16
const depthGroup = 4

func readDepth(body []byte, priceExp, qtyExp int8) (bids, asks []DepthLevel, symbol string, err error) {
	if priceExp == math.MinInt8 || qtyExp == math.MinInt8 {
		return nil, nil, "", fmt.Errorf("%w: null depth exponent", ErrMalformed)
	}
	// Validate both groups and the exact tail before allocating result slices.
	bidBytes, tail, err := splitDepthGroup(body, depthGroup+2)
	if err != nil {
		return nil, nil, "", err
	}
	askBytes, tail, err := splitDepthGroup(tail, 2)
	if err != nil {
		return nil, nil, "", err
	}
	symbol, err = readSymbol(tail)
	if err != nil {
		return nil, nil, "", err
	}
	bids, err = decodeDepthLevels(bidBytes, priceExp, qtyExp)
	if err != nil {
		return nil, nil, "", err
	}
	asks, err = decodeDepthLevels(askBytes, priceExp, qtyExp)
	if err != nil {
		return nil, nil, "", err
	}
	return bids, asks, symbol, nil
}

func splitDepthGroup(body []byte, minTail int) ([]byte, []byte, error) {
	le := binary.LittleEndian
	if len(body) < depthGroup+minTail || le.Uint16(body) != depthEntry {
		return nil, nil, fmt.Errorf("%w: invalid depth group dimensions", ErrMalformed)
	}
	count := le.Uint16(body[2:])
	// As with blockLength, the default uint16 null encoding is not legal
	// as a required count.
	if count == math.MaxUint16 || int(count) > (len(body)-depthGroup-minTail)/depthEntry {
		return nil, nil, fmt.Errorf("%w: invalid depth count", ErrMalformed)
	}
	end := depthGroup + int(count)*depthEntry
	return body[depthGroup:end], body[end:], nil
}

func decodeDepthLevels(rows []byte, priceExp, qtyExp int8) ([]DepthLevel, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	levels := make([]DepthLevel, len(rows)/depthEntry)
	for i := range levels {
		row := rows[i*depthEntry:]
		price, qty := wireInt64(row), wireInt64(row[8:])
		if price == math.MinInt64 || qty == math.MinInt64 {
			return nil, fmt.Errorf("%w: null depth level %d", ErrMalformed, i)
		}
		levels[i] = DepthLevel{Decimal{price, priceExp}, Decimal{qty, qtyExp}}
	}
	return levels, nil
}
