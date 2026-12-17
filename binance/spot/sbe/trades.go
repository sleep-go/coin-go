package sbe

import (
	"encoding/binary"
	"fmt"
	"math"
)

// Trade is one trade entry from a TradesStreamEvent.
type Trade struct {
	ID           int64
	Price, Qty   Decimal
	IsBuyerMaker bool
	IsBestMatch  bool // constant true in schema 1, version 0
}

// Trades is a batch of trades for one symbol. Times are Unix microseconds.
type Trades struct {
	Symbol             string
	EventTimeMicros    int64
	TransactTimeMicros int64
	Trades             []Trade
}

// DecodeTrades decodes exactly one <symbol>@trade binary payload without
// WebSocket framing. The caller may reuse the buffer after return.
func DecodeTrades(payload []byte) (Trades, error) {
	const root, group, entry = 18, 6, 25
	body, err := payloadBody(payload, 10000, root)
	if err != nil {
		return Trades{}, err
	}
	event, transact := wireInt64(body), wireInt64(body[8:])
	priceExp, qtyExp := int8(body[16]), int8(body[17])
	if event == math.MinInt64 || transact == math.MinInt64 || priceExp == math.MinInt8 || qtyExp == math.MinInt8 {
		return Trades{}, fmt.Errorf("%w: null trade root field", ErrMalformed)
	}
	g := body[root:]
	le := binary.LittleEndian
	if len(g) < group+2 || le.Uint16(g) != entry {
		return Trades{}, fmt.Errorf("%w: invalid trade group dimensions", ErrMalformed)
	}
	count := le.Uint32(g[2:])
	if count > math.MaxInt32 || uint64(count) > uint64((len(g)-group-2)/entry) {
		return Trades{}, fmt.Errorf("%w: invalid trade count", ErrMalformed)
	}
	entries := g[group : group+int(count)*entry]
	symbol, err := readSymbol(g[group+len(entries):])
	if err != nil {
		return Trades{}, err
	}
	var trades []Trade
	if count != 0 {
		trades = make([]Trade, int(count))
	}
	for i := range trades {
		row := entries[i*entry:]
		id, price, qty := wireInt64(row), wireInt64(row[8:]), wireInt64(row[16:])
		maker := row[24]
		if maker > 1 || id == math.MinInt64 || price == math.MinInt64 || qty == math.MinInt64 {
			return Trades{}, fmt.Errorf("%w: invalid trade entry %d", ErrMalformed, i)
		}
		trades[i] = Trade{ID: id, Price: Decimal{price, priceExp}, Qty: Decimal{qty, qtyExp}, IsBuyerMaker: maker == 1, IsBestMatch: true}
	}
	return Trades{Symbol: symbol, EventTimeMicros: event, TransactTimeMicros: transact, Trades: trades}, nil
}
