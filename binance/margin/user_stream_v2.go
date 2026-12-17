package margin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const v2ListenKeyPath = "/sapi/v2/margin/listen-key"

// UserDataStreamV2 identifies a dedicated margin stream. The listen key is
// confidential; fmt formatting redacts it.
type UserDataStreamV2 struct {
	ListenKey string `json:"listenKey"`
}

func (UserDataStreamV2) String() string     { return "margin.UserDataStreamV2{redacted}" }
func (k UserDataStreamV2) GoString() string { return k.String() }

// StreamURL returns the production WebSocket Streams address for the dedicated
// stream. The address contains the listen key; do not log it. This is not a
// WebSocket API address and does not use SubscribeListenToken.
func (k UserDataStreamV2) StreamURL() string {
	return "wss://fstream.binance.com/private/ws/" + url.PathEscape(k.ListenKey)
}

// StartUserDataStreamV2 starts the dedicated margin user-data stream.
// Binance documents this path for both existing and migrated/new accounts.
// The three v2 lifecycle calls require only the API key header: no signature,
// timestamp, listenKey argument or account selector is sent.
func StartUserDataStreamV2(ctx context.Context, c *binance.Client) (*UserDataStreamV2, error) {
	if strings.TrimSpace(c.APIKey) == "" {
		return nil, fmt.Errorf("binance margin: API key is required for v2 user data stream")
	}
	out, err := query[*UserDataStreamV2](ctx, c, &binance.Request{Method: http.MethodPost, Path: v2ListenKeyPath})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out.ListenKey) == "" {
		return nil, fmt.Errorf("binance margin: missing v2 user data stream listen key")
	}
	return out, nil
}

// KeepaliveUserDataStreamV2 extends the current stream's validity by one hour.
// Call it before expiry using the same API key. There is no background renewal.
func KeepaliveUserDataStreamV2(ctx context.Context, c *binance.Client) error {
	return updateUserDataStreamV2(ctx, c, http.MethodPut)
}

// CloseUserDataStreamV2 closes the current stream using the same API key.
// Binance sends eventStreamTerminated to the WebSocket on successful closure.
func CloseUserDataStreamV2(ctx context.Context, c *binance.Client) error {
	return updateUserDataStreamV2(ctx, c, http.MethodDelete)
}

func updateUserDataStreamV2(ctx context.Context, c *binance.Client, method string) error {
	if strings.TrimSpace(c.APIKey) == "" {
		return fmt.Errorf("binance margin: API key is required for v2 user data stream")
	}
	resp, err := send(ctx, c, &binance.Request{Method: method, Path: v2ListenKeyPath})
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, err = utils.ParseHttpResponse[struct{}](resp)
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}
