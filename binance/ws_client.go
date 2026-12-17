package binance

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/consts"
)

type RateLimits struct {
	RateLimitType string `json:"rateLimitType"`
	Interval      string `json:"interval"`
	IntervalNum   int    `json:"intervalNum"`
	Limit         int    `json:"limit"`
	Count         int    `json:"count"`
}
type messageHandler func(messageType int, msg []byte)
type ErrorHandler func(messageType int, err error)

type Handler[T any] func(event T)

func NewWsClient(isCombined, isFast bool, baseURL ...string) *Client {
	// 将默认基本 URL 设置为生产 WS URL
	url := consts.WS_STREAM
	if len(baseURL) > 0 {
		url = baseURL[0]
	}
	// 根据客户端是否用于组合流附加到 baseURL
	if isCombined {
		url += "/stream?streams="
	} else {
		url += "/ws/"
	}
	return &Client{
		BaseURL:    url,
		IsCombined: isCombined,
		IsFast:     isFast,
		Logger:     log.New(LogLevel, "[INFO] ", log.LstdFlags),
		dialer: &websocket.Dialer{
			Proxy:             http.ProxyFromEnvironment,
			HandshakeTimeout:  45 * time.Second,
			EnableCompression: false,
		},
	}
}

func (c *Client) Serve(endpoint string, handler messageHandler, exception ErrorHandler) error {
	dialer := c.dialer
	if dialer == nil {
		dialer = websocket.DefaultDialer
	}
	conn, _, err := dialer.Dial(endpoint, nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetReadLimit(655350)
	if !c.conn.CompareAndSwap(nil, conn) {
		return errors.New("websocket: stream client already serving a connection")
	}
	defer c.conn.CompareAndSwap(conn, nil)

	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt)
	defer signal.Stop(stopCh)

	// Install the handler before the first read. Only the reader updates deadlines.
	const timeout = time.Minute
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(timeout))
	})
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return err
	}
	done := make(chan struct{})
	defer func() {
		if done != nil {
			close(done)
		}
	}()
	stopped := make(chan error, 1)
	go func(done <-chan struct{}) {
		stopped <- streamHeartbeat(conn, timeout/2, done, stopCh)
		conn.Close()
	}(done)
	for {
		mt, message, err := conn.ReadMessage()
		if err != nil {
			close(done)
			done = nil
			if writeErr := <-stopped; writeErr != nil && !errors.Is(writeErr, net.ErrClosed) && !errors.Is(writeErr, websocket.ErrCloseSent) {
				if exception != nil {
					exception(websocket.CloseMessage, writeErr)
				}
				return writeErr
			}
			if exception != nil {
				exception(mt, err)
			} else if !errors.Is(err, net.ErrClosed) && !websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				return err
			}
			return nil
		}
		if handler != nil {
			handler(mt, message)
		}
	}
}

func streamHeartbeat(conn *websocket.Conn, interval time.Duration, done <-chan struct{}, stop <-chan os.Signal) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second)); err != nil {
			return err
		}
		select {
		case <-done:
			return nil
		case <-stop:
			return conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
		case <-ticker.C:
		}
	}
}

func (c *Client) Close() error {
	if c.wsAPI != nil {
		return c.closeWSAPI(net.ErrClosed)
	}
	if conn := c.conn.Swap(nil); conn != nil {
		return conn.Close()
	}
	return nil
}

type WsReqMsg struct {
	Id     string `json:"id"`
	Method string `json:"method"`
	Params any    `json:"params"`
}

func WsHandler[T any](c *Client, endpoint string, handler Handler[T], exception ErrorHandler) error {
	h := func(mt int, msg []byte) {
		var event *T
		err := json.Unmarshal(msg, &event)
		if err == nil && event == nil {
			err = errors.New("websocket: null event")
		}
		if err != nil {
			if exception != nil {
				exception(mt, err)
			}
			return
		}
		if handler != nil {
			handler(*event)
		}
	}
	return c.Serve(endpoint, h, exception)
}
