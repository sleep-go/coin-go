package options_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/options"
)

func TestRequiredBatchArrays(t *testing.T) {
	ctx := context.Background()
	t.Run("place", func(t *testing.T) {
		var calls atomic.Int32
		result := `[]`

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			q := r.URL.Query()
			var raw []json.RawMessage
			if r.Method != "POST" || r.URL.Path != "/eapi/v1/batchOrders" || q.Get("signature") == "" || json.Unmarshal([]byte(q.Get("orders")), &raw) != nil || len(raw) != 10 {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			}
			fmt.Fprint(w, result)
		}))
		defer s.Close()
		c := options.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
		params := options.PlaceBatchOrdersParams{}
		for _, input := range [][]options.PlaceBatchOrdersParamsItem{nil, {}, make([]options.PlaceBatchOrdersParamsItem, 11)} {
			params.Orders = input
			if _, err := c.PlaceBatchOrders(ctx, params); err == nil || !strings.Contains(err.Error(), "orders") {
				t.Errorf("array length %d: want parameter validation error, got %v", len(input), err)
			}
		}
		if calls.Load() != 0 {
			t.Fatalf("invalid arrays reached the transport %d time(s)", calls.Load())
		}
		params.Orders = make([]options.PlaceBatchOrdersParamsItem, 10)
		for i := range params.Orders {
			params.Orders[i] = options.PlaceBatchOrdersParamsItem{Symbol: "ETH-270101-1500-C", Side: "BUY", Quantity: "1", Type: "LIMIT"}
		}
		if _, err := c.PlaceBatchOrders(ctx, params); err != nil {
			t.Fatal(err)
		}
		if calls.Load() != 1 {
			t.Fatalf("valid array sent %d requests", calls.Load())
		}
	})
	t.Run("block trade", func(t *testing.T) {
		var calls atomic.Int32
		result := `[]`
		result = `{}`
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			q := r.URL.Query()
			var raw []json.RawMessage
			if r.Method != "POST" || r.URL.Path != "/eapi/v1/block/order/create" || q.Get("signature") == "" || q.Get("liquidity") != "TAKER" || json.Unmarshal([]byte(q.Get("legs")), &raw) != nil || len(raw) != 1 {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			}
			fmt.Fprint(w, result)
		}))
		defer s.Close()
		c := options.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
		params := options.PlaceBlockTradeParams{Liquidity: "TAKER"}
		for _, input := range [][]options.PlaceBlockTradeParamsItem{nil, {}, make([]options.PlaceBlockTradeParamsItem, 2)} {
			params.Legs = input
			if _, err := c.PlaceBlockTrade(ctx, params); err == nil || !strings.Contains(err.Error(), "legs") {
				t.Errorf("array length %d: want parameter validation error, got %v", len(input), err)
			}
		}
		if calls.Load() != 0 {
			t.Fatalf("invalid arrays reached the transport %d time(s)", calls.Load())
		}
		params.Legs = make([]options.PlaceBlockTradeParamsItem, 1)
		for i := range params.Legs {
			params.Legs[i] = options.PlaceBlockTradeParamsItem{Symbol: "ETH-270101-1500-C", Side: "BUY", Quantity: "1", Type: "LIMIT", Price: "3"}
		}
		if _, err := c.PlaceBlockTrade(ctx, params); err != nil {
			t.Fatal(err)
		}
		if calls.Load() != 1 {
			t.Fatalf("valid array sent %d requests", calls.Load())
		}
	})
}

func TestBatchCancelRequiresAtLeastOneIdentifier(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		if r.Method != "DELETE" || q.Get("signature") == "" || (!q.Has("orderIds") && !q.Has("clientOrderIds")) {
			t.Errorf("unexpected cancel request: %s %s", r.Method, r.URL.RequestURI())
		}
		fmt.Fprint(w, `[]`)
	}))
	defer s.Close()
	c := options.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	ctx := context.Background()
	for _, p := range []options.CancelBatchOrdersParams{
		{Symbol: "ETH-270101-1500-C"},
		{Symbol: "ETH-270101-1500-C", OrderIDs: []int64{}, ClientOrderIDs: []string{}},
	} {
		if _, err := c.CancelBatchOrders(ctx, p); err == nil || (!strings.Contains(err.Error(), "orderIds") && !strings.Contains(err.Error(), "clientOrderIds")) {
			t.Errorf("expected identifier list validation error, got %v", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid cancels reached transport %d time(s)", calls.Load())
	}
	for _, p := range []options.CancelBatchOrdersParams{
		{Symbol: "ETH-270101-1500-C", OrderIDs: []int64{9007199254740993}},
		{Symbol: "ETH-270101-1500-C", ClientOrderIDs: []string{"test-id"}},
	} {
		if _, err := c.CancelBatchOrders(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("valid cancels sent %d requests", calls.Load())
	}
}
