// Package fix frames Binance Spot FIX 4.4 printable-ASCII messages.
// It does not implement sessions, message schemas, groups, or binary data.
// UTF-8 symbols outside printable ASCII are deliberately unsupported.
package fix

import (
	"bytes"
	"errors"
	"io"
	"strconv"
)

const (
	// MaxBodyLength is a local allocation limit in bytes, not an exchange limit.
	MaxBodyLength   = 1 << 20
	prefix          = "8=FIX.4.4\x019="
	soh             = '\x01'
	maxLengthDigits = 20 // decimal width of uint64 (FIX LENGTH)
)

var (
	errHeader   = errors.New("fix: invalid FIX 4.4 header")
	errLength   = errors.New("fix: invalid or oversized BodyLength")
	errField    = errors.New("fix: invalid body field or MsgType position")
	errChecksum = errors.New("fix: invalid CheckSum trailer")
)

// Field is an ordered body element. Tags are positive canonical decimals.
// Values are nonempty printable ASCII; '=' and '|' are ordinary value bytes.
type Field struct {
	Tag   uint32
	Value string
}

func valid(f Field, first bool) bool {
	if f.Tag == 0 || f.Tag == 8 || f.Tag == 9 || f.Tag == 10 || (f.Tag == 35) != first || len(f.Value) == 0 {
		return false
	}
	for i := 0; i < len(f.Value); i++ {
		if f.Value[i] < 0x20 || f.Value[i] > 0x7e {
			return false
		}
	}
	return true
}

func checksum(b []byte) byte {
	var sum byte
	for _, c := range b {
		sum += c
	}
	return sum
}

func trailer(sum byte) [7]byte {
	return [7]byte{'1', '0', '=', '0' + sum/100, '0' + sum/10%10, '0' + sum%10, soh}
}

// Encode frames fields starting with MsgType (35), preserving repetitions
// and order. It supplies tags 8, 9 (unpadded), and 10.
func Encode(fields []Field) ([]byte, error) {
	if len(fields) == 0 {
		return nil, errField
	}
	var scratch [10]byte
	size := 0
	for i, f := range fields {
		size += len(strconv.AppendUint(scratch[:0], uint64(f.Tag), 10)) + 2
		if len(f.Value) > MaxBodyLength-size {
			return nil, errLength
		}
		if !valid(f, i == 0) {
			return nil, errField
		}
		size += len(f.Value)
	}
	frame := make([]byte, 0, len(prefix)+maxLengthDigits+1+size+7)
	frame = append(frame, prefix...)
	frame = strconv.AppendInt(frame, int64(size), 10)
	frame = append(frame, soh)
	for _, f := range fields {
		frame = strconv.AppendUint(frame, uint64(f.Tag), 10)
		frame = append(frame, '=')
		frame = append(frame, f.Value...)
		frame = append(frame, soh)
	}
	end := trailer(checksum(frame))
	return append(frame, end[:]...), nil
}

// Decoder reads consecutive frames. All errors are terminal.
type Decoder struct {
	r   io.Reader
	err error
}

// NewDecoder does not read ahead. For high-throughput streams pass a buffered reader.
func NewDecoder(r io.Reader) *Decoder { return &Decoder{r: r} }

// Decode returns one ordered body including MsgType but excluding tags 8, 9,
// and 10. It returns io.EOF only between messages, and never resynchronizes.
func (d *Decoder) Decode() ([]Field, error) {
	if d.err != nil {
		return nil, d.err
	}
	fields, err := d.readFrame()
	d.err = err
	return fields, err
}

func (d *Decoder) readFull(b []byte) error {
	_, err := io.ReadFull(d.r, b)
	if err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (d *Decoder) readFrame() ([]Field, error) {
	var start [len(prefix)]byte
	if _, err := io.ReadFull(d.r, start[:]); err != nil {
		return nil, err
	}
	if string(start[:]) != prefix {
		return nil, errHeader
	}
	sum := checksum(start[:])
	n := 0
	var digit [1]byte
	for i := 0; ; i++ {
		if err := d.readFull(digit[:]); err != nil {
			return nil, err
		}
		c := digit[0]
		sum += c
		if c == soh {
			break
		}
		if i >= maxLengthDigits || c < '0' || c > '9' {
			return nil, errLength
		}
		n = n*10 + int(c-'0')
		if n > MaxBodyLength {
			return nil, errLength
		}
	}
	if n < 5 {
		return nil, errLength
	} // shortest body: 35=X<SOH>
	body := make([]byte, n)
	if err := d.readFull(body); err != nil {
		return nil, err
	}
	var end [7]byte
	if err := d.readFull(end[:]); err != nil {
		return nil, err
	}
	if end != trailer(sum+checksum(body)) {
		return nil, errChecksum
	}
	return parse(body)
}

func parse(body []byte) ([]Field, error) {
	count := bytes.Count(body, []byte{soh})
	if count > len(body)/4 { // even the smallest field requires four bytes
		return nil, errField
	}
	fields := make([]Field, 0, count)
	for len(body) > 0 {
		item, rest, ok := bytes.Cut(body, []byte{soh})
		if !ok {
			return nil, errField
		}
		tag, value, ok := bytes.Cut(item, []byte{'='})
		if !ok || len(tag) == 0 || tag[0] == '0' || len(tag) > 10 {
			return nil, errField
		}
		num, err := strconv.ParseUint(string(tag), 10, 32)
		if err != nil {
			return nil, errField
		}
		f := Field{Tag: uint32(num), Value: string(value)}
		if !valid(f, len(fields) == 0) {
			return nil, errField
		}
		fields = append(fields, f)
		body = rest
	}
	return fields, nil
}
