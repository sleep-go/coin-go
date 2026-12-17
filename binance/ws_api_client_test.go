package binance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func testWSAPI(t *testing.T, serve func(*websocket.Conn)) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		serve(conn)
	}))
	t.Cleanup(server.Close)
	client := NewWsApiHMACClient("", "", strings.Replace(server.URL, "http", "ws", 1))
	t.Cleanup(func() { client.Close() })
	return client
}

func TestWSAPIConcurrentResponses(t *testing.T) {
	const count = 24
	c := testWSAPI(t, func(conn *websocket.Conn) {
		msgs := make([]WsReqMsg, count)
		for i := range msgs {
			if err := conn.ReadJSON(&msgs[i]); err != nil {
				return
			}
		}
		for i := count - 1; i >= 0; i-- {
			if err := conn.WriteJSON(msgs[i]); err != nil {
				return
			}
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := make(chan error, count)
	for i := 0; i < count; i++ {
		go func() {
			path := fmt.Sprintf("echo.%d", i)
			resp, err := WsApiHandler[WsReqMsg](ctx, c, &Request{Path: path})
			if err == nil && resp.Method != path {
				err = fmt.Errorf("expected %q, got %q", path, resp.Method)
			}
			results <- err
		}()
	}
	for i := 0; i < count; i++ {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
}

func TestWSAPICancelAndLateResponse(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
	defer stop()
	first, cancel := context.WithCancel(ctx)
	defer cancel()
	c := testWSAPI(t, func(conn *websocket.Conn) {
		var a, b WsReqMsg
		if conn.ReadJSON(&a) != nil {
			return
		}
		cancel()
		if conn.ReadJSON(&b) != nil {
			return
		}
		conn.WriteJSON(a)
		conn.WriteJSON(b)
	})
	req := &Request{Path: "ping"}
	if _, err := c.sendWsApiMsg(first, req); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	if _, err := c.sendWsApiMsg(ctx, req); err != nil {
		t.Fatal(err)
	}
	if len(req.query) != 0 {
		t.Fatal("request mutated")
	}
}

func TestWSAPIDisconnect(t *testing.T) {
	c := testWSAPI(t, func(conn *websocket.Conn) { conn.ReadMessage() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for i := 0; i < 2; i++ {
		if _, err := c.sendWsApiMsg(ctx, &Request{Path: "ping"}); err == nil || ctx.Err() != nil {
			t.Fatalf("expected connection error, got %v", err)
		}
	}
}
func TestWSAPIDialFailure(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	c := NewWsApiHMACClient("", "", strings.Replace(server.URL, "http", "ws", 1))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := c.sendWsApiMsg(ctx, &Request{Path: "ping"}); !errors.Is(err, websocket.ErrBadHandshake) {
		t.Errorf("got %v", err)
	}
	c.Close()
}

func TestWSAPIClosePending(t *testing.T) {
	ready := make(chan struct{})
	c := testWSAPI(t, func(conn *websocket.Conn) {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		close(ready)
		conn.ReadMessage()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := c.sendWsApiMsg(ctx, &Request{Path: "ping"}); result <- err }()
	select {
	case <-ready:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, net.ErrClosed) {
		t.Fatalf("got %v", err)
	}
	c.wsAPI.mu.Lock()
	defer c.wsAPI.mu.Unlock()
	if len(c.ReqResponseMap) != 0 {
		t.Error("pending requests after Close")
	}
}

func TestWSAPISignature(t *testing.T) {
	c := testWSAPI(t, func(conn *websocket.Conn) {
		mt, frame, err := conn.ReadMessage()
		if err != nil {
			return
		}
		// A valid but unrelated response cannot terminate string-ID requests.
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"id":123,"status":200}`))
		_ = conn.WriteMessage(mt, frame)
	})
	c.APIKey, c.SecretKey = "fake-id", "fake-secret"
	c.TimeOffset = 5000
	var logs bytes.Buffer
	c.Debug = true
	c.Logger.SetOutput(&logs)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req := (&Request{Path: "echo"}).SetNeedSign(true).
		SetParam("symbol", "１２３４５６").SetParam("quantity", "0.12000000").
		SetParam("omitZeroBalances", false).SetParam("orderId", int64(9007199254740993)).
		SetParam("signature", "stale")
	type wire struct{ Params map[string]json.RawMessage }
	resp, err := WsApiHandler[wire](ctx, c, req)
	if err != nil {
		t.Fatal(err)
	}
	params := resp.Params
	for k, want := range map[string]string{"quantity": `"0.12000000"`, "recvWindow": "5000", "orderId": "9007199254740993", "omitZeroBalances": "false"} {
		if got := string(params[k]); got != want {
			t.Errorf("%s JSON = %s, want %s", k, got, want)
		}
	}
	var timestamp int64
	if err := json.Unmarshal(params["timestamp"], &timestamp); err != nil || timestamp == 0 {
		t.Fatalf("timestamp is not a JSON integer: %s", params["timestamp"])
	}
	want := signPayload(fmt.Sprintf("apiKey=fake-id&omitZeroBalances=false&orderId=9007199254740993&quantity=0.12000000&recvWindow=5000&symbol=１２３４５６&timestamp=%d", timestamp), c.SecretKey)
	if string(params["signature"]) != `"`+want+`"` || req.query.Get("signature") != "stale" {
		t.Fatal("incorrect or mutated signature")
	}
	if strings.Contains(logs.String(), want) || strings.Contains(logs.String(), c.APIKey) {
		t.Error("credentials in debug logs")
	}
}

func TestWebSocketNumericEncodingIsExplicit(t *testing.T) {
	const quantity = "9007199254740993.00000000000000000100"
	req := (&Request{}).SetParam("quantity", quantity).SetParam("timestamp", int64(1797480000000))
	params, err := wsAPIParams(req.query, req.wsNumberParams)
	if err != nil || params["quantity"] != quantity || params["timestamp"] != json.Number("1797480000000") {
		t.Fatalf("defaults changed: %v, %v", params, err)
	}
	if err := req.SetWSNumberParam("quantity", json.Number(quantity)); err != nil {
		t.Fatal(err)
	}
	params, err = wsAPIParams(req.query, req.wsNumberParams)
	if err != nil || params["quantity"] != json.Number(quantity) || wsSignaturePayload(req.query) != "quantity="+quantity+"&timestamp=1797480000000" {
		t.Fatalf("override lost numeric spelling or signing payload: %v, %v", params, err)
	}
	for _, invalid := range []json.Number{"", "01", "null", "NaN", `"1"`} {
		if err := req.SetWSNumberParam("quantity", invalid); err == nil || req.query.Get("quantity") != quantity {
			t.Errorf("invalid number %q accepted or mutated request", invalid)
		}
	}
	req.Reset().SetParam("quantity", quantity)
	params, err = wsAPIParams(req.query, req.wsNumberParams)
	if err != nil || params["quantity"] != quantity {
		t.Fatalf("reset retained override: %v, %v", params, err)
	}
}
