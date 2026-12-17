package stream

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ListenKey contains the USDⓈ-M listen key result.
type ListenKey struct {
	ListenKey string `json:"listenKey"`
}

// CloseResponse contains the USDⓈ-M close response result.
type CloseResponse struct {
}

// Start creates a USDⓈ-M futures user stream using API-key authentication.
func Start(ctx context.Context, c *binance.Client) (*ListenKey, error) {
	req := &binance.Request{Method: http.MethodPost, Path: "/fapi/v1/listenKey"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ListenKey](resp)
}

// KeepAlive extends the active USDⓈ-M user stream.
func KeepAlive(ctx context.Context, c *binance.Client) (*ListenKey, error) {
	req := &binance.Request{Method: http.MethodPut, Path: "/fapi/v1/listenKey"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ListenKey](resp)
}

// Close closes the active USDⓈ-M user stream.
func Close(ctx context.Context, c *binance.Client) (*CloseResponse, error) {
	req := &binance.Request{Method: http.MethodDelete, Path: "/fapi/v1/listenKey"}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*CloseResponse](resp)
}
