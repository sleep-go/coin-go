// Package derivrest owns the HTTP conventions shared by COIN-M and Options.
package derivrest

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

type Auth uint8

const (
	Public Auth = iota
	APIKey
	Signed
)

// Call uses the configured transport once; credential-free calls never need
// access to the signer's fields. Do not copy the client's atomic WS state.
func Call[T any](ctx context.Context, c *binance.Client, req *binance.Request, auth Auth) (out T, err error) {
	if c == nil || c.HTTPClient == nil {
		return out, fmt.Errorf("binance: missing derivatives HTTP client")
	}
	switch auth {
	case Public:
		c = &binance.Client{BaseURL: c.BaseURL, HTTPClient: c.HTTPClient}
	case APIKey, Signed:
		if c.APIKey == "" {
			return out, fmt.Errorf("binance: API key required for %s", req.Path)
		}
		req.SetNeedSign(auth == Signed)
	default:
		return out, fmt.Errorf("binance: unknown authorization mode")
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return out, err
	}
	if _, empty := any(out).(struct{}); empty && resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices {
		// Connectivity checks may send {}; closing a stream may return no body.
		reader := bufio.NewReader(resp.Body)
		if _, err := reader.Peek(1); err == io.EOF {
			resp.Body.Close()
			return out, nil
		}
		resp.Body = struct {
			io.Reader
			io.Closer
		}{reader, resp.Body}
	}
	return utils.ParseHttpResponse[T](resp)
}
