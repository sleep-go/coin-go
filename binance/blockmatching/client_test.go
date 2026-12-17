package blockmatching_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/blockmatching"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestBlockMatching(t *testing.T) {
	ctx := context.Background()
	const id = 1345055237913600001
	for _, tc := range []struct {
		method, route, fields, json string
		invoke                      func(*blockmatching.Client) error
	}{
		{"POST", "/order/place", "amount=0.100000000000001&price=600.1234567891234&side=BUY&symbol=BTC%2FUSDT", `{"orderId":1345055237913600001,"settlementKey":"k"}`, func(c *blockmatching.Client) error {
			got, err := c.PlaceOrder(ctx, blockmatching.PlaceOrderParams{Symbol: "BTC/USDT", Side: blockmatching.Buy, Price: "600.1234567891234", Amount: "0.100000000000001"})
			if err == nil && (got.OrderID != id || got.SettlementKey != "k") {
				return fmt.Errorf("place result mismatch: %+v", got)
			}
			return err
		}},
		{"POST", "/order/cancel", "orderId=1345055237913600001", `{"success":true}`, func(c *blockmatching.Client) error {
			got, err := c.CancelOrder(ctx, id)
			if err == nil && !got.Success {
				return fmt.Errorf("cancel result mismatch")
			}
			return err
		}},
		{"POST", "/order/extend", "orderId=1345055237913600001", `{"success":true}`, func(c *blockmatching.Client) error {
			got, err := c.ExtendOrder(ctx, id)
			if err == nil && !got.Success {
				return fmt.Errorf("extend result mismatch")
			}
			return err
		}},
		{"POST", "/order/take", "settlementKey=k%2B%26", `{"success":true}`, func(c *blockmatching.Client) error {
			got, err := c.TakeOrder(ctx, "k+&")
			if err == nil && !got.Success {
				return fmt.Errorf("take result mismatch")
			}
			return err
		}},
		{"GET", "/order/query-open-order", "page=1&rows=10", `{"total":1,"rows":[{"orderId":"1345055237913600001","symbol":"BTC/USDT","settlementKey":"k","price":"600.1234567891234"}]}`, func(c *blockmatching.Client) error {
			got, err := c.OpenOrders(ctx, 1, 10)
			if err == nil && (got.Total != 1 || len(got.Rows) != 1 || got.Rows[0].SettlementKey != "k" || got.Rows[0].OrderID != strconv.FormatInt(id, 10) || got.Rows[0].Price != "600.1234567891234") {
				return fmt.Errorf("open result mismatch: %+v", got)
			}
			return err
		}},
		{"GET", "/order/query-order-history", "endTime=2000&page=2&rows=10&startTime=1000", `{"total":1,"rows":[{"orderId":"1345055237913600001","role":"Maker","fee":"0.001","expireTime":2000}]}`, func(c *blockmatching.Client) error {
			got, err := c.OrderHistory(ctx, 1000, 2000, 2, 10)
			if err == nil && (got.Total != 1 || len(got.Rows) != 1 || got.Rows[0].Fee != "0.001" || got.Rows[0].Role != "Maker" || got.Rows[0].ExpireTime != 2000) {
				return fmt.Errorf("history result mismatch: %+v", got)
			}
			return err
		}},
		{"POST", "/symbols", "", `["BTC/USDT"]`, func(c *blockmatching.Client) error {
			got, err := c.Symbols(ctx)
			if err == nil && (len(got) != 1 || got[0] != "BTC/USDT") {
				return fmt.Errorf("symbols result mismatch: %v", got)
			}
			return err
		}},
	} {
		t.Run(tc.route, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != "/sapi/v1/block-match"+tc.route {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				mac := hmac.New(sha256.New, []byte("test-only"))
				mac.Write([]byte(q.Encode()))
				mac.Write(body)
				if signature != hex.EncodeToString(mac.Sum(nil)) || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
					t.Error("invalid signature or API key")
				}
				if millis, err := strconv.ParseInt(q.Get("timestamp"), 10, 64); err != nil || millis <= 0 {
					t.Error("missing timestamp")
				}
				q.Del("timestamp")
				if got := q.Get("recvWindow"); got != "5000" {
					t.Errorf("recvWindow=%q", got)
				}
				q.Del("recvWindow")
				if tc.method == "POST" {
					if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || len(q) != 0 || string(body) != tc.fields {
						t.Errorf("invalid form: body=%q query=%q", body, q.Encode())
					}
				} else if len(body) != 0 || q.Encode() != tc.fields {
					t.Errorf("invalid query: body=%q query=%q", body, q.Encode())
				}
				fmt.Fprint(w, tc.json)
			}))
			defer server.Close()
			rest := binance.NewClient("fixture-key", "test-only", server.URL)
			rest.TimeOffset = 5000
			if err := tc.invoke(blockmatching.NewClient(rest)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestValidationDoesNotSend(t *testing.T) {
	ctx := context.Background()
	c := blockmatching.NewClient(nil)
	for _, tc := range []struct {
		name   string
		invoke func() error
	}{
		{"order ID", func() error { _, e := c.CancelOrder(ctx, 0); return e }},
		{"settlement key", func() error { _, e := c.TakeOrder(ctx, " "); return e }},
		{"invalid decimal", func() error {
			_, e := c.PlaceOrder(ctx, blockmatching.PlaceOrderParams{Symbol: "BTC/USDT", Side: blockmatching.Buy, Price: "0.0", Amount: "1"})
			return e
		}},
		{"excess rows", func() error { _, e := c.OpenOrders(ctx, 1, 2001); return e }},
		{"reverse date", func() error { _, e := c.OrderHistory(ctx, 2, 1, 1, 10); return e }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if e := tc.invoke(); e == nil || e.Error() == "binance block matching: REST client is required" {
				t.Fatalf("expected input validation before transport, got %v", e)
			}
		})
	}
}

func TestTakeOrderDoesNotRetryServerError(t *testing.T) {
	var requests atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, `{"code":-1000,"msg":"test failure"}`)
	}))
	defer s.Close()
	c := blockmatching.NewClient(binance.NewClient("fixture-key", "test-only", s.URL))
	_, err := c.TakeOrder(context.Background(), "fixture-settlement-key")
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1000 || requests.Load() != 1 {
		t.Fatalf("expected one request and explicit API error; got %d, %v", requests.Load(), err)
	}
}
