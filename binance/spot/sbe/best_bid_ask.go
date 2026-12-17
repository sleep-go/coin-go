// Package sbe streams and decodes Binance Spot market stream payloads.
// Trades, Best Bid/Ask, Depth Snapshot and Depth Diff are supported (schema 1, version 0).
// Dial supports fixed WebSocket subscriptions; the four binary decoders also work offline.
//
// Sources:
// https://github.com/binance/binance-spot-api-docs/blob/bbc11e79619c2f8e864e20f03222d67992ebcce2/sbe-market-data-streams.md
// https://github.com/binance/binance-spot-api-docs/blob/bbc11e79619c2f8e864e20f03222d67992ebcce2/sbe/schemas/stream_1_0.xml
// XML SHA-256: 6ea328467e144311b1f1efff38e9fe613829997f041dd02a3b7077885d10a1f7
package sbe

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	// ErrMalformed indicates an invalid frame for the selected schema.
	ErrMalformed = errors.New("spot sbe: malformed payload")
	// ErrUnsupported indicates a different schema, version or template.
	ErrUnsupported = errors.New("spot sbe: unsupported message")
)

// Decimal represents Mantissa × 10^Exponent without rounding.
type Decimal struct {
	Mantissa int64
	Exponent int8
}

// String formats the decimal without scientific notation, retaining fractional zeros.
func (d Decimal) String() string {
	s := strconv.FormatInt(d.Mantissa, 10)
	if d.Exponent >= 0 {
		if d.Mantissa == 0 {
			return "0"
		}
		return s + strings.Repeat("0", int(d.Exponent))
	}
	sign := ""
	if d.Mantissa < 0 {
		sign, s = "-", s[1:]
	}
	point := len(s) + int(d.Exponent)
	if point <= 0 {
		return sign + "0." + strings.Repeat("0", -point) + s
	}
	return sign + s[:point] + "." + s[point:]
}

// BestBidAsk is a top-of-book update. EventTimeMicros is Unix time in
// microseconds. The stream may skip intermediate updates under load.
type BestBidAsk struct {
	Symbol           string
	EventTimeMicros  int64
	BookUpdateID     int64
	BidPrice, BidQty Decimal
	AskPrice, AskQty Decimal
}

// DecodeBestBidAsk decodes exactly one <symbol>@bestBidAsk binary payload,
// without WebSocket framing. The caller may reuse the buffer after return.
func DecodeBestBidAsk(payload []byte) (BestBidAsk, error) {
	const blockSize = 50
	body, err := payloadBody(payload, 10001, blockSize)
	if err != nil {
		return BestBidAsk{}, err
	}
	symbol, err := readSymbol(body[blockSize:])
	if err != nil {
		return BestBidAsk{}, err
	}

	// The fixed block is packed: the first mantissa starts immediately after
	// the two single-byte exponents, without alignment padding.
	read := func(offset int) int64 { return wireInt64(body[offset:]) }
	event, id := read(0), read(8)
	priceExp, qtyExp := int8(body[16]), int8(body[17])
	bid, bidQty, ask, askQty := read(18), read(26), read(34), read(42)
	// All fields are required. SBE reserves the minimum signed value for null.
	if priceExp == math.MinInt8 || qtyExp == math.MinInt8 ||
		event == math.MinInt64 || id == math.MinInt64 ||
		bid == math.MinInt64 || ask == math.MinInt64 ||
		bidQty == math.MinInt64 || askQty == math.MinInt64 {
		return BestBidAsk{}, fmt.Errorf("%w: null required field", ErrMalformed)
	}
	return BestBidAsk{
		Symbol: string(symbol), EventTimeMicros: event, BookUpdateID: id,
		BidPrice: Decimal{bid, priceExp}, BidQty: Decimal{bidQty, qtyExp},
		AskPrice: Decimal{ask, priceExp}, AskQty: Decimal{askQty, qtyExp},
	}, nil
}

func payloadBody(payload []byte, wantTemplate, wantBlock uint16) ([]byte, error) {
	const headerSize = 8
	if len(payload) < headerSize {
		return nil, fmt.Errorf("%w: short header", ErrMalformed)
	}
	le := binary.LittleEndian
	block, template, schema, version := le.Uint16(payload), le.Uint16(payload[2:]), le.Uint16(payload[4:]), le.Uint16(payload[6:])
	if schema != 1 || version != 0 || template != wantTemplate {
		return nil, fmt.Errorf("%w: schema %d version %d template %d", ErrUnsupported, schema, version, template)
	}
	body := payload[headerSize:]
	if block != wantBlock || len(body) < int(wantBlock) {
		return nil, fmt.Errorf("%w: invalid block length", ErrMalformed)
	}
	return body, nil
}

func readSymbol(tail []byte) (string, error) {
	if len(tail) < 2 || tail[0] == 0xff || len(tail)-1 != int(tail[0]) || !utf8.Valid(tail[1:]) {
		return "", fmt.Errorf("%w: invalid symbol", ErrMalformed)
	}
	return string(tail[1:]), nil
}
func wireInt64(b []byte) int64 { return int64(binary.LittleEndian.Uint64(b)) }
