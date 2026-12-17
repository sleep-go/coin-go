package derivws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// CombinedEvent contains the Binance stream name and its original JSON payload.
type CombinedEvent struct {
	Stream string          `json:"stream"`
	Data   json.RawMessage `json:"data"`
}

type MarketEvent interface {
	~struct {
		Stream string          `json:"stream"`
		Data   json.RawMessage `json:"data"`
	}
}

type SubscriptionConfig struct {
	MaxAge          time.Duration
	TextOnly        bool
	WrapServerError func(int, string) error
}

// OpenSubscriptionSession starts reading a previously validated public market URL.
func OpenSubscriptionSession[E MarketEvent](ctx context.Context, d *websocket.Dialer, endpoint string, cfg SubscriptionConfig) (*SubscriptionSession[E], error) {
	if ctx == nil {
		return nil, errors.New("binance derivatives: context is required")
	}
	if d == nil {
		d = websocket.DefaultDialer
	}
	var ttl context.Context
	var cancel context.CancelFunc
	if cfg.MaxAge > 0 {
		ttl, cancel = context.WithTimeout(ctx, cfg.MaxAge)
	} else {
		ttl, cancel = context.WithCancel(ctx)
	}
	conn, resp, err := d.DialContext(ttl, endpoint, nil)
	if err != nil {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		cancel()
		return nil, err
	}
	conn.SetReadLimit(4 * 1024 * 1024)
	s := &SubscriptionSession[E]{conn: conn, events: make(chan E, 256), cfg: cfg, done: make(chan struct{}), writer: make(chan struct{}, 1), pending: make(map[uint64]chan subscriptionResponse)}
	stop := context.AfterFunc(ttl, func() { s.finish(ttl.Err()) })
	go func() { defer cancel(); defer stop(); s.read() }()
	return s, nil
}

// ErrSubscriptionsClosed is returned to requests interrupted by Close.
var ErrSubscriptionsClosed = errors.New("binance derivatives: subscription session closed")

// ErrSubscriptionOverflow indicates events were not consumed fast enough.
// The socket is closed instead of silently dropping market updates.
var ErrSubscriptionOverflow = errors.New("binance derivatives: subscription event queue overflow")

// SubscriptionError reports a control protocol rejection. Code 0 is valid.
type SubscriptionError struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
}

func (e *SubscriptionError) Error() string {
	return fmt.Sprintf("binance derivatives: subscription error %d: %s", e.Code, e.Message)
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

// SubscriptionSession controls one public derivatives market socket.
// Consume Events continuously. The session does not reconnect or retry commands.
type SubscriptionSession[E MarketEvent] struct {
	cfg    SubscriptionConfig
	conn   *websocket.Conn
	events chan E
	done   chan struct{}
	writer chan struct{}

	mu      sync.Mutex // protects lastID, pending, err
	lastID  uint64
	pending map[uint64]chan subscriptionResponse
	err     error
}

// CheckSubscriptionNames validates one batch of public-market stream names.
func CheckSubscriptionNames(names []string) error {
	if len(names) > 1024 {
		return fmt.Errorf("binance derivatives: at most 1024 subscription names per request")
	}
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if !validName(name) {
			return fmt.Errorf("binance derivatives: invalid subscription name")
		}
		prefix, _, _ := strings.Cut(name, "@")
		if !strings.HasPrefix(name, "!") && strings.ToLower(prefix) != prefix {
			return fmt.Errorf("binance derivatives: subscription symbols must be lowercase")
		}
		if _, ok := seen[name]; ok {
			return fmt.Errorf("binance derivatives: duplicate subscription name")
		}
		seen[name] = struct{}{}
	}
	return nil
}

// Events receives market data in wire order. Stream is empty for raw frames.
// Commands and their acknowledgments do not appear on this channel.
func (s *SubscriptionSession[E]) Events() <-chan E { return s.events }

// Done is closed when the subscription session stops.
func (s *SubscriptionSession[E]) Done() <-chan struct{} { return s.done }

// Err reports the terminal error after disconnection, cancellation or Close.
func (s *SubscriptionSession[E]) Err() error { s.mu.Lock(); defer s.mu.Unlock(); return s.err }

