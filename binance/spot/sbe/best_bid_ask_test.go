package sbe

import (
	"encoding/hex"
	"errors"
	"strings"
	"testing"
)

// Independent synthetic fixtures, packed outside Go with Python:
// struct.pack('<HHHHqqbbqqqqB', 50,10001,1,0, timestamp,updateID,
// priceExp,qtyExp,bid,bidQty,ask,askQty,len(symbolBytes)) + symbolBytes
const btc = "3200112701000000351caaceb84006000100000000002000fefa076dab000000000040e2010000000000086dab0000000000001bb700000000000742544355534454"
const unicodeSymbol = "32001127010000004020b826fc5a06002f0100000000000001f8170000000000000009000000000000001800000000000000000000000000000007e5b88155534454"

func fixture(t testing.TB, data string) []byte {
	t.Helper()
	b, err := hex.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDecodeBestBidAsk(t *testing.T) {
	for _, tc := range []struct {
		data string
		want BestBidAsk
	}{
		{btc, BestBidAsk{
			EventTimeMicros: 1760012345678901, BookUpdateID: 9007199254740993, Symbol: "BTCUSDT",
			BidPrice: Decimal{11234567, -2}, BidQty: Decimal{123456, -6},
			AskPrice: Decimal{11234568, -2}, AskQty: Decimal{12000000, -6},
		}},
		{unicodeSymbol, BestBidAsk{
			EventTimeMicros: 1788888888123456, BookUpdateID: 303, Symbol: "币USDT",
			BidPrice: Decimal{23, 1}, BidQty: Decimal{9, -8},
			AskPrice: Decimal{24, 1}, AskQty: Decimal{0, -8},
		}},
	} {
		b := fixture(t, tc.data)
		got, err := DecodeBestBidAsk(b)
		clear(b)
		if err != nil || got != tc.want {
			t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
		}
	}
}

func TestDecodeBestBidAskInvalid(t *testing.T) {
	reject := func(b []byte, want error) {
		t.Helper()
		if got, err := DecodeBestBidAsk(b); !errors.Is(err, want) || got != (BestBidAsk{}) {
			t.Fatalf("%x: got %+v, %v; want %v", b, got, err, want)
		}
	}
	b := fixture(t, btc)
	for n := range len(b) {
		reject(b[:n], ErrMalformed)
	}
	reject(append(b, 0), ErrMalformed)
	for _, i := range []int{2, 4, 6} {
		bad := fixture(t, btc)
		bad[i] ^= 1
		reject(bad, ErrUnsupported)
	}
	for _, i := range []int{0, 58, 59} {
		bad := fixture(t, btc)
		bad[i] = 255
		reject(bad, ErrMalformed)
	}
	// varString8 uses a byte count; 255 is the reserved null length.
	for n := 254; n <= 255; n++ {
		frame := append(b[:58:58], byte(n))
		frame = append(frame, strings.Repeat("X", n)...)
		if n == 255 {
			reject(frame, ErrMalformed)
			continue
		}
		if got, err := DecodeBestBidAsk(frame); err != nil || len(got.Symbol) != n {
			t.Fatalf("maximum symbol: %+v, %v", got, err)
		}
	}
	b[58] = 0
	reject(b[:59], ErrMalformed)
	for _, i := range []int{8, 16, 24, 25, 26, 34, 42, 50} {
		bad := fixture(t, btc)
		size := 8
		if i == 24 || i == 25 {
			size = 1
		}
		clear(bad[i : i+size])
		bad[i+size-1] = 128 // signed SBE null sentinel
		reject(bad, ErrMalformed)
	}
}

func TestDecimalString(t *testing.T) {
	for d, want := range map[Decimal]string{
		{123456, -6}:              "0.123456",
		{11234567, -2}:            "112345.67",
		{12000000, -6}:            "12.000000",
		{0, 1}:                    "0",
		{23, 1}:                   "230",
		{-9, -8}:                  "-0.00000009",
		{-9223372036854775808, 0}: "-9223372036854775808",
	} {
		if got := d.String(); got != want {
			t.Errorf("%#v: got %s, want %s", d, got, want)
		}
	}
}

func FuzzDecodeBestBidAsk(f *testing.F) {
	f.Add(fixture(f, btc))
	f.Add(fixture(f, unicodeSymbol))
	f.Fuzz(func(t *testing.T, b []byte) {
		got, err := DecodeBestBidAsk(b)
		if err == nil && (got.Symbol == "" || len(b) != 59+len(got.Symbol)) {
			t.Fatal("invalid symbol length")
		}
	})
}
