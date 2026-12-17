package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/consts"
	"github.com/sleep-go/coin-go/pkg/errors"
)

type WsApi[T any] interface {
	Send(ctx context.Context) (T, error)
}
type WsApiResponse struct {
	Id         string         `json:"id"`
	Status     int            `json:"status"`
	Error      *errors.Status `json:"error"`
	RateLimits []RateLimits   `json:"rateLimits"`
}

// wsAPIState owns one connection. A failed write or disconnected session is
// terminal: retrying a submitted request could duplicate a trade.
type wsAPIState struct {
	events   chan UserDataEvent
	writer   chan struct{}
	mu       sync.Mutex // protects conn, err, shutdown and Client.ReqResponseMap
	conn     *websocket.Conn
	err      error
	shutdown *ShutdownNotice
}

// WebSocket API clients dial on first use so the caller receives handshake errors.
func NewWsApiHMACClient(apiKey, secretKey string, baseURL ...string) *Client {
	endpoint := consts.WS_API2
	if len(baseURL) > 0 {
		endpoint = baseURL[0]
	}
	prefix := "[INFO] "
	if LogLevel == os.Stderr {
		prefix = "[ERROR] "
	}
	return &Client{
		BaseURL:        endpoint,
		APIKey:         apiKey,
		SecretKey:      secretKey,
		Logger:         log.New(LogLevel, prefix, log.LstdFlags),
		dialer:         &websocket.Dialer{Proxy: http.ProxyFromEnvironment, HandshakeTimeout: 45 * time.Second},
		wsAPI:          &wsAPIState{writer: make(chan struct{}, 1), events: make(chan UserDataEvent, userDataBuffer)},
		ReqResponseMap: make(map[string]chan []byte),
	}
}

func NewWsApiRSAClient(apiKey, privateKeyPath string, baseURL ...string) *Client {
	key, err := loadRsaPrivateKey(privateKeyPath)
	if err != nil {
		panic(err)
	}
	c := NewWsApiHMACClient(apiKey, "", baseURL...)
	c.PrivateKey = key
	return c
}

func NewWsApiED25519Client(apiKey, privateKeyPath string, baseURL ...string) *Client {
	key, err := loadED25519PrivateKey(privateKeyPath)
	if err != nil {
		panic(err)
	}
	c := NewWsApiHMACClient(apiKey, "", baseURL...)
	c.PrivateKey = key
	return c
}

func (c *Client) closeWSAPI(err error) error {
	return c.finishWSAPI(err, nil)
}

func (c *Client) finishWSAPI(err error, shutdown *ShutdownNotice) error {
	s := c.wsAPI
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return nil
	}
	s.err = err
	s.shutdown = shutdown
	close(s.events)
	for id, ch := range c.ReqResponseMap {
		delete(c.ReqResponseMap, id)
		close(ch)
	}
	conn := s.conn
	s.mu.Unlock()
	if conn != nil {
		return conn.Close()
	}
	return nil
}

