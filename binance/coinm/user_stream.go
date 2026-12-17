package coinm

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// ErrListenKeyExpired is returned after the exchange's expiration event has
// been delivered to the handler. The caller must acquire a new listen key.
var ErrListenKeyExpired = errors.New("binance COIN-M: listen key expired")

// UserEventType identifies a private stream frame. Unknown event types are
// forwarded as well, so newer server events are not discarded.
type UserEventType string

const (
	UserEventAccountConfigUpdate           UserEventType = "ACCOUNT_CONFIG_UPDATE"
	UserEventAccountUpdate                 UserEventType = "ACCOUNT_UPDATE"
	UserEventAlgoUpdate                    UserEventType = "ALGO_UPDATE"
	UserEventConditionalOrderTriggerReject UserEventType = "CONDITIONAL_ORDER_TRIGGER_REJECT"
	UserEventGridUpdate                    UserEventType = "GRID_UPDATE" // Deprecated by Binance; decoded for compatibility.
	UserEventListenKeyExpired              UserEventType = "listenKeyExpired"
	UserEventMarginCall                    UserEventType = "MARGIN_CALL"
	UserEventOrderTradeUpdate              UserEventType = "ORDER_TRADE_UPDATE"
	UserEventStrategyUpdate                UserEventType = "STRATEGY_UPDATE"
)

// UserEvent is a private COIN-M event with engine and event timestamps in
// Unix milliseconds. TransactionTime is zero when omitted by the server.
// Raw preserves the complete JSON, including fields introduced by Binance.
// Do not log Raw: it can contain private account data or a listen key.
type UserEvent struct {
	Type            UserEventType
	EventTime       int64
	TransactionTime int64
	Raw             json.RawMessage
}

// UserDataStreams opens COIN-M private event connections using listen keys.
// The zero value uses wss://dstream.binance.com. Set BaseURL to an alternate
// origin only if it is trusted to receive the key.
type UserDataStreams struct{ BaseURL string }

// Receive connects once to /ws/<listenKey>. The caller owns the key and its
// keepalive lifecycle; Receive does not place orders, request a key, reconnect,
// or invalidate a shared key on cancellation. The handler runs in wire order,
// and returning an error stops the connection.
func (s UserDataStreams) Receive(ctx context.Context, listenKey string, onEvent func(UserEvent) error) error {
	if ctx == nil || onEvent == nil {
		return errors.New("binance COIN-M: context and private stream handler required")
	}
	if listenKey == "" || strings.ContainsFunc(listenKey, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) {
		return errors.New("binance COIN-M: invalid listen key")
	}
	base := s.BaseURL
	if base == "" {
		base = DefaultMarketStreamURL
	}
	if err := validatePrivateOrigin(base); err != nil {
		return err
	}
	err := derivws.Raw(ctx, base, listenKey, func(raw json.RawMessage) error {
		var header struct {
			Type            UserEventType `json:"e"`
			EventTime       int64         `json:"E"`
			TransactionTime int64         `json:"T"`
		}
		if err := json.Unmarshal(raw, &header); err != nil {
			return errors.New("binance COIN-M: malformed private event header")
		}
		if header.Type == "" {
			return errors.New("binance COIN-M: missing private event type")
		}
		if err := onEvent(UserEvent{Type: header.Type, EventTime: header.EventTime, TransactionTime: header.TransactionTime, Raw: raw}); err != nil {
			return err
		}
		if header.Type == UserEventListenKeyExpired {
			return ErrListenKeyExpired
		}
		return nil
	})
	if err != nil && !errors.Is(err, ErrListenKeyExpired) && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) && strings.Contains(err.Error(), listenKey) {
		return errors.New("binance COIN-M: private WebSocket failed")
	}
	return err
}

func validatePrivateOrigin(base string) error {
	u, err := url.Parse(base)
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Path != "" && u.Path != "/") || u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return errors.New("binance COIN-M: private WebSocket requires an origin without credentials, query, fragment or path")
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "wss" && !(u.Scheme == "ws" && (host == "localhost" || host == "127.0.0.1" || host == "::1")) {
		return errors.New("binance COIN-M: private WebSocket requires wss outside loopback")
	}
	return nil
}
