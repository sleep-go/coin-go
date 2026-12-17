// Package wsapi provides Binance USD-M WebSocket request/response operations.
// It is distinct from the market and user-data event streams.
package wsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/consts"
)

// Client sends requests over one USD-M WebSocket connection. Close it after use.
type Client struct{ transport *binance.Client }

// New constructs an HMAC client; pass empty credentials for public methods.
// The endpoint defaults to Binance USD-M production. Custom and testnet
// endpoints must use /ws-fapi/v1; insecure ws is permitted only on loopback.
func New(apiKey, secret, endpoint string) (*Client, error) {
	if endpoint == "" {
		endpoint = consts.WS_FAPI
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Path != "/ws-fapi/v1" {
		return nil, fmt.Errorf("wsapi: expected a USD-M /ws-fapi/v1 websocket endpoint")
	}
	host := strings.ToLower(u.Hostname())
	if u.Scheme != "wss" && !(u.Scheme == "ws" && (host == "localhost" || host == "127.0.0.1" || host == "::1")) {
		return nil, fmt.Errorf("wsapi: endpoint must use wss outside loopback")
	}
	if strings.HasPrefix(host, "ws-api.") || strings.HasPrefix(host, "ws-dapi.") || strings.HasPrefix(host, "ws-eapi.") {
		return nil, fmt.Errorf("wsapi: endpoint belongs to a different Binance product")
	}
	return &Client{transport: binance.NewWsApiHMACClient(apiKey, secret, endpoint)}, nil
}

// Close closes the connection and cancels pending requests.
func (c *Client) Close() error { return c.transport.Close() }

// Response retains the server status and rate limits alongside the result.
type Response[T any] struct {
	binance.WsApiResponse
	Result T `json:"result"`
}

// APIError reports an exchange error separately from transport errors.
type APIError struct {
	Status  int
	Code    int32
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("USD-M websocket status %d, code %d: %s", e.Status, e.Code, e.Message)
}

type security uint8

const (
	public security = iota
	apiKey
	signed
)

func send[T any](ctx context.Context, c *Client, method string, auth security, params func(*binance.Request)) (*Response[T], error) {
	if c == nil || c.transport == nil {
		return nil, fmt.Errorf("wsapi: construct a client with New")
	}
	if auth != public && c.transport.APIKey == "" {
		return nil, fmt.Errorf("wsapi: missing API key")
	}
	req := (&binance.Request{Path: method}).SetNeedSign(auth == signed)
	if params != nil {
		params(req)
	}
	raw, err := binance.WsApiHandler[Response[json.RawMessage]](ctx, c.transport, req)
	if err != nil {
		return nil, err
	}
	res := &Response[T]{WsApiResponse: raw.WsApiResponse}
	if raw.Error != nil {
		return res, &APIError{Status: raw.Status, Code: raw.Error.Code, Message: raw.Error.Msg}
	}
	if raw.Status < 200 || raw.Status >= 300 {
		return res, &APIError{Status: raw.Status, Message: "unexpected response status"}
	}
	if len(raw.Result) == 0 {
		return res, fmt.Errorf("wsapi: missing result in %s response", method)
	}
	if err := json.Unmarshal(raw.Result, &res.Result); err != nil {
		return res, fmt.Errorf("wsapi: decode %s result: %w", method, err)
	}
	return res, nil
}
