package options

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/gorilla/websocket"
)

// Route selects the Options socket; a session cannot cross routes.
type Route string

const (
	PublicRoute Route = "public"
	MarketRoute Route = "market"
)

// ErrSubscriptionsClosed signals an explicit call to Close.
var ErrSubscriptionsClosed = errors.New("binance Options: subscription session closed")

// ErrSubscriptionOverflow signals a consumer falling behind the market feed.
var ErrSubscriptionOverflow = errors.New("binance Options: subscription event queue overflow")

// SubscriptionError is a server rejection. Code zero is a valid error code.
type SubscriptionError struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
}

func (e *SubscriptionError) Error() string {
	return fmt.Sprintf("binance Options: subscription error %d: %s", e.Code, e.Message)
}

type controlFrame struct {
	ID      *uint64            `json:"id"`
	Result  json.RawMessage    `json:"result"`
	Code    *int               `json:"code"`
	Message string             `json:"msg"`
	Error   *SubscriptionError `json:"error"`
	CombinedMarketEvent
}

// SubscriptionSession receives Options data concurrently with serialized
// commands. Drain Events continuously. There is no automatic reconnect.
type SubscriptionSession struct {
	conn    *websocket.Conn
	ctx     context.Context
	stop    context.CancelCauseFunc
	events  chan CombinedMarketEvent
	replies chan controlFrame
	gate    chan struct{} // protects writes, id and the acknowledged subscription set
	id      uint64
	active  map[string]struct{}
}

// OpenSubscriptions opens an empty combined socket on /public or /market.
// ctx controls its lifetime, up to 24 hours. Use Subscribe to start receiving.
func (m MarketStreams) OpenSubscriptions(ctx context.Context, route Route) (*SubscriptionSession, error) {
	if ctx == nil || (route != PublicRoute && route != MarketRoute) {
		return nil, errors.New("binance Options: context and a public or market route required")
	}
	base := m.baseURL("/" + string(route) + "/stream")
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" || (u.Scheme != "ws" && u.Scheme != "wss") || u.User != nil || strings.ContainsAny(base, "?#") {
		return nil, errors.New("binance Options: invalid WebSocket base URL")
	}
	ttl, cancel := context.WithTimeout(ctx, 24*time.Hour)
	conn, resp, err := websocket.DefaultDialer.DialContext(ttl, u.String(), nil)
	if resp != nil && resp.Body != nil {
		resp.Body.Close()
	}
	if err != nil {
		cancel()
		return nil, err
	}
	life, stop := context.WithCancelCause(ttl)
	s := &SubscriptionSession{conn: conn, ctx: life, stop: stop, events: make(chan CombinedMarketEvent, 256), replies: make(chan controlFrame, 1), gate: make(chan struct{}, 1), active: make(map[string]struct{})}
	conn.SetReadLimit(8 << 20)
	context.AfterFunc(life, func() { conn.Close(); cancel() })
	go func() { defer close(s.events); s.stop(s.read()) }()
	return s, nil
}

// Close terminates the session and releases pending calls.
func (s *SubscriptionSession) Close() error { s.stop(ErrSubscriptionsClosed); return nil }

// Err returns the terminal error, or nil while connected.
func (s *SubscriptionSession) Err() error { return context.Cause(s.ctx) }

// Events delivers only market data, in wire order. Stream is empty in raw mode.
func (s *SubscriptionSession) Events() <-chan CombinedMarketEvent { return s.events }

func marketPayload(data []byte) bool { return len(data) > 0 && (data[0] == '{' || data[0] == '[') }

func (s *SubscriptionSession) read() error {
	// Gorilla's default ping handler echoes the payload in a pong while reading.
	for {
		kind, data, err := s.conn.ReadMessage()
		if err != nil {
			return err
		}
		data = bytes.TrimSpace(data)
		if kind != websocket.TextMessage || !marketPayload(data) {
			return errors.New("binance Options: expected JSON text object or array")
		}
		event := CombinedMarketEvent{Data: data}
		if data[0] == '{' {
			var f controlFrame
			if err := json.Unmarshal(data, &f); err != nil {
				return err
			}
			if f.Code != nil {
				f.Error = &SubscriptionError{*f.Code, f.Message}
			}
			if f.ID != nil {
				select {
				case s.replies <- f:
					continue
				default:
					return errors.New("binance Options: unsolicited subscription reply")
				}
			}
			if f.Error != nil {
				return f.Error
			}
			if f.Result != nil {
				return errors.New("binance Options: control response lacks request ID")
			}
			if f.Stream != "" || f.Data != nil {
				if f.Stream == "" || !marketPayload(f.Data) {
					return errors.New("binance Options: invalid combined event")
				}
				event = f.CombinedMarketEvent
			}
		} else if !json.Valid(data) {
			return errors.New("binance Options: malformed market array")
		}
		select {
		case <-s.ctx.Done():
			return s.Err()
		case s.events <- event:
		default:
			return ErrSubscriptionOverflow
		}
	}
}

