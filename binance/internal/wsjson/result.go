// Package wsjson decodes Binance JSON WebSocket API reply envelopes.
package wsjson

import (
	"context"
	"fmt"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// Result returns a successful JSON WebSocket result or a typed API error.
func Result[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	var zero T
	if c == nil {
		return zero, fmt.Errorf("binance: WebSocket API client required")
	}
	res, err := binance.WsApiHandler[struct {
		binance.WsApiResponse
		Result *T `json:"result"`
	}](ctx, c, req)
	if err != nil {
		return zero, err
	}
	if res.Error != nil {
		return zero, &apierrors.Error{Status: *res.Error}
	}
	if res.Status != 200 || res.Result == nil {
		return zero, fmt.Errorf("binance: invalid %s response (status %d)", req.Path, res.Status)
	}
	return *res.Result, nil
}
