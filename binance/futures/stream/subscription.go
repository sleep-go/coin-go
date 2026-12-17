package stream

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ErrSubscriptionsClosed is returned to requests interrupted by Close.
var ErrSubscriptionsClosed = errors.New("binance futures: subscription session closed")

// ErrSubscriptionOverflow indicates events were not consumed fast enough.
// The socket is closed instead of silently dropping market updates.
var ErrSubscriptionOverflow = errors.New("binance futures: subscription event queue overflow")

// SubscriptionError reports a control protocol rejection. Code 0 is valid.
type SubscriptionError struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
}

func (e *SubscriptionError) Error() string {
	return fmt.Sprintf("binance futures: subscription error %d: %s", e.Code, e.Message)
}

type subscriptionRequest struct {
	ID     uint64 `json:"id"`
	Method string `json:"method"`
	Params any    `json:"params,omitempty"`
}
type subscriptionResponse struct {
	ID      *uint64            `json:"id"`
	Result  json.RawMessage    `json:"result"`
	Code    *int               `json:"code"`
	Message string             `json:"msg"`
	Error   *SubscriptionError `json:"error"`
	Stream  string             `json:"stream"`
	Data    json.RawMessage    `json:"data"`
}

// SubscriptionSession controls one routed USD-M public or market socket.
// Consume Events continuously. The session does not reconnect or retry commands.
type SubscriptionSession struct {
	conn   *websocket.Conn
	events chan CombinedEvent
	done   chan struct{}
	writer chan struct{}

	mu      sync.Mutex // protects lastID, pending, err
	lastID  uint64
	pending map[uint64]chan subscriptionResponse
	err     error
}

// OpenSubscriptions opens a routed raw stream and starts reading immediately.
// Supply 1 to 1024 initial stream names. Add more streams with Subscribe,
// respecting Binance’s control-message rate and total subscription limits.
// The context owns the session lifetime. Each command has a separate context.
func (c Client) OpenSubscriptions(ctx context.Context, route Route, initial ...string) (*SubscriptionSession, error) {
	if route != PublicRoute && route != MarketRoute {
		return nil, fmt.Errorf("binance futures: unsupported subscription route %q", route)
	}
	if len(initial) == 0 {
		return nil, fmt.Errorf("binance futures: supply at least one initial stream")
	}
	if err := checkSubscriptionNames(initial); err != nil {
		return nil, err
	}
	base := c.BaseURL
	if base == "" {
		base = "wss://fstream.binance.com"
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || (u.Scheme != "ws" && u.Scheme != "wss") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("binance futures: invalid WebSocket base URL")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/" + string(route) + "/ws/" + strings.Join(initial, "/")
	d := c.Dialer
	if d == nil {
		d = websocket.DefaultDialer
	}
	conn, resp, err := d.DialContext(ctx, u.String(), nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return nil, err
	}
	conn.SetReadLimit(4 * 1024 * 1024)
	s := &SubscriptionSession{conn: conn, events: make(chan CombinedEvent, 256), done: make(chan struct{}), writer: make(chan struct{}, 1), pending: make(map[uint64]chan subscriptionResponse)}
	stop := context.AfterFunc(ctx, func() { s.finish(ctx.Err()) })
	go func() { defer stop(); s.read() }()
	return s, nil
}

func checkSubscriptionNames(names []string) error {
	if len(names) > 1024 {
		return fmt.Errorf("binance futures: at most 1024 subscription names per request")
	}
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if !validStreamName(name) {
			return fmt.Errorf("binance futures: invalid subscription name")
		}
		prefix, _, _ := strings.Cut(name, "@")
		if !strings.HasPrefix(name, "!") && strings.ToLower(prefix) != prefix {
			return fmt.Errorf("binance futures: subscription symbols must be lowercase")
		}
		if _, ok := seen[name]; ok {
			return fmt.Errorf("binance futures: duplicate subscription name")
		}
		seen[name] = struct{}{}
	}
	return nil
}

// Events receives market data in wire order. Stream is empty for raw frames.
// Commands and their acknowledgments do not appear on this channel.
func (s *SubscriptionSession) Events() <-chan CombinedEvent { return s.events }

// Err reports the terminal error after disconnection, cancellation or Close.
func (s *SubscriptionSession) Err() error { s.mu.Lock(); defer s.mu.Unlock(); return s.err }

// Close stops the session, unblocks readers and fails pending control calls.
func (s *SubscriptionSession) Close() error { s.finish(ErrSubscriptionsClosed); return nil }

func (s *SubscriptionSession) finish(err error) {
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return
	}
	s.err = err
	close(s.done)
	s.mu.Unlock()
	s.conn.Close()
}