func (c *Client) readWSAPI(conn *websocket.Conn) {
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			c.closeWSAPI(err)
			return
		}
		var response struct {
			Id             json.RawMessage `json:"id"`
			SubscriptionID *int64          `json:"subscriptionId"`
			Event          json.RawMessage `json:"event"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			c.closeWSAPI(err)
			return
		}
		if response.SubscriptionID != nil && len(response.Event) != 0 {
			s := c.wsAPI
			s.mu.Lock()
			if s.err != nil {
				s.mu.Unlock()
				return
			}
			select {
			case s.events <- UserDataEvent{SubscriptionID: *response.SubscriptionID, Event: response.Event}:
				s.mu.Unlock()
			default:
				s.mu.Unlock()
				c.closeWSAPI(ErrUserDataOverflow)
				return
			}
			continue
		}
		// Connection notices are not account events and have no subscription ID.
		if len(response.Id) == 0 && len(response.Event) > 0 {
			var event struct {
				Type         string `json:"e"`
				EventTime    int64  `json:"E"`
				ShutdownTime *int64 `json:"T"`
			}
			if json.Unmarshal(response.Event, &event) == nil && event.Type == "serverShutdown" {
				c.finishWSAPI(ErrWSServerShutdown, &ShutdownNotice{EventTime: event.EventTime, ShutdownTime: event.ShutdownTime})
				return
			}
		}
		// Unsolicited events and server errors may carry no ID or a
		// different ID type. This client only issues string IDs.
		var id string
		if json.Unmarshal(response.Id, &id) != nil || id == "" {
			continue
		}
		c.wsAPI.mu.Lock()
		if ch := c.ReqResponseMap[id]; ch != nil {
			delete(c.ReqResponseMap, id)
			ch <- data
		}
		c.wsAPI.mu.Unlock()
	}
}

func (c *Client) writeWSAPI(ctx context.Context, req *Request, msg *WsReqMsg, ch chan []byte) error {
	s := c.wsAPI
	select {
	case s.writer <- struct{}{}:
		defer func() { <-s.writer }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	conn, err := s.conn, s.err
	s.mu.Unlock()
	if err != nil {
		return err
	}
	if conn == nil {
		conn, _, err = c.dialer.DialContext(ctx, c.BaseURL, nil)
		if err != nil {
			return err
		}
		conn.SetReadLimit(655350)
		s.mu.Lock()
		if s.err != nil {
			s.mu.Unlock()
			conn.Close()
			return s.err
		}
		s.conn = conn
		go c.readWSAPI(conn)
		s.mu.Unlock()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Sign only after dialing and waiting for other writers.
	r := *req
	r.query = maps.Clone(req.query)
	if r.needSign || r.Path == "userDataStream.start" || r.Path == "userDataStream.ping" || r.Path == "userDataStream.stop" {
		r.SetParam("apiKey", c.APIKey)
	}
	if r.needSign {
		r.query.Del("signature")
		r.SetOptionalParam("recvWindow", c.TimeOffset)
		r.SetParam("timestamp", time.Now().UnixMilli())
		var key any = c.PrivateKey
		if c.SecretKey != "" {
			key = c.SecretKey
		}
		signature := signPayload(wsSignaturePayload(r.query), key)
		if signature == "" {
			return fmt.Errorf("WebSocket signing failed")
		}
		r.SetParam("signature", signature)
	}
	params, err := wsAPIParams(r.query, r.wsNumberParams)
	if err != nil {
		return err
	}
	msg.Params = params
	frame, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	c.Debugf("ws: method=%s id=%s", msg.Method, msg.Id)
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return s.err
	}
	// Register first, even when the server can reply before WriteJSON returns.
	c.ReqResponseMap[msg.Id] = ch
	s.mu.Unlock()
	deadline, _ := ctx.Deadline()
	conn.SetWriteDeadline(deadline)
	if err := conn.WriteMessage(websocket.TextMessage, frame); err != nil {
		c.closeWSAPI(err)
		return err
	}
	return nil
}

// Binance signs the sorted, literal UTF-8 values, not URL-encoded values.
func wsSignaturePayload(query map[string][]string) string {
	keys := make([]string, 0, len(query))
	for k, v := range query {
		if len(v) > 0 {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(query[k][0])
	}
	return b.String()
}

// Request stores REST parameters as strings. Convert known Binance WebSocket
// fields using their wire types; never infer a type for arbitrary strings.
func wsAPIParams(query map[string][]string, numberParams map[string]struct{}) (map[string]any, error) {
	params := make(map[string]any, len(query))
	for k, v := range query {
		if len(v) == 0 {
			continue
		}
		value := v[0]
		if _, numeric := numberParams[k]; numeric {
			params[k] = json.Number(value)
			continue
		}
		switch k {
		case "omitZeroBalances", "computeCommissionRates", "returnRateLimits", "showPermissionSets":
			if value != "true" && value != "false" {
				return nil, fmt.Errorf("invalid WebSocket boolean parameter %q", k)
			}
			params[k] = value == "true"
		case "timestamp", "recvWindow", "subscriptionId", "limit", "startTime", "endTime",
			"fromId", "fromExecutionId", "orderId", "orderListId", "cancelOrderId", "algoId", "modifyId", "goodTillDate",
			"preventedMatchId", "fromPreventedMatchId",
			"strategyId", "strategyType", "trailingDelta",
			"aboveStrategyId", "aboveStrategyType", "aboveTrailingDelta",
			"belowStrategyId", "belowStrategyType", "belowTrailingDelta",
			"pendingStrategyId", "pendingStrategyType", "pendingTrailingDelta",
			"pendingAboveStrategyId", "pendingAboveStrategyType", "pendingAboveTrailingDelta",
			"pendingBelowStrategyId", "pendingBelowStrategyType", "pendingBelowTrailingDelta",
			"workingStrategyId", "workingStrategyType":
			if k != "recvWindow" {
				if _, err := strconv.ParseInt(value, 10, 64); err != nil {
					return nil, fmt.Errorf("invalid WebSocket integer parameter %q", k)
				}
			}
			// Preserve integer precision and decimal formatting on the wire.
			params[k] = json.Number(value)
		case "filter":
			if !json.Valid([]byte(value)) || !strings.HasPrefix(value, "{") {
				return nil, fmt.Errorf("invalid WebSocket subscription filter")
			}
			params[k] = json.RawMessage(value)
		case "symbols", "permissions":
			var symbols []string
			if json.Unmarshal([]byte(value), &symbols) != nil || symbols == nil {
				return nil, fmt.Errorf("invalid WebSocket array parameter %q", k)
			}
			params[k] = symbols
		default:
			params[k] = value
		}
	}
	return params, nil
}

func (c *Client) sendWsApiMsg(ctx context.Context, req *Request) ([]byte, error) {
	if c.wsAPI == nil {
		return nil, fmt.Errorf("expected a WebSocket API client")
	}
	if req.needSign && c.SecretKey == "" && c.PrivateKey == nil {
		return nil, fmt.Errorf("missing WebSocket signing key")
	}
	msg := &WsReqMsg{Id: uuid.New().String(), Method: req.Path}
	ch := make(chan []byte, 1)
	if err := c.writeWSAPI(ctx, req, msg, ch); err != nil {
		return nil, err
	}
	select {
	case response, ok := <-ch:
		if !ok {
			return nil, c.wsAPI.err
		}
		return response, nil
	case <-ctx.Done():
		c.wsAPI.mu.Lock()
		delete(c.ReqResponseMap, msg.Id)
		c.wsAPI.mu.Unlock()
		return nil, ctx.Err()
	}
}

func WsApiHandler[T any](ctx context.Context, c *Client, r *Request) (res T, err error) {
	msg, err := c.sendWsApiMsg(ctx, r)
	if err != nil {
		return res, err
	}
	err = json.Unmarshal(msg, &res)
	if err != nil {
		return res, err
	}
	return res, nil
}