// Subscribe adds lowercase-symbol wire names. At most 200 distinct streams
// can be active per connection. Callers must observe the server's rate limit.
func (s *SubscriptionSession) Subscribe(ctx context.Context, names ...string) error {
	return s.command(ctx, "SUBSCRIBE", names, nil)
}

// Unsubscribe removes named streams.
func (s *SubscriptionSession) Unsubscribe(ctx context.Context, names ...string) error {
	return s.command(ctx, "UNSUBSCRIBE", names, nil)
}

// Subscriptions requests the server's active stream list.
func (s *SubscriptionSession) Subscriptions(ctx context.Context) ([]string, error) {
	var names []string
	err := s.command(ctx, "LIST_SUBSCRIPTIONS", nil, &names)
	return names, err
}

// Combined reads the combined envelope setting.
func (s *SubscriptionSession) Combined(ctx context.Context) (bool, error) {
	var enabled bool
	err := s.command(ctx, "GET_PROPERTY", []string{"combined"}, &enabled)
	return enabled, err
}

// SetCombined selects combined envelopes (true) or raw payloads (false).
func (s *SubscriptionSession) SetCombined(ctx context.Context, enabled bool) error {
	return s.command(ctx, "SET_PROPERTY", []any{"combined", enabled}, nil)
}

func (s *SubscriptionSession) change(names []string, add bool) (map[string]struct{}, error) {
	if len(names) == 0 || len(names) > 200 {
		return nil, errors.New("binance Options: expected 1 to 200 names")
	}
	seen := make(map[string]bool, len(names))
	next := maps.Clone(s.active)
	for _, name := range names {
		sym, _, _ := strings.Cut(name, "@")
		// The exchange-wide listing channel has no symbol to lowercase.
		lowercaseSymbol := name == "!optionSymbol" || strings.ToLower(sym) == sym
		if sym == "" || seen[name] || strings.HasPrefix(name, ".") || strings.Contains(name, "..") || !lowercaseSymbol || strings.IndexFunc(name, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-.!@", r)
		}) >= 0 {
			return nil, errors.New("binance Options: invalid or duplicate stream name")
		}
		seen[name] = true
		if add {
			next[name] = struct{}{}
		} else {
			delete(next, name)
		}
	}
	if len(next) > 200 {
		return nil, errors.New("binance Options: at most 200 active streams")
	}
	return next, nil
}

func (s *SubscriptionSession) command(ctx context.Context, method string, params, out any) error {
	if ctx == nil {
		return errors.New("binance Options: command context required")
	}
	select {
	case <-s.ctx.Done():
		return s.Err()
	case <-ctx.Done():
		return ctx.Err()
	case s.gate <- struct{}{}:
	}
	defer func() { <-s.gate }()
	if err := s.Err(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	next := s.active
	if method == "SUBSCRIBE" || method == "UNSUBSCRIBE" {
		var err error
		next, err = s.change(params.([]string), method == "SUBSCRIBE")
		if err != nil {
			return err
		}
	}
	s.id++
	req := struct {
		ID     uint64 `json:"id"`
		Method string `json:"method"`
		Params any    `json:"params,omitempty"`
	}{s.id, method, params}
	// A canceled write or missing acknowledgment leaves the set uncertain.
	// Close rather than accepting more commands with a stale count.
	deadline := time.Now().Add(10 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	s.conn.SetWriteDeadline(deadline)
	stop := context.AfterFunc(ctx, func() { s.stop(ctx.Err()) })
	err := s.conn.WriteJSON(req)
	if !stop() {
		s.stop(ctx.Err())
		return ctx.Err()
	}
	if err != nil {
		s.stop(err)
		return s.Err()
	}
	var reply controlFrame
	select {
	case reply = <-s.replies:
	case <-ctx.Done():
		s.stop(ctx.Err())
		return ctx.Err()
	case <-s.ctx.Done():
		// Preserve an acknowledgment immediately followed by a peer close.
		select {
		case reply = <-s.replies:
		default:
			return s.Err()
		}
	}
	if *reply.ID != s.id {
		err = errors.New("binance Options: unexpected response ID")
	} else if reply.Error != nil {
		return reply.Error
	} else if reply.Result == nil || bytes.Equal(reply.Result, []byte("null")) != (out == nil) {
		err = errors.New("binance Options: invalid subscription result")
	} else if out != nil {
		err = json.Unmarshal(reply.Result, out)
	}
	if err != nil {
		s.stop(err)
		return err
	}
	s.active = next
	return nil
}
