package wsapi_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/coinm"
	"github.com/sleep-go/coin-go/binance/coinm/wsapi"
)

type wireRequest struct {
	ID     string                     `json:"id"`
	Method string                     `json:"method"`
	Params map[string]json.RawMessage `json:"params"`
}

func TestCOINMWebSocketCatalog(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id := int64(9007199254740993)
	clientID := "abc:/保留"
	const price = "58296.410000000000000001"
	const symbol = "BTCUSD_PERP"
	const contracts = "9007199254740993.00000000000000000100"

	cases := []struct {
		method, result string
		params         map[string]string
		call           func(*testing.T, *wsapi.Client)
	}{
		{method: "account.status", result: `{"canTrade":true,"positions":[{"symbol":"BTCUSD_PERP","isolatedWallet":"0.1110001","entryPrice":"100.00"}]}`, params: map[string]string{}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.Account(ctx)
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || !got.Result.CanTrade || len(got.Result.Positions) != 1 || got.Result.Positions[0].IsolatedWallet != "0.1110001" || got.Result.Positions[0].EntryPrice != "100.00" {
				t.Fatalf("account.status: result=%+v error=%v", got, err)
			}
		}},
		{method: "account.balance", result: `[{"asset":"BTC","balance":"0.0010000000000000001"}]`, params: map[string]string{}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.Balances(ctx)
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || len(got.Result) != 1 || got.Result[0].Balance != "0.0010000000000000001" {
				t.Fatalf("account.balance: result=%+v error=%v", got, err)
			}
		}},
		{method: "account.position", result: `[{"symbol":"BTCUSD_PERP","notionalValue":"12.100","isolatedWallet":"0.10001","unRealizedProfit":"-0.001"}]`, params: map[string]string{"marginAsset": `"BTC"`, "pair": `"BTCUSD"`}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.Positions(ctx, coinm.PositionRiskParams{MarginAsset: "BTC", Pair: "BTCUSD"})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || len(got.Result) != 1 || got.Result[0].NotionalValue != "12.100" || got.Result[0].IsolatedWallet != "0.10001" || got.Result[0].UnRealizedProfit != "-0.001" {
				t.Fatalf("account.position: result=%+v error=%v", got, err)
			}
		}},
		{method: "order.status", result: `{"orderId":9007199254740993,"avgPrice":"105000.10000","cumQty":"1.000000","cumBase":"0.00095237"}`, params: map[string]string{"orderId": "9007199254740993", "symbol": `"BTCUSD_PERP"`}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.QueryOrder(ctx, coinm.QueryOrderParams{Symbol: symbol, OrderID: &id})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.OrderID != id || got.Result.AvgPrice != "105000.10000" || got.Result.CumQty != "1.000000" {
				t.Fatalf("order.status: result=%+v error=%v", got, err)
			}
		}},
		{method: "order.cancel", result: `{"orderId":9007199254740993,"status":"CANCELED"}`, params: map[string]string{"origClientOrderId": `"abc:/保留"`, "symbol": `"BTCUSD_PERP"`}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.CancelOrder(ctx, coinm.CancelOrderParams{Symbol: symbol, OrigClientOrderID: clientID})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.OrderID != id || got.Result.Status != "CANCELED" {
				t.Fatalf("order.cancel: result=%+v error=%v", got, err)
			}
		}},
		{method: "order.modify", result: `{"orderId":9007199254740993,"modifyId":9007199254740993,"price":"58296.410000000000000001"}`, params: map[string]string{"orderId": "9007199254740993", "symbol": `"BTCUSD_PERP"`, "side": `"BUY"`, "quantity": `"1.0"`, "price": `"58296.410000000000000001"`, "modifyId": "9007199254740993"}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.ModifyOrder(ctx, coinm.ModifyOrderParams{Symbol: symbol, OrderID: &id, Side: "BUY", Quantity: "1.0", Price: price, ModifyID: &id})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.OrderID != id || got.Result.ModifyID != id || got.Result.Price != price {
				t.Fatalf("order.modify: result=%+v error=%v", got, err)
			}
		}},
		{method: "order.place", result: `{"orderId":9007199254740993,"symbol":"BTCUSD_PERP","pair":"BTCUSD","price":"58296.410000000000000001","status":"NEW"}`, params: map[string]string{"symbol": `"BTCUSD_PERP"`, "side": `"BUY"`, "type": `"LIMIT"`, "price": `"58296.410000000000000001"`, "quantity": contracts, "timeInForce": `"GTC"`, "reduceOnly": `"false"`}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.PlaceOrder(ctx, coinm.PlaceOrderParams{Symbol: symbol, Side: "BUY", Type: "LIMIT", Price: price, Quantity: contracts, TimeInForce: "GTC", ReduceOnly: "false"})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.OrderID != id || got.Result.Price != price {
				t.Fatalf("order.place: result=%+v error=%v", got, err)
			}
		}},
		{method: "algoOrder.place", result: `{"algoId":9007199254740993,"algoStatus":"NEW","triggerPrice":"58296.410000000000000001","closePosition":false}`, params: map[string]string{"symbol": `"BTCUSD_PERP"`, "side": `"SELL"`, "type": `"STOP_MARKET"`, "algoType": `"CONDITIONAL"`, "triggerPrice": `"58296.410000000000000001"`, "closePosition": `"false"`}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.PlaceAlgoOrder(ctx, coinm.PlaceAlgoOrderParams{Symbol: symbol, Side: "SELL", Type: "STOP_MARKET", AlgoType: "CONDITIONAL", TriggerPrice: price, ClosePosition: "false"})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.AlgoID != id || got.Result.TriggerPrice != price || got.Result.AlgoStatus != "NEW" {
				t.Fatalf("algoOrder.place: result=%+v error=%v", got, err)
			}
		}},
		{method: "algoOrder.cancel", result: `{"algoId":9007199254740993,"code":"200"}`, params: map[string]string{"algoId": "9007199254740993"}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.CancelAlgoOrder(ctx, coinm.CancelAlgoOrderParams{AlgoID: &id})
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.AlgoID != id || got.Result.Code.String() != "200" {
				t.Fatalf("algoOrder.cancel: result=%+v error=%v", got, err)
			}
		}},
		{method: "userDataStream.start", result: `{"listenKey":"fixture-listen"}`, params: map[string]string{}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.StartUserStream(ctx)
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.ListenKey != "fixture-listen" {
				t.Fatalf("userDataStream.start: result=%+v error=%v", got, err)
			}
		}},
		{method: "userDataStream.ping", result: `{"listenKey":"fixture-kept"}`, params: map[string]string{}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.KeepAliveUserStream(ctx)
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || got.Result.ListenKey != "fixture-kept" {
				t.Fatalf("userDataStream.ping: result=%+v error=%v", got, err)
			}
		}},
		{method: "userDataStream.stop", result: `{}`, params: map[string]string{}, call: func(t *testing.T, c *wsapi.Client) {
			got, err := c.CloseUserStream(ctx)
			if err != nil || got == nil || got.Status != 200 || len(got.RateLimits) != 1 || got.RateLimits[0].Count != 2 || false {
				t.Fatalf("userDataStream.stop: result=%+v error=%v", got, err)
			}
		}},
	}
	var upgrades atomic.Int32
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		upgrades.Add(1)
		if r.URL.Path != "/ws-dapi/v1" {
			t.Errorf("incorrect endpoint: %s", r.URL)
		}
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(4 * time.Second))
		for _, tc := range cases {
			var req wireRequest
			if err := conn.ReadJSON(&req); err != nil {
				t.Error(err)
				return
			}
			requests.Add(1)
			if req.Method != tc.method || req.ID == "" {
				t.Errorf("method=%q, want %q", req.Method, tc.method)
			}
			if string(req.Params["apiKey"]) != `"fixture-key"` {
				t.Error("API key absent")
			}
			if strings.HasPrefix(tc.method, "userDataStream.") {
				if req.Params["timestamp"] != nil || req.Params["signature"] != nil {
					t.Error("key-only request signed")
				}
			} else {
				checkSignature(t, req.Params)
			}
			delete(req.Params, "timestamp")
			delete(req.Params, "signature")
			delete(req.Params, "apiKey")
			if len(req.Params) != len(tc.params) {
				t.Errorf("%s params=%v, want keys %v", tc.method, req.Params, tc.params)
			}
			for key, value := range tc.params {
				if got := string(req.Params[key]); got != value {
					t.Errorf("%s %s=%s (want %s)", tc.method, key, got, value)
				}
			}
			response := fmt.Sprintf(`{"id":%q,"status":200,"result":%s,"rateLimits":[{"rateLimitType":"REQUEST_WEIGHT","interval":"MINUTE","intervalNum":1,"limit":2400,"count":2}]}`, req.ID, tc.result)
			if err := conn.WriteMessage(websocket.TextMessage, []byte(response)); err != nil {
				t.Error(err)
				return
			}
		}
	}))
	defer server.Close()
	c, err := wsapi.New("fixture-key", "fixture-secret", "ws"+strings.TrimPrefix(server.URL, "http")+"/ws-dapi/v1")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for _, tc := range cases {
		t.Run(tc.method, func(t *testing.T) { tc.call(t, c) })
	}
	if upgrades.Load() != 1 || requests.Load() != 12 {
		t.Fatalf("upgrades=%d requests=%d", upgrades.Load(), requests.Load())
	}
}

