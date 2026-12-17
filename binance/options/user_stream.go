package options

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// ErrListenKeyExpired means a key-expiration event was delivered, not a
// network disconnection. Receive stops locally; obtain a new key before retrying.
var ErrListenKeyExpired = errors.New("binance Options: listen key expired")

// UserEventType identifies an Options private stream event.
type UserEventType string

const (
	UserEventAccountUpdate         UserEventType = "ACCOUNT_UPDATE"
	UserEventBalancePositionUpdate UserEventType = "BALANCE_POSITION_UPDATE"
	UserEventOrderTradeUpdate      UserEventType = "ORDER_TRADE_UPDATE"
	UserEventGreekUpdate           UserEventType = "GREEK_UPDATE"
	UserEventRiskLevelChange       UserEventType = "RISK_LEVEL_CHANGE"
	UserEventListenKeyExpired      UserEventType = "listenKeyExpired"
)

// UserEvent retains the inner Options payload, including unknown event fields.
// Times are in Unix milliseconds; omitted timestamps are zero. Raw is nil on
// expiration to avoid retaining a listen key. Never log private account data.
type UserEvent struct {
	Type            UserEventType
	EventTime       int64
	TransactionTime int64
	Raw             json.RawMessage
}

// UserDataStreams receives Options events. BaseURL overrides the default
// wss://fstream.binance.com origin; only use hosts trusted with a listen key.
type UserDataStreams struct{ BaseURL string }

// Receive opens /private/ws/<listenKey> once. Handlers run synchronously in
// wire order. Handler errors stop delivery. This method never creates, renews,
// deletes or reconnects a key; callers own the REST lifecycle.
func (s UserDataStreams) Receive(ctx context.Context, listenKey string, onEvent func(UserEvent) error) error {
	if ctx == nil || onEvent == nil {
		return errors.New("binance Options: context and private stream handler required")
	}
	if listenKey == "" || strings.ContainsFunc(listenKey, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) {
		return errors.New("binance Options: invalid listen key")
	}
	base := s.BaseURL
	if base == "" {
		base = DefaultMarketStreamURL
	}
	u, err := url.Parse(base)
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Path != "" && u.Path != "/") || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return errors.New("binance Options: private stream requires an origin without credentials, path, query or fragment")
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "wss" && !(u.Scheme == "ws" && (host == "localhost" || host == "127.0.0.1" || host == "::1")) {
		return errors.New("binance Options: private stream requires wss outside loopback")
	}
	err = derivws.Raw(ctx, strings.TrimRight(base, "/")+"/private", listenKey, func(frame json.RawMessage) error {
		event, err := decodeUserEvent(frame, listenKey)
		if err != nil {
			return err
		}
		if err := onEvent(event); err != nil {
			return err
		}
		if event.Type == UserEventListenKeyExpired {
			return ErrListenKeyExpired
		}
		return nil
	})
	if err != nil && err != ErrListenKeyExpired && err != context.Canceled && err != context.DeadlineExceeded && strings.Contains(err.Error(), listenKey) {
		return errors.New("binance Options: private WebSocket failed")
	}
	return err
}

func decodeUserEvent(raw json.RawMessage, key string) (UserEvent, error) {
	invalid := errors.New("binance Options: malformed private stream event")
	// Binance distinguishes e/E and t/T. Avoid encoding/json's default
	// case-insensitive field matching, including on future event types.
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil {
		return UserEvent{}, invalid
	}
	if stream, ok := fields["stream"]; ok {
		var name string
		if json.Unmarshal(stream, &name) != nil || name == "" {
			return UserEvent{}, invalid
		}
		raw = fields["data"]
		fields = nil
		if json.Unmarshal(raw, &fields) != nil {
			return UserEvent{}, invalid
		}
	}
	var event UserEvent
	if json.Unmarshal(fields["e"], &event.Type) != nil || event.Type == "" {
		return UserEvent{}, invalid
	}
	for tag, dst := range map[string]*int64{"E": &event.EventTime, "T": &event.TransactionTime} {
		value, ok := fields[tag]
		if !ok {
			continue
		}
		// Binance's pinned Options ListenKeyExpired model declares E as
		// a string, unlike the integer timestamp in business events.
		if tag == "E" && event.Type == UserEventListenKeyExpired && len(value) > 0 && value[0] == '"' {
			var n json.Number
			if json.Unmarshal(value, &n) != nil {
				return UserEvent{}, invalid
			}
			v, err := n.Int64()
			if err != nil {
				return UserEvent{}, invalid
			}
			*dst = v
			continue
		}
		if json.Unmarshal(value, dst) != nil {
			return UserEvent{}, invalid
		}
	}
	if event.Type != UserEventListenKeyExpired {
		if _, ok := fields["listenKey"]; ok || bytes.Contains(raw, []byte(key)) {
			return UserEvent{}, invalid
		}
		event.Raw = raw
	}
	return event, nil
}
