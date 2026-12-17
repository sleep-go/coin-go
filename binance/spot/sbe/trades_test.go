package sbe

import (
	"errors"
	"slices"
	"testing"
)

// Python struct.pack: header <HHHH, root <qqbb, group <HI, rows <qqqB.
// The two adjacent rows deliberately have no byte for isBestMatch.
const tradesFixture = "12001027010000006f8003b5541c06000c8003b5541c0600fefd1900020000000a000000000000003930000000000000a102000000000000010b000000000000003a3000000000000000000000000000000007e5b88155534454"

func TestDecodeTrades(t *testing.T) {
	b := fixture(t, tradesFixture)
	got, err := DecodeTrades(b)
	clear(b)
	want := []Trade{
		{ID: 10, Price: Decimal{12345, -2}, Qty: Decimal{673, -3}, IsBuyerMaker: true, IsBestMatch: true},
		{ID: 11, Price: Decimal{12346, -2}, Qty: Decimal{0, -3}, IsBestMatch: true},
	}
	if err != nil || got.Symbol != "币USDT" || got.EventTimeMicros != 1720000000000111 || got.TransactTimeMicros != 1720000000000012 || !slices.Equal(got.Trades, want) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestDecodeTradesRejectsMalformed(t *testing.T) {
	b := fixture(t, tradesFixture)
	reject := func(b []byte, want error) {
		t.Helper()
		got, err := DecodeTrades(b)
		if !errors.Is(err, want) || got.Trades != nil {
			t.Fatalf("got %+v, %v; want %v", got, err, want)
		}
	}
	for n := range len(b) {
		reject(b[:n], ErrMalformed)
	}
	reject(append(b, 0), ErrMalformed)
	for i, v := range map[int]byte{0: 19, 24: 128, 25: 128, 26: 26, 28: 3, 31: 128, 56: 2, 82: 255, 83: 255} {
		bad := slices.Clone(b)
		bad[i] = v
		reject(bad, ErrMalformed)
	}
	for _, i := range []int{8, 16, 32, 40, 48} {
		bad := slices.Clone(b)
		clear(bad[i : i+8])
		bad[i+7] = 128
		reject(bad, ErrMalformed)
	}
	reject(fixture(t, btc), ErrUnsupported)
	// Empty repeating groups are legal on the wire.
	empty := append(slices.Clone(b[:32]), b[82:]...)
	clear(empty[28:32])
	if got, err := DecodeTrades(empty); err != nil || len(got.Trades) != 0 {
		t.Fatalf("empty: %+v %v", got, err)
	}
}

func FuzzDecodeTrades(f *testing.F) {
	f.Add(fixture(f, tradesFixture))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = DecodeTrades(b) })
}
