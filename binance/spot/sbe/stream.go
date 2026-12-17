package sbe

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

const maxMessage = 4 << 20

// Event has exactly one populated field. Control contains other JSON text
// messages from the peer, not market data; treat them as untrusted input.
type Event struct {
	Trades        *Trades
	BestBidAsk    *BestBidAsk
	DepthSnapshot *DepthSnapshot
	DepthDiff     *DepthDiff
	Shutdown      *ServerShutdown
	Control       json.RawMessage
}

// ServerShutdown preserves event (E) and scheduled shutdown (T) as sent.
// Establish a replacement connection promptly.
type ServerShutdown struct {
	E int64 `json:"E"`
	T int64 `json:"T"`
}

// Conn owns a fixed subscription. Use Dial, and call Close when finished.
type Conn struct {
	ws      *websocket.Conn
	ctx     context.Context
	streams map[string]bool
	stop    func() bool
	closed  atomic.Bool
	readMu  sync.Mutex
}

// Dial opens a verified TLS connection to the Spot SBE endpoint. Supply only
// the API key identifier for an Ed25519 key, never its private key.
// Pass 1–1024 distinct streams: <symbol>@trade, @bestBidAsk, @depth or @depth20.
// Only the symbol is lowercased. ctx governs both setup and the connection lifetime.
// There is no automatic retry, renewal (24h limit), or order book maintenance.
func Dial(ctx context.Context, apiKey string, streams ...string) (*Conn, error) {
	return dial(ctx, "wss://stream-sbe.binance.com", nil, apiKey, streams...)
}

func streamPath(streams []string) (string, error) {
	invalid := errors.New("spot sbe: invalid or duplicate stream")
	if len(streams) == 0 || len(streams) > 1024 {
		return "", invalid
	}
	seen := make(map[string]bool, len(streams))
	names := make([]string, 0, len(streams))
	for _, stream := range streams {
		symbol, kind, _ := strings.Cut(stream, "@")
		switch kind {
		case "trade", "bestBidAsk", "depth", "depth20":
		default:
			return "", invalid
		}
		if len(symbol) == 0 || len(symbol) > 254 {
			return "", invalid
		}
		for _, r := range symbol {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return "", invalid
			}
		}
		name := url.PathEscape(strings.ToLower(symbol)) + "@" + kind
		if seen[name] {
			return "", invalid
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 1 {
		return "/ws/" + names[0], nil
	}
	return "/stream?streams=" + strings.Join(names, "/"), nil
}

func dial(ctx context.Context, origin string, cfg *tls.Config, key string, streams ...string) (*Conn, error) {
	path, err := streamPath(streams)
	if err != nil {
		return nil, err
	}
	if key == "" || strings.IndexFunc(key, func(r rune) bool { return r < '!' || r > '~' }) >= 0 {
		return nil, errors.New("spot sbe: invalid API key")
	}
	c := &Conn{ctx: ctx, streams: make(map[string]bool, len(streams))}
	for _, stream := range streams {
		symbol, kind, _ := strings.Cut(stream, "@")
		c.streams[strings.ToLower(symbol)+"@"+kind] = true
	}
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second, TLSClientConfig: cfg}
	// DialContext alone may block on the upgrade response after TCP connects.
	// Close the underlying socket on cancellation, including during the handshake.
	d.NetDialContext = func(dialCtx context.Context, network, address string) (net.Conn, error) {
		raw, err := (&net.Dialer{}).DialContext(dialCtx, network, address)
		if err == nil {
			c.stop = context.AfterFunc(ctx, func() { raw.Close() })
		}
		return raw, err
	}
	ws, resp, err := d.DialContext(ctx, origin+path, http.Header{"X-MBX-APIKEY": {key}})
	if err != nil {
		if c.stop != nil {
			c.stop()
		}
		if resp != nil {
			resp.Body.Close()
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if resp != nil {
			return nil, fmt.Errorf("spot sbe: handshake failed (HTTP %d)", resp.StatusCode)
		}
		return nil, errors.New("spot sbe: connection failed")
	}
	c.ws = ws
	ws.SetReadLimit(maxMessage)
	ws.SetPingHandler(func(data string) error {
		return ws.WriteControl(websocket.PongMessage, []byte(data), time.Now().Add(5*time.Second))
	})
	if ctx.Err() != nil {
		c.Close()
		return nil, ctx.Err()
	}
	return c, nil
}

// Close interrupts Read. Concurrent and repeated calls are safe.
func (c *Conn) Close() error {
	if c.closed.Swap(true) {
		return nil
	}
	c.stop()
	if c.ws.Close() != nil && c.ctx.Err() == nil {
		return errors.New("spot sbe: close failed")
	}
	return nil
}

// Read serializes readers. Keep reading to service ping frames. Each message
// is limited to 4 MiB and must hold exactly one SBE payload or JSON object.
// Any error is terminal and closes the connection.
func (c *Conn) Read() (Event, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	if c.ctx.Err() != nil {
		return Event{}, c.ctx.Err()
	}
	if c.closed.Load() {
		return Event{}, net.ErrClosed
	}
	typ, p, err := c.ws.ReadMessage()
	if err != nil {
		err = errors.New("spot sbe: read failed")
	} else {
		var e Event
		e, err = c.decode(typ, p)
		if err == nil && c.ctx.Err() == nil {
			return e, nil
		}
	}
	c.Close()
	if c.ctx.Err() != nil {
		return Event{}, c.ctx.Err()
	}
	return Event{}, err
}

func (c *Conn) decode(typ int, p []byte) (Event, error) {
	if typ == websocket.TextMessage {
		var header struct {
			Type         string `json:"e"`
			EventTime    *int64 `json:"E"`
			ShutdownTime *int64 `json:"T"`
		}
		if !utf8.Valid(p) || !bytes.HasPrefix(bytes.TrimSpace(p), []byte("{")) || json.Unmarshal(p, &header) != nil {
			return Event{}, ErrMalformed
		}
		if header.Type == "serverShutdown" {
			if header.EventTime == nil || header.ShutdownTime == nil {
				return Event{}, ErrMalformed
			}
			return Event{Shutdown: &ServerShutdown{*header.EventTime, *header.ShutdownTime}}, nil
		}
		return Event{Control: p}, nil
	}
	if typ != websocket.BinaryMessage || len(p) < 8 {
		return Event{}, ErrMalformed
	}
	var e Event
	var stream string
	switch binary.LittleEndian.Uint16(p[2:]) {
	case 10000:
		v, err := DecodeTrades(p)
		if err != nil {
			return Event{}, err
		}
		e.Trades = &v
		stream = strings.ToLower(v.Symbol) + "@trade"
	case 10001:
		v, err := DecodeBestBidAsk(p)
		if err != nil {
			return Event{}, err
		}
		e.BestBidAsk = &v
		stream = strings.ToLower(v.Symbol) + "@bestBidAsk"
	case 10002:
		v, err := DecodeDepthSnapshot(p)
		if err != nil {
			return Event{}, err
		}
		e.DepthSnapshot = &v
		stream = strings.ToLower(v.Symbol) + "@depth20"
	case 10003:
		v, err := DecodeDepthDiff(p)
		if err != nil {
			return Event{}, err
		}
		e.DepthDiff = &v
		stream = strings.ToLower(v.Symbol) + "@depth"
	default:
		return Event{}, ErrUnsupported
	}
	if !c.streams[stream] {
		return Event{}, errors.New("spot sbe: unexpected stream")
	}
	return e, nil
}
