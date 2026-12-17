package sbe

import (
	"errors"
	"slices"
	"testing"
)

// Independent Python struct.pack: header <HHHH, roots <qqbb and <qqqbb,
// side dimensions <HH, entries <qq; followed by byte length and UTF-8 bytes.
const snapshotFixture = "12001227010000006f8003b5541c06002800000000000000fefd10000200e803000000000000c800000000000000e703000000000000960000000000000010000100e903000000000000fa000000000000000745544855534454"
const diffFixture = "1a00132701000000048103b5541c060029000000000000002c0000000000000001fe10000000100001006500000000000000000000000000000006e5b881455448"

func TestDecodeDepth(t *testing.T) {
	b := fixture(t, snapshotFixture)
	snapshot, err := DecodeDepthSnapshot(b)
	clear(b)
	if err != nil || snapshot.Symbol != "ETHUSDT" || snapshot.EventTimeMicros != 1720000000000111 || snapshot.BookUpdateID != 40 ||
		!slices.Equal(snapshot.Bids, []DepthLevel{{Decimal{1000, -2}, Decimal{200, -3}}, {Decimal{999, -2}, Decimal{150, -3}}}) ||
		!slices.Equal(snapshot.Asks, []DepthLevel{{Decimal{1001, -2}, Decimal{250, -3}}}) {
		t.Fatalf("snapshot: %+v, %v", snapshot, err)
	}
	b = fixture(t, diffFixture)
	diff, err := DecodeDepthDiff(b)
	clear(b)
	if err != nil || diff.Symbol != "币ETH" || diff.EventTimeMicros != 1720000000000260 || diff.FirstBookUpdateID != 41 || diff.LastBookUpdateID != 44 ||
		len(diff.Bids) != 0 || !slices.Equal(diff.Asks, []DepthLevel{{Decimal{101, 1}, Decimal{0, -2}}}) {
		t.Fatalf("diff: %+v, %v", diff, err)
	}
}

func TestDepthInvalid(t *testing.T) {
	for _, tc := range []struct {
		data, other string
		decode      func([]byte) error
		flip        map[int]byte
		nulls       []int
	}{
		{snapshotFixture, diffFixture, func(b []byte) error { _, err := DecodeDepthSnapshot(b); return err }, map[int]byte{0: 26, 24: 128, 25: 128, 26: 15, 28: 255, 29: 255, 62: 17, 64: 2, 82: 255, 83: 255}, []int{8, 16, 30, 38, 66, 74}},
		{diffFixture, snapshotFixture, func(b []byte) error { _, err := DecodeDepthDiff(b); return err }, map[int]byte{0: 18, 32: 128, 33: 128, 34: 15, 36: 255, 38: 17, 40: 2, 58: 255, 59: 255}, []int{8, 16, 24, 42, 50}},
	} {
		reject := func(b []byte, want error) {
			t.Helper()
			if err := tc.decode(b); !errors.Is(err, want) {
				t.Fatalf("%x: got %v, want %v", b, err, want)
			}
		}
		b := fixture(t, tc.data)
		for n := range len(b) {
			reject(b[:n], ErrMalformed)
		}
		reject(append(b, 0), ErrMalformed)
		for i, v := range tc.flip {
			bad := slices.Clone(b)
			bad[i] = v
			reject(bad, ErrMalformed)
		}
		for _, i := range tc.nulls {
			bad := slices.Clone(b)
			clear(bad[i : i+8])
			bad[i+7] = 128
			reject(bad, ErrMalformed)
		}
		reject(fixture(t, tc.other), ErrUnsupported)
	}
	b := fixture(t, diffFixture)
	empty := append(slices.Clone(b[:42]), b[58:]...)
	clear(empty[40:42])
	if got, err := DecodeDepthDiff(empty); err != nil || len(got.Bids)+len(got.Asks) != 0 {
		t.Fatalf("empty: %+v %v", got, err)
	}
}

func FuzzDecodeDepth(f *testing.F) {
	f.Add(fixture(f, snapshotFixture))
	f.Add(fixture(f, diffFixture))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = DecodeDepthSnapshot(b); _, _ = DecodeDepthDiff(b) })
}
