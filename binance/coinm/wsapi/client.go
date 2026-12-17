// Package wsapi exposes the Binance COIN-M request/response WebSocket API.
// It is separate from market data and private event streams.
package wsapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// DefaultEndpoint addresses the Binance COIN-M request/response server.
const DefaultEndpoint = "wss://ws-dapi.binance.com/ws-dapi/v1"

// Client sends requests over a lazily connected WebSocket. It does not
// automatically reconnect or retry writes. Close it after use.
type Client struct{ transport *binance.Client }

// New configures an HMAC client. An empty endpoint uses DefaultEndpoint.
// Insecure ws is permitted only for loopback tests.
func New(apiKey, secret, endpoint string) (*Client, error) {
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "/ws-dapi/v1" || u.RawQuery != "" || u.ForceQuery || strings.Contains(endpoint, "#") {
		return nil, fmt.Errorf("coinm wsapi: expected /ws-dapi/v1 endpoint without credentials, query or fragment")
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "wss" && !(u.Scheme == "ws" && (host == "localhost" || host == "127.0.0.1" || host == "::1")) {
		return nil, fmt.Errorf("coinm wsapi: endpoint must use wss outside loopback")
	}
	if strings.HasPrefix(host, "ws-api.") || strings.HasPrefix(host, "ws-fapi.") || strings.HasPrefix(host, "ws-eapi.") {
		return nil, fmt.Errorf("coinm wsapi: endpoint belongs to a different Binance product")
	}
	return &Client{transport: binance.NewWsApiHMACClient(apiKey, secret, endpoint)}, nil
}

// Close closes the connection and releases pending requests.
func (c *Client) Close() error {
	if c == nil || c.transport == nil {
		return nil
	}
	return c.transport.Close()
}

// Response preserves Binance's status and rate-limit metadata.
type Response[T any] struct {
	binance.WsApiResponse
	Result T `json:"result"`
}

// APIError reports an exchange-side response error, not a transport failure.
type APIError struct {
	Status  int
	Code    int32
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("COIN-M websocket status %d, code %d: %s", e.Status, e.Code, e.Message)
}

func send[T any](ctx context.Context, c *Client, method string, signed bool, params any, wsNumberFields ...string) (*Response[T], error) {
	if ctx == nil || c == nil || c.transport == nil {
		return nil, fmt.Errorf("coinm wsapi: context and constructed client required")
	}
	if strings.TrimSpace(c.transport.APIKey) == "" {
		return nil, fmt.Errorf("coinm wsapi: missing API key")
	}
	req := (&binance.Request{Path: method}).SetNeedSign(signed)
	if params != nil {
		if err := setParams(req, params, wsNumberFields); err != nil {
			return nil, err
		}
	}
	raw, err := binance.WsApiHandler[Response[json.RawMessage]](ctx, c.transport, req)
	if err != nil {
		return nil, err
	}
	result := &Response[T]{WsApiResponse: raw.WsApiResponse}
	if raw.Error != nil {
		return result, &APIError{Status: raw.Status, Code: raw.Error.Code, Message: raw.Error.Msg}
	}
	if raw.Status < 200 || raw.Status >= 300 {
		return result, &APIError{Status: raw.Status, Message: "unexpected response status"}
	}
	if len(raw.Result) == 0 || bytes.Equal(bytes.TrimSpace(raw.Result), []byte("null")) {
		return result, fmt.Errorf("coinm wsapi: missing result for %s", method)
	}
	if err = json.Unmarshal(raw.Result, &result.Result); err != nil {
		return result, fmt.Errorf("coinm wsapi: decode %s result: %w", method, err)
	}
	return result, nil
}

// Preserve integers and decimal strings when bridging typed, tagged request
// fields to the common WebSocket request builder.
func setParams(req *binance.Request, params any, wsNumberFields []string) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var p map[string]any
	if err := dec.Decode(&p); err != nil {
		return err
	}
	for k, v := range p {
		if slices.Contains(wsNumberFields, k) {
			if err := req.SetWSNumberParam(k, json.Number(fmt.Sprint(v))); err != nil {
				return err
			}
			continue
		}
		switch v.(type) {
		case string, json.Number, bool:
			req.SetParam(k, v)
		default:
			return fmt.Errorf("coinm wsapi: unsupported parameter type for %s", k)
		}
	}
	return nil
}
