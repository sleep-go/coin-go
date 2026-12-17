package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/consts"
)

// MarketClient opens anonymous Spot market streams, not authenticated user data
// or the Spot WebSocket API. BaseURL is a host origin without a path; the zero
// value uses production. For Testnet use wss://stream.testnet.binance.vision.
type MarketClient struct {
	BaseURL string
	Dialer  *websocket.Dialer
}

// MarketEvent carries the original JSON object or array. Stream is empty in
// raw mode. Decode Data with the appropriate type, e.g. market.WsTradeEvent.
type MarketEvent struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

// MarketError is a Spot control rejection, including code zero.
type MarketError struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
}

func (e *MarketError) Error() string {
	return fmt.Sprintf("binance spot market: %d: %s", e.Code, e.Message)
}

var (
	ErrMarketShutdown = errors.New("binance spot: server shutdown announced")
	ErrMarketOverflow = errors.New("binance spot: market event queue overflow")
)

type marketReply struct {
	ID      *int64          `json:"id"`
	Code    *int            `json:"code"`
	Message string          `json:"msg"`
	Result  json.RawMessage `json:"result"`
}

type marketCall struct {
	id    int64
	reply chan marketReply
}

// MarketSession owns one /ws connection. Commands are serialized, while the
// reader independently delivers raw or combined market events in wire order.
// No reconnect or replay. Pace commands within Binance's five messages/sec
// (including ping/pong) and keep total subscriptions within 1,024.
type MarketSession struct {
	conn   *websocket.Conn
	events chan MarketEvent
	done   chan struct{}
	stop   sync.Once
	err    error
	gate   chan struct{}
	nextID int64
	active atomic.Pointer[marketCall]
}

// OpenSubscriptions opens an empty Spot stream. ctx controls its lifetime.
// Subscribe separately using wire names such as btcusdt@trade.
func (c MarketClient) OpenSubscriptions(ctx context.Context) (*MarketSession, error) {
	base := c.BaseURL
	if base == "" {
		base = consts.WS_STREAM
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("binance spot: expected WebSocket origin")
	}
	if u.Scheme != "wss" && !(u.Scheme == "ws" && net.ParseIP(u.Hostname()).IsLoopback()) {
		return nil, errors.New("binance spot: require wss outside IP loopback")
	}
	u.Path, u.RawPath = "/ws", ""
	d := c.Dialer
	if d == nil {
		d = websocket.DefaultDialer
	}
	conn, resp, err := d.DialContext(ctx, u.String(), nil)
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(8 << 20)
	s := &MarketSession{conn: conn, events: make(chan MarketEvent, 128), done: make(chan struct{}), gate: make(chan struct{}, 1)}
	stop := context.AfterFunc(ctx, func() { s.finish(ctx.Err()) })
	go func() { defer stop(); defer close(s.events); s.finish(s.read()) }()
	return s, nil
}

// Events must be drained continuously. Overflow closes the session rather than
// silently losing market data. A shutdown notice is delivered before closure.
func (s *MarketSession) Events() <-chan MarketEvent { return s.events }

// Err returns nil while running, or the terminal error after shutdown.
func (s *MarketSession) Err() error {
	select {
	case <-s.done:
		return s.err
	default:
		return nil
	}
}

// Close interrupts pending commands. Repeated calls are safe.
func (s *MarketSession) Close() error { s.finish(net.ErrClosed); return nil }

func (s *MarketSession) finish(err error) {
	s.stop.Do(func() { s.err = err; close(s.done); _ = s.conn.Close() })
}

