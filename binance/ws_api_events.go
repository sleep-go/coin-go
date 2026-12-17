package binance

import (
	"context"
	"encoding/json"
	"errors"
)

const userDataBuffer = 256

// ErrWSServerShutdown indicates Binance announced a shutdown. A caller should
// connect with a new client, resubscribe and reconcile any pending requests;
// their outcome is unknown and they are never replayed automatically.
var ErrWSServerShutdown = errors.New("binance: WebSocket server shutting down")

// ErrUserDataOverflow terminates a session whose consumer fell behind.
// Reconcile account state and open a fresh client; orders are never replayed.
var ErrUserDataOverflow = errors.New("binance: WebSocket user data buffer full")

// UserDataEvent is a JSON event pushed on a WebSocket API connection.
// Event contains the unmodified inner object, including conditional fields.
type UserDataEvent struct {
	SubscriptionID int64           `json:"subscriptionId"`
	Event          json.RawMessage `json:"event"`
}

// NextUserDataEvent reads one event from any subscription on this client.
// Use one consumer to preserve order. Cancelling ctx only stops this read;
// explicitly unsubscribe or close the client to stop the stream. Read promptly:
// if 256 events are queued, the next event terminates the session rather than
// silently losing updates. Queued events precede the terminal error.
func (c *Client) NextUserDataEvent(ctx context.Context) (UserDataEvent, error) {
	if c.wsAPI == nil {
		return UserDataEvent{}, errors.New("binance: expected a WebSocket API client")
	}
	if err := ctx.Err(); err != nil {
		return UserDataEvent{}, err
	}
	select {
	case <-ctx.Done():
		return UserDataEvent{}, ctx.Err()
	case e, ok := <-c.wsAPI.events:
		if !ok {
			return UserDataEvent{}, c.wsAPI.err
		}
		return e, nil
	}
}