// Close stops the session, unblocks readers and fails pending control calls.
func (s *SubscriptionSession[E]) Close() error { s.finish(ErrSubscriptionsClosed); return nil }

func (s *SubscriptionSession[E]) finish(err error) {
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

func (s *SubscriptionSession[E]) read() {
	defer close(s.events)
	for {
		kind, data, err := s.conn.ReadMessage()
		if err != nil {
			s.finish(err)
			return
		}
		payload := bytes.TrimSpace(data)
		if (s.cfg.TextOnly && kind != websocket.TextMessage) || len(payload) == 0 || (payload[0] != '{' && payload[0] != '[') {
			s.finish(fmt.Errorf("binance derivatives: invalid market stream payload"))
			return
		}
		event := CombinedEvent{Data: data}
		if payload[0] == '{' {
			var r subscriptionResponse
			if err := json.Unmarshal(payload, &r); err != nil {
				s.finish(fmt.Errorf("binance derivatives: decode subscription frame: %w", err))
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
				s.finish(s.serverError(r.Error))
				return
			}
			if r.Result != nil {
				s.finish(errors.New("binance derivatives: control response has no request ID"))
				return
			}
			if r.Stream != "" || r.Data != nil {
				if r.Stream == "" || len(r.Data) == 0 || (r.Data[0] != '{' && r.Data[0] != '[') {
					s.finish(fmt.Errorf("binance derivatives: invalid combined event envelope"))
					return
				}
				event = CombinedEvent{Stream: r.Stream, Data: r.Data}
			}
		} else if !json.Valid(payload) {
			s.finish(fmt.Errorf("binance derivatives: invalid market stream array"))
			return
		}
		select {
		case <-s.done:
			return
		case s.events <- E(event):
		default:
			s.finish(ErrSubscriptionOverflow)
			return
		}
	}
}

// Subscribe adds streams to the session. Use lowercase symbols in wire names.
func (s *SubscriptionSession[E]) Subscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "SUBSCRIBE", names)
}

// Unsubscribe removes streams from the current session.
func (s *SubscriptionSession[E]) Unsubscribe(ctx context.Context, names ...string) error {
	return s.change(ctx, "UNSUBSCRIBE", names)
}

func (s *SubscriptionSession[E]) change(ctx context.Context, method string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("binance derivatives: supply at least one stream")
	}
	if err := CheckSubscriptionNames(names); err != nil {
		return err
	}
	return s.command(ctx, method, names, nil)
}

// Subscriptions returns the current list reported by the server.
func (s *SubscriptionSession[E]) Subscriptions(ctx context.Context) ([]string, error) {
	var names []string
	err := s.command(ctx, "LIST_SUBSCRIPTIONS", nil, &names)
	return names, err
}

// SetCombined changes the wire frames from raw events to combined envelopes, or back.
func (s *SubscriptionSession[E]) SetCombined(ctx context.Context, enabled bool) error {
	return s.command(ctx, "SET_PROPERTY", []any{"combined", enabled}, nil)
}

// Combined reads the server's current combined property.
func (s *SubscriptionSession[E]) Combined(ctx context.Context) (bool, error) {
	var combined bool
	err := s.command(ctx, "GET_PROPERTY", []string{"combined"}, &combined)
	return combined, err
}

func (s *SubscriptionSession[E]) command(ctx context.Context, method string, params, result any) error {
	if ctx == nil {
		return errors.New("binance derivatives: command context required")
	}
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
		return s.serverError(ack.Error)
	}
	if ack.Result == nil {
		return fmt.Errorf("binance derivatives: subscription response has no result")
	}
	if result == nil {
		if !bytes.Equal(ack.Result, []byte("null")) {
			return fmt.Errorf("binance derivatives: expected a null subscription acknowledgment")
		}
		return nil
	}
	if bytes.Equal(ack.Result, []byte("null")) {
		return fmt.Errorf("binance derivatives: unexpected null subscription result")
	}
	if err := json.Unmarshal(ack.Result, result); err != nil {
		return fmt.Errorf("binance derivatives: decode %s result: %w", method, err)
	}
	return nil
}

func (s *SubscriptionSession[E]) serverError(e *SubscriptionError) error {
	if s.cfg.WrapServerError == nil {
		return e
	}
	return s.cfg.WrapServerError(e.Code, e.Message)
}