func (s *MarketSession) read() error {
	for {
		kind, b, err := s.conn.ReadMessage()
		if err != nil {
			return err
		}
		raw := bytes.TrimSpace(b)
		if kind != websocket.TextMessage || len(raw) == 0 || (raw[0] != '{' && raw[0] != '[') || !json.Valid(raw) {
			return errors.New("binance spot: invalid JSON market frame")
		}
		ev := MarketEvent{Data: raw}
		if raw[0] == '{' {
			var frame struct {
				marketReply
				MarketEvent
			}
			if err := json.Unmarshal(raw, &frame); err != nil {
				return err
			}
			if frame.ID != nil {
				if call := s.active.Load(); call != nil && *frame.ID == call.id {
					select {
					case call.reply <- frame.marketReply:
					default:
					}
				}
				continue
			}
			if frame.Code != nil {
				return &MarketError{Code: *frame.Code, Message: frame.Message}
			}
			if frame.Result != nil {
				return errors.New("binance spot: uncorrelated market reply")
			}
			if frame.Stream != "" || frame.Data != nil {
				if frame.Stream == "" || len(frame.Data) == 0 || (frame.Data[0] != '{' && frame.Data[0] != '[') {
					return errors.New("binance spot: malformed market envelope")
				}
				ev = frame.MarketEvent
			}
		}
		select {
		case s.events <- ev:
		case <-s.done:
			return s.Err()
		default:
			return ErrMarketOverflow
		}
		if bytes.Contains(ev.Data, []byte("serverShutdown")) {
			var header EventMeta
			if json.Unmarshal(ev.Data, &header) == nil && header.Type == "serverShutdown" {
				return ErrMarketShutdown
			}
		}
	}
}

// Subscribe adds public market stream names. An acknowledgment is not a market event.
func (s *MarketSession) Subscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "SUBSCRIBE", names)
}

// Unsubscribe removes public market stream names. Already queued data may remain.
func (s *MarketSession) Unsubscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "UNSUBSCRIBE", names)
}

func (s *MarketSession) change(ctx context.Context, method string, names []string) error {
	if len(names) < 1 || len(names) > 1024 {
		return errors.New("binance spot: expected 1–1024 streams")
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		symbol, topic, ok := strings.Cut(name, "@")
		if !ok || topic == "" || symbol == "" || seen[name] || !utf8.ValidString(name) || (!strings.HasPrefix(symbol, "!") && strings.ToLower(symbol) != symbol) || strings.IndexFunc(name, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("!@_+-.:", r)
		}) >= 0 {
			return errors.New("binance spot: invalid or duplicate market stream")
		}
		seen[name] = true
	}
	return s.command(ctx, method, names, nil)
}

// Subscriptions returns the list reported by the server, not a local cache.
func (s *MarketSession) Subscriptions(ctx context.Context) ([]string, error) {
	var names []string
	err := s.command(ctx, "LIST_SUBSCRIPTIONS", nil, &names)
	return names, err
}

// SetCombined toggles stream/data envelopes on the connection.
func (s *MarketSession) SetCombined(ctx context.Context, v bool) error {
	return s.command(ctx, "SET_PROPERTY", []any{"combined", v}, nil)
}

// Combined returns the server's combined property.
func (s *MarketSession) Combined(ctx context.Context) (bool, error) {
	var v bool
	err := s.command(ctx, "GET_PROPERTY", []string{"combined"}, &v)
	return v, err
}

// Every call gets its own mailbox: a late reply cannot satisfy another command.
// A timeout after a write leaves subscription state uncertain; query it again.
func (s *MarketSession) command(ctx context.Context, method string, params, result any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return s.Err()
	case s.gate <- struct{}{}:
	}
	defer func() { <-s.gate }()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.Err(); err != nil {
		return err
	}
	s.nextID++
	call := &marketCall{id: s.nextID, reply: make(chan marketReply, 1)}
	s.active.Store(call)
	defer s.active.Store(nil)
	deadline := time.Now().Add(10 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	s.conn.SetWriteDeadline(deadline)
	m := struct {
		ID     int64  `json:"id"`
		Method string `json:"method"`
		Params any    `json:"params,omitempty"`
	}{call.id, method, params}
	if err := s.conn.WriteJSON(m); err != nil {
		s.finish(err)
		return s.Err()
	}
	var ack marketReply
	select {
	case ack = <-call.reply:
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		select {
		case ack = <-call.reply:
		default:
			return s.Err()
		}
	}
	if ack.Code != nil {
		return &MarketError{Code: *ack.Code, Message: ack.Message}
	}
	if len(ack.Result) == 0 || (result == nil) != bytes.Equal(ack.Result, []byte("null")) {
		return fmt.Errorf("binance spot: invalid %s result", method)
	}
	if result == nil {
		return nil
	}
	return json.Unmarshal(ack.Result, result)
}