func checkSignature(t *testing.T, params map[string]json.RawMessage) {
	t.Helper()
	var ts int64
	if err := json.Unmarshal(params["timestamp"], &ts); err != nil || ts <= 0 {
		t.Errorf("timestamp not numeric: %s", params["timestamp"])
	}
	var signature string
	if err := json.Unmarshal(params["signature"], &signature); err != nil {
		t.Error(err)
	}
	var keys []string
	for k := range params {
		if k != "signature" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		raw := params[k]
		v := string(raw)
		if raw[0] == '"' {
			if err := json.Unmarshal(raw, &v); err != nil {
				t.Error(err)
			}
		}
		parts = append(parts, k+"="+v)
	}
	h := hmac.New(sha256.New, []byte("fixture-secret"))
	_, _ = h.Write([]byte(strings.Join(parts, "&")))
	if !hmac.Equal([]byte(hex.EncodeToString(h.Sum(nil))), []byte(signature)) {
		t.Error("incorrect HMAC over literal sorted values")
	}
}

func TestCOINMWebSocketRejectsInvalidEndpointAndOrder(t *testing.T) {
	for _, endpoint := range []string{"ws://outside.invalid/ws-dapi/v1", "wss://ws-fapi.binance.com/ws-dapi/v1", "wss://ws-dapi.binance.com/ws-fapi/v1", "wss://u:p@host/ws-dapi/v1", "wss://host/ws-dapi/v1?a=1", "wss://host/ws-dapi/v1#"} {
		if c, err := wsapi.New("fixture", "fixture", endpoint); err == nil || c != nil {
			t.Errorf("accepted %q", endpoint)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid request caused a handshake")
		http.Error(w, "unexpected", 400)
	}))
	defer server.Close()
	endpoint := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws-dapi/v1"
	c, err := wsapi.New("key", "secret", endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if _, err := c.ModifyOrder(ctx, coinm.ModifyOrderParams{Symbol: "BTCUSD_PERP", Side: "BUY", OrigClientOrderID: "fixture", Price: "1"}); err == nil || !strings.Contains(err.Error(), "quantity") {
		t.Errorf("missing quantity error: %v", err)
	}
	if _, err := c.CancelOrder(ctx, coinm.CancelOrderParams{Symbol: "BTCUSD_PERP"}); err == nil || !strings.Contains(err.Error(), "orderId") {
		t.Errorf("missing order ID error: %v", err)
	}
	for _, badQty := range []string{"", "0", "0.00000", "-1", "01", "1.", ".1", "+1", "1e1", " NaN", "1 ", `"1"`, "null"} {
		_, err := c.PlaceOrder(ctx, coinm.PlaceOrderParams{Symbol: "BTCUSD_PERP", Side: "BUY", Type: "LIMIT", Price: "123.45", TimeInForce: "GTC", Quantity: badQty})
		if err == nil || !strings.Contains(err.Error(), "quantity") {
			t.Errorf("invalid quantity %q: %v", badQty, err)
		}
	}
	keyless, err := wsapi.New("", "", endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer keyless.Close()
	if _, err := keyless.StartUserStream(ctx); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Errorf("missing API key error: %v", err)
	}
}

func TestCOINMWebSocketExchangeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{}).Upgrade(w, r, nil)
		if err != nil {
			t.Error(err)
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		var request wireRequest
		if err := conn.ReadJSON(&request); err != nil {
			t.Error(err)
			return
		}
		msg := fmt.Sprintf(`{"id":%q,"status":400,"error":{"code":-2011,"msg":"Unknown order"}}`, request.ID)
		if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()
	c, err := wsapi.New("fixture", "fixture", "ws"+strings.TrimPrefix(server.URL, "http")+"/ws-dapi/v1")
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	res, err := c.CancelOrder(ctx, coinm.CancelOrderParams{Symbol: "BTCUSD_PERP", OrigClientOrderID: "fixture"})
	var api *wsapi.APIError
	if !errors.As(err, &api) || api.Code != -2011 || api.Status != 400 || res == nil || res.Status != 400 {
		t.Fatalf("result=%+v error=%v", res, err)
	}
}