func (s *SubscriptionSession) read() {
	defer close(s.events)
	for {
		_, data, err := s.conn.ReadMessage()
		if err != nil {
			s.finish(err)
			return
		}
		payload := bytes.TrimSpace(data)
		if len(payload) == 0 || (payload[0] != '{' && payload[0] != '[') {
			s.finish(fmt.Errorf("binance futures: invalid market stream payload"))
			return
		}
		event := CombinedEvent{Data: data}
		if payload[0] == '{' {
			var r subscriptionResponse
			if err := json.Unmarshal(payload, &r); err != nil {
				s.finish(fmt.Errorf("binance futures: decode subscription frame: %w", err))
				return
			}
			if r.Code != nil && r.Error == nil {
				r.Error = &SubscriptionError{Code: *r.Code, Message: r.Message}
			}
			if r.ID != nil {
				s.mu.Lock()
				if ch := s.pending[*r.ID]; ch != nil {
					delete(s.pending, *r.ID)
					ch <- r
				}
				s.mu.Unlock()
				continue
			}
			if r.Error != nil {
				s.finish(r.Error)
				return
			}
			if r.Stream != "" || r.Data != nil {
				if r.Stream == "" || len(r.Data) == 0 || bytes.Equal(r.Data, []byte("null")) {
					s.finish(fmt.Errorf("binance futures: invalid combined event envelope"))
					return
				}
				event = CombinedEvent{Stream: r.Stream, Data: r.Data}
			}
		} else if !json.Valid(payload) {
			s.finish(fmt.Errorf("binance futures: invalid market stream array"))
			return
		}
		select {
		case <-s.done:
			return
		case s.events <- event:
		default:
			s.finish(ErrSubscriptionOverflow)
			return
		}
	}
}

// Subscribe adds streams to the session. Use lowercase symbols in wire names.
func (s *SubscriptionSession) Subscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "SUBSCRIBE", names)
}

// Unsubscribe removes streams from the current session.
func (s *SubscriptionSession) Unsubscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "UNSUBSCRIBE", names)
}

func (s *SubscriptionSession) change(ctx context.Context, method string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("binance futures: supply at least one stream")
	}
	if err := checkSubscriptionNames(names); err != nil {
		return err
	}
	return s.command(ctx, method, names, nil)
}

// Subscriptions returns the current list reported by the server.
func (s *SubscriptionSession) Subscriptions(ctx context.Context) ([]string, error) {
	var names []string
	err := s.command(ctx, "LIST_SUBSCRIPTIONS", nil, &names)
	return names, err
}

// SetCombined changes the wire frames from raw events to combined envelopes, or back.
func (s *SubscriptionSession) SetCombined(ctx context.Context, enabled bool) error {
	return s.command(ctx, "SET_PROPERTY", []any{"combined", enabled}, nil)
}

// Combined reads the server's current combined property.
func (s *SubscriptionSession) Combined(ctx context.Context) (bool, error) {
	var combined bool
	err := s.command(ctx, "GET_PROPERTY", []string{"combined"}, &combined)
	return combined, err
}

func (s *SubscriptionSession) command(ctx context.Context, method string, params, result any) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return s.Err()
	case s.writer <- struct{}{}:
	}
	if err := ctx.Err(); err != nil {
		<-s.writer
		return err
	}
	s.mu.Lock()
	if s.err != nil {
		err := s.err
		s.mu.Unlock()
		<-s.writer
		return err
	}
	s.lastID++
	id := s.lastID
	ch := make(chan subscriptionResponse, 1)
	s.pending[id] = ch
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.pending, id); s.mu.Unlock() }()
	deadline := time.Now().Add(10 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	s.conn.SetWriteDeadline(deadline)
	err := s.conn.WriteJSON(subscriptionRequest{ID: id, Method: method, Params: params})
	<-s.writer
	if err != nil {
		s.finish(err)
		return err
	}

	var ack subscriptionResponse
	select {
	case ack = <-ch:
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		// Acknowledgment can arrive just before server disconnect.
		select {
		case ack = <-ch:
		default:
			return s.Err()
		}
	}
	if ack.Error != nil {
		return ack.Error
	}
	if ack.Result == nil {
		return fmt.Errorf("binance futures: subscription response has no result")
	}
	if result == nil {
		if !bytes.Equal(ack.Result, []byte("null")) {
			return fmt.Errorf("binance futures: expected a null subscription acknowledgment")
		}
		return nil
	}
	if bytes.Equal(ack.Result, []byte("null")) {
		return fmt.Errorf("binance futures: unexpected null subscription result")
	}
	if err := json.Unmarshal(ack.Result, result); err != nil {
		return fmt.Errorf("binance futures: decode %s result: %w", method, err)
	}
	return nil
}
