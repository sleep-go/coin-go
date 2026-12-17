// Package derivws implements single-connection Binance JSON market streams.
package derivws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/gorilla/websocket"
)

// Symbol lowercases a Binance market identifier without allowing URL delimiters.
func Symbol(symbol string) (string, error) {
	if symbol == "" || strings.HasPrefix(symbol, ".") || strings.Contains(symbol, "..") || strings.IndexFunc(symbol, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' && r != '.'
	}) >= 0 {
		return "", errors.New("binance stream: invalid symbol")
	}
	return strings.ToLower(symbol), nil
}

// Raw connects to a single named stream whose payload has no combined envelope.
func Raw[T any](ctx context.Context, base, name string, handle func(T) error) error {
	if !validName(name) {
		return errors.New("binance stream: invalid stream name")
	}
	return run(ctx, base, "/ws/"+name, "", handle)
}

// Combined connects once and keeps the server's per-event stream name.
func Combined[T any](ctx context.Context, base string, names []string, max int, handle func(T) error) error {
	if len(names) == 0 || len(names) > max {
		return fmt.Errorf("binance stream: expected between 1 and %d stream names", max)
	}
	for _, name := range names {
		if !validName(name) {
			return errors.New("binance stream: invalid stream name")
		}
	}
	return run(ctx, base, "/stream", "streams="+strings.Join(names, "/"), handle)
}

func validName(name string) bool {
	return name != "" && !strings.HasPrefix(name, ".") && !strings.Contains(name, "..") && strings.IndexFunc(name, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-.!@", r)
	}) == -1
}

func run[T any](ctx context.Context, base, path, query string, handle func(T) error) error {
	if ctx == nil || handle == nil {
		return errors.New("binance stream: context and handler are required")
	}
	endpoint, err := url.Parse(base)
	if err != nil || (endpoint.Scheme != "ws" && endpoint.Scheme != "wss") || endpoint.Hostname() == "" ||
		endpoint.User != nil || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" || strings.Contains(base, "#") {
		return errors.New("binance stream: expected a ws or wss base URL without credentials, query or fragment")
	}
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + path
	endpoint.RawPath = ""
	endpoint.RawPath = strings.ReplaceAll(endpoint.EscapedPath(), "%21", "!")
	if query != "" {
		// Preserve Binance's literal / delimiters and @ stream separators.
		endpoint.RawQuery = strings.ReplaceAll((&url.URL{Path: query}).EscapedPath(), "%21", "!")
	}

	ctx, cancel := context.WithTimeout(ctx, 24*time.Hour)
	defer cancel()
	conn, response, err := websocket.DefaultDialer.DialContext(ctx, endpoint.String(), nil)
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("binance stream: connect: %w", err)
	}
	defer conn.Close()

	// Closing the connection unblocks ReadMessage on context cancellation.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	conn.SetReadLimit(8 << 20)
	for ctx.Err() == nil {
		kind, raw, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				return nil
			}
			return fmt.Errorf("binance stream: read: %w", err)
		}
		if ctx.Err() != nil {
			break
		}
		raw = bytes.TrimSpace(raw)
		if kind != websocket.TextMessage || bytes.Equal(raw, []byte("null")) {
			return errors.New("binance stream: expected a non-null JSON text message")
		}
		if len(raw) > 0 && raw[0] == '{' {
			var server struct {
				Code  *int   `json:"code"`
				Msg   string `json:"msg"`
				Error *struct {
					Code int    `json:"code"`
					Msg  string `json:"msg"`
				} `json:"error"`
			}
			if json.Unmarshal(raw, &server) == nil {
				if server.Error != nil {
					return fmt.Errorf("binance stream: server error %d: %s", server.Error.Code, server.Error.Msg)
				}
				if server.Code != nil && *server.Code != 0 {
					return fmt.Errorf("binance stream: server error %d: %s", *server.Code, server.Msg)
				}
			}
		}
		var event T
		if err := json.Unmarshal(raw, &event); err != nil {
			return fmt.Errorf("binance stream: decode: %w", err)
		}
		if err := handle(event); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// Kline is the nested candlestick payload shared by the derivatives feeds.
type Kline struct {
	OpenTime            int64  `json:"t"`
	CloseTime           int64  `json:"T"`
	Symbol              string `json:"s"`
	Interval            string `json:"i"`
	FirstTradeID        int64  `json:"f"`
	LastTradeID         int64  `json:"L"`
	Open                string `json:"o"`
	Close               string `json:"c"`
	High                string `json:"h"`
	Low                 string `json:"l"`
	Volume              string `json:"v"`
	TradeCount          int64  `json:"n"`
	Closed              bool   `json:"x"`
	QuoteVolume         string `json:"q"`
	TakerBuyVolume      string `json:"V"`
	TakerBuyQuoteVolume string `json:"Q"`
}

// KlineEvent carries a contract or pair candle. Which identifiers are set
// depends on the subscribed stream family.
type KlineEvent struct {
	Event        string `json:"e"`
	EventTime    int64  `json:"E"`
	Symbol       string `json:"s"`
	Pair         string `json:"ps"`
	ContractType string `json:"ct"`
	Kline        Kline  `json:"k"`
}

// ValidInterval reports whether s is one of the supported candle periods.
func ValidInterval(s string) bool {
	switch s {
	case "1m", "3m", "5m", "15m", "30m", "1h", "2h", "4h", "6h", "8h", "12h", "1d", "3d", "1w", "1M":
		return true
	}
	return false
}
