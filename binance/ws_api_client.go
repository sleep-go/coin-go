package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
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
	writer chan struct{}
	mu     sync.Mutex // protects conn, err and Client.ReqResponseMap
	conn   *websocket.Conn
	err    error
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
		wsAPI:          &wsAPIState{writer: make(chan struct{}, 1)},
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
	s := c.wsAPI
	s.mu.Lock()
	if s.err != nil {
		s.mu.Unlock()
		return nil
	}
	s.err = err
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
			Id string `json:"id"`
		}
		if err := json.Unmarshal(data, &response); err != nil {
			c.closeWSAPI(err)
			return
		}
		c.wsAPI.mu.Lock()
		if ch := c.ReqResponseMap[response.Id]; ch != nil {
			delete(c.ReqResponseMap, response.Id)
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
	r.SetParam("apiKey", c.APIKey)
	if r.needSign {
		r.query.Del("signature")
		r.SetOptionalParam("recvWindow", c.TimeOffset)
		r.SetParam("timestamp", time.Now().UnixMilli())
		var key any = c.PrivateKey
		if c.SecretKey != "" {
			key = c.SecretKey
		}
		signature := signPayload(r.query.Encode(), key)
		if signature == "" {
			return fmt.Errorf("WebSocket signing failed")
		}
		r.SetParam("signature", signature)
	}
	params := make(map[string]any, len(r.query))
	for k, v := range r.query {
		params[k] = v[0]
	}
	msg.Params = params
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
	if err := conn.WriteJSON(msg); err != nil {
		c.closeWSAPI(err)
		return err
	}
	return nil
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
