package fix_test

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/sleep-go/coin-go/binance/spot/fix"
)

// Server response from https://github.com/binance/binance-spot-api-docs/blob/bbc11e79619c2f8e864e20f03222d67992ebcce2/fix-api.md
// Only the documentation's SOH placeholder is changed.
var golden = strings.ReplaceAll("8=FIX.4.4|9=113|35=A|34=1|49=SPOT|52=20240612-08:52:21.636837|56=5JQmUOsm|98=0|108=30|25037=4392a152-3481-4499-921a-6d42c50702e2|10=051|", "|", "\x01")

func TestServerFixture(t *testing.T) {
	want := []fix.Field{
		{Tag: 35, Value: "A"}, {Tag: 34, Value: "1"}, {Tag: 49, Value: "SPOT"},
		{Tag: 52, Value: "20240612-08:52:21.636837"}, {Tag: 56, Value: "5JQmUOsm"},
		{Tag: 98, Value: "0"}, {Tag: 108, Value: "30"}, {Tag: 25037, Value: "4392a152-3481-4499-921a-6d42c50702e2"},
	}
	if b, err := fix.Encode(want); err != nil || string(b) != golden {
		t.Fatalf("%q %v", b, err)
	}
	for _, r := range []io.Reader{strings.NewReader(golden + golden), iotest.OneByteReader(strings.NewReader(golden + golden))} {
		d := fix.NewDecoder(r)
		for range 2 {
			if got, err := d.Decode(); err != nil || !slices.Equal(got, want) {
				t.Fatalf("%v %v", got, err)
			}
		}
		if _, err := d.Decode(); err != io.EOF {
			t.Fatal(err)
		}
	}
}

func TestTruncation(t *testing.T) {
	for n := 1; n < len(golden); n++ {
		if _, err := fix.NewDecoder(strings.NewReader(golden[:n])).Decode(); err != io.ErrUnexpectedEOF {
			t.Fatalf("prefix %d: %v", n, err)
		}
	}
}

// Recalculate framing so field failures cannot hide behind checksum errors.
func wrap(body string) string {
	s := fmt.Sprintf("8=FIX.4.4\x019=%d\x01%s", len(body), body)
	sum := 0
	for _, b := range []byte(s) {
		sum += int(b)
	}
	return s + fmt.Sprintf("10=%03d\x01", sum%256)
}

func TestMalformed(t *testing.T) {
	reject(t, wrap("35=AB")) // valid checksum, missing final body delimiter
	reject(t, "8=FIX.4.4\x019="+strings.Repeat("0", 21)+golden[12:])
	reject(t, strings.Replace(golden, "051", "51", 1))
	for _, body := range []string{"34=A", "35=", "35=A\x0135=B", "35=A\x018=B", "35=A\x019=B", "35=A\x0110=B", "35=A\x0101=B", "35=A\x010=B", "35=A\x01+1=B", "35=A\x014294967296=B", "35=A\x01bad", "35=A\x01", "35=A\n", "35=中", "35=\x7f", "35=A\x01X=Y"} {
		reject(t, wrap(body+"\x01"))
	}
	for _, pair := range [][2]string{{"4.4", "4.2"}, {"\x01", "|"}, {"113", "114"}, {"113", "112"}, {"113", "-13"}, {"113", "0113"}, {"113", "0"}, {"113", "999999999999999999999"}, {"051", "052"}, {"051", " 51"}, {"051", "256"}, {"10=", "11="}, {"SPOT", "SPOT!"}, {"SPOT", "SPOT" + "\n"}} {
		reject(t, strings.Replace(golden, pair[0], pair[1], 1))
	}
	reject(t, golden[:len(golden)-1]+"|")
}
func reject(t *testing.T, s string) {
	t.Helper()
	r := strings.NewReader(s + golden)
	d := fix.NewDecoder(r)
	if got, err := d.Decode(); err == nil || err == io.EOF || got != nil {
		t.Fatalf("accepted %q", s)
	}
	left := r.Len()
	if _, err := d.Decode(); err == nil || left != r.Len() {
		t.Fatal("resynchronized after corruption")
	}
}

func TestEncodeRejectsInvalid(t *testing.T) {
	first := fix.Field{Tag: 35, Value: "X"}
	for _, fields := range [][]fix.Field{nil, {{Tag: 34, Value: "A"}}, {first, first}} {
		if _, err := fix.Encode(fields); err == nil {
			t.Fatal(fields)
		}
	}
	for _, f := range []fix.Field{{Tag: 0, Value: "A"}, {Tag: 8, Value: "A"}, {Tag: 9, Value: "A"}, {Tag: 10, Value: "A"}, {Tag: 55}, {Tag: 55, Value: "A\x01B"}, {Tag: 55, Value: "\t"}, {Tag: 55, Value: "é"}} {
		if _, err := fix.Encode([]fix.Field{first, f}); err == nil {
			t.Fatal(f)
		}
	}
}
func TestRepeatedAndBounds(t *testing.T) {
	fields := []fix.Field{{Tag: 35, Value: "X"}, {Tag: 55, Value: "A=B|C"}, {Tag: 55, Value: "Z"}}
	b, err := fix.Encode(fields)
	if err != nil || string(b) != wrap("35=X\x0155=A=B|C\x0155=Z\x01") {
		t.Fatal(err)
	}
	if got, err := fix.NewDecoder(bytes.NewReader(b)).Decode(); err != nil || !slices.Equal(got, fields) {
		t.Fatal(got, err)
	}
	fields = fields[:1]
	fields[0].Value = strings.Repeat("X", fix.MaxBodyLength-4)
	b, err = fix.Encode(fields)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fix.NewDecoder(bytes.NewReader(b)).Decode(); err != nil {
		t.Fatal(err)
	}
	fields[0].Value += "X"
	if _, err := fix.Encode(fields); err == nil {
		t.Fatal("oversize")
	}
	r := strings.NewReader(fmt.Sprintf("8=FIX.4.4\x019=%d\x01body", fix.MaxBodyLength+1))
	if _, err := fix.NewDecoder(r).Decode(); err == nil || r.Len() < 4 {
		t.Fatal("read oversized body")
	}
}

// News fixture from the same revision; the length is zero-padded on the wire.
func TestNews(t *testing.T) {
	s := strings.ReplaceAll("8=FIX.4.4|9=0000113|35=B|49=SPOT|56=OE|34=4|52=20240924-21:07:35.773537|148=Your connection is about to be closed. Please reconnect.|10=165|", "|", "\x01")
	got, err := fix.NewDecoder(strings.NewReader(s)).Decode()
	if err != nil || len(got) != 6 || got[0].Value != "B" || got[5].Tag != 148 {
		t.Fatal(got, err)
	}
}
