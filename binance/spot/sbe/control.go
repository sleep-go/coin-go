package sbe

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	// ErrServerShutdown means the venue is replacing the connection.
	ErrServerShutdown = errors.New("spot sbe: server shutdown")
	// ErrEventOverflow means the event queue filled; reconnect and recover as needed.
	ErrEventOverflow = errors.New("spot sbe: event queue overflow")
	// ErrOutcomeUnknown means the connection was closed after a command may have been sent.
	// Its result cannot be inferred; do not blindly retry on the same connection.
	ErrOutcomeUnknown = errors.New("spot sbe: command outcome unknown")
	// ErrRejected means the venue rejected a live subscription command.
	ErrRejected = errors.New("spot sbe: command rejected")
)

const (
	subscribe   = "SUBSCRIBE"
	unsubscribe = "UNSUBSCRIBE"
	list        = "LIST_SUBSCRIPTIONS"
)

type command struct {
	method    string
	names     []string
	additions int
	result    chan commandResult
}
type commandResult struct {
	names []string
	err   error
}

// Subscribe adds subscriptions after a successful acknowledgement. Limit
// control messages plus automatic PONGs to the venue's five-per-second budget.
func (c *Conn) Subscribe(ctx context.Context, streams ...string) error {
	_, err := c.control(ctx, subscribe, streams)
	return err
}

// Unsubscribe removes subscriptions after a successful acknowledgement.
func (c *Conn) Unsubscribe(ctx context.Context, streams ...string) error {
	_, err := c.control(ctx, unsubscribe, streams)
	return err
}

// ListSubscriptions returns the venue's reported set, not a local cache.
// A list requested concurrently with a mutation has no ordering guarantee.
func (c *Conn) ListSubscriptions(ctx context.Context) ([]string, error) {
	return c.control(ctx, list, nil)
}

func (c *Conn) control(ctx context.Context, method string, streams []string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	var names []string
	if method != list {
		var err error
		names, err = normalizeStreams(streams)
		if err != nil {
			return nil, err
		}
	}
	cmd := &command{method: method, names: names, result: make(chan commandResult, 1)}
	select {
	case c.writer <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.done:
		return nil, c.reason()
	}
	id, err := c.reserve(ctx, cmd)
	if err != nil {
		<-c.writer
		return nil, err
	}

	// Cancellation during a write or while awaiting the ACK makes the state
	// uncertain. Close the socket only if the command is still unresolved.
	stop := context.AfterFunc(ctx, func() { c.abandon(id, ctx.Err()) })
	defer stop()
	deadline := time.Now().Add(5 * time.Second)
	if limit, ok := ctx.Deadline(); ok && limit.Before(deadline) {
		deadline = limit
	}
	c.ws.SetWriteDeadline(deadline)
	err = c.ws.WriteJSON(struct {
		Method string   `json:"method"`
		Params []string `json:"params,omitempty"`
		ID     int64    `json:"id"`
	}{method, names, id})
	<-c.writer
	if err != nil {
		c.abandon(id, ctx.Err())
		c.finish(errors.New("spot sbe: write failed"))
	}
	select {
	case result := <-cmd.result:
		return result.names, result.err
	case <-c.done:
		select {
		case result := <-cmd.result:
			return result.names, result.err
		default:
			return nil, errors.Join(ErrOutcomeUnknown, c.reason())
		}
	}
}

func (c *Conn) reserve(ctx context.Context, cmd *command) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if c.terminal != nil {
		return 0, c.terminal
	}
	if c.nextID == math.MaxInt64 || len(c.pending) >= 64 {
		return 0, errors.New("spot sbe: control limit reached")
	}
	for _, name := range cmd.names {
		if c.touched[name] != "" {
			return 0, errors.New("spot sbe: stream already has a pending command")
		}
		if cmd.method == subscribe && !c.streams[name] {
			cmd.additions++
		}
	}
	if len(c.streams)+c.reserved+cmd.additions > 1024 {
		return 0, errors.New("spot sbe: stream limit reached")
	}
	c.reserved += cmd.additions
	for _, name := range cmd.names {
		c.touched[name] = cmd.method
	}
	c.nextID++
	c.pending[c.nextID] = cmd
	return c.nextID, nil
}

func (c *Conn) abandon(id int64, cause error) {
	c.mu.Lock()
	if c.pending[id] == nil {
		c.mu.Unlock()
		return
	}
	// Reserve termination atomically against ACK resolution.
	err := errors.Join(ErrOutcomeUnknown, cause)
	c.terminal = err
	c.pending = nil
	close(c.done)
	c.mu.Unlock()
	c.stop()
	c.ws.Close()
}

// handleReply consumes control answers rather than publishing them as market
// events. The venue may supply IDs of types our client never sends; ignore them.
func (c *Conn) handleReply(p []byte) (bool, error) {
	var envelope struct {
		ID     json.RawMessage `json:"id"`
		Result json.RawMessage `json:"result"`
		Code   json.RawMessage `json:"code"`
	}
	if err := json.Unmarshal(p, &envelope); err != nil || len(envelope.ID) == 0 {
		return false, nil
	}
	var id int64
	if json.Unmarshal(envelope.ID, &id) != nil || id <= 0 {
		return true, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cmd := c.pending[id]
	if cmd == nil {
		return true, nil
	}

	var r commandResult
	switch {
	case envelope.Code != nil && len(envelope.Result) == 0:
		var code *int64
		if json.Unmarshal(envelope.Code, &code) != nil || code == nil {
			return true, ErrMalformed
		}
		r.err = fmt.Errorf("%w (code %d)", ErrRejected, *code)
	case envelope.Code != nil:
		return true, ErrMalformed
	case cmd.method == list:
		if err := json.Unmarshal(envelope.Result, &r.names); err != nil || r.names == nil || len(r.names) > 1024 {
			return true, ErrMalformed
		}
		if len(r.names) > 0 {
			names, err := normalizeStreams(r.names)
			if err != nil {
				return true, ErrMalformed
			}
			for i, name := range names {
				if name != r.names[i] {
					return true, ErrMalformed
				}
			}
		}
	default:
		if string(envelope.Result) != "null" {
			return true, ErrMalformed
		}
		for _, name := range cmd.names {
			if cmd.method == subscribe {
				c.streams[name] = true
			} else {
				delete(c.streams, name)
			}
		}
	}
	delete(c.pending, id)
	c.reserved -= cmd.additions
	for _, name := range cmd.names {
		delete(c.touched, name)
	}
	cmd.result <- r
	return true, nil
}
