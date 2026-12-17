package coinm_test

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
	"github.com/sleep-go/coin-go/binance/coinm"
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
			if r.Method != "POST" || r.URL.Path != "/dapi/v1/batchOrders" || q.Get("signature") == "" || json.Unmarshal([]byte(q.Get("batchOrders")), &raw) != nil || len(raw) != 5 {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			}
			fmt.Fprint(w, result)
		}))
		defer s.Close()
		c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
		params := coinm.PlaceBatchOrdersParams{}
		for _, input := range [][]coinm.PlaceBatchOrdersParamsItem{nil, {}, make([]coinm.PlaceBatchOrdersParamsItem, 6)} {
			params.BatchOrders = input
			if _, err := c.PlaceBatchOrders(ctx, params); err == nil || !strings.Contains(err.Error(), "batchOrders") {
				t.Errorf("array length %d: want parameter validation error, got %v", len(input), err)
			}
		}
		if calls.Load() != 0 {
			t.Fatalf("invalid arrays reached the transport %d time(s)", calls.Load())
		}
		params.BatchOrders = make([]coinm.PlaceBatchOrdersParamsItem, 5)
		for i := range params.BatchOrders {
			params.BatchOrders[i] = coinm.PlaceBatchOrdersParamsItem{Symbol: "BTCUSD_PERP", Side: "BUY", Quantity: "1", Type: "LIMIT"}
		}
		if _, err := c.PlaceBatchOrders(ctx, params); err != nil {
			t.Fatal(err)
		}
		if calls.Load() != 1 {
			t.Fatalf("valid array sent %d requests", calls.Load())
		}
	})
	t.Run("modify", func(t *testing.T) {
		var calls atomic.Int32
		result := `[]`

		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			q := r.URL.Query()
			var raw []json.RawMessage
			if r.Method != "PUT" || r.URL.Path != "/dapi/v1/batchOrders" || q.Get("signature") == "" || json.Unmarshal([]byte(q.Get("batchOrders")), &raw) != nil || len(raw) != 5 {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			}
			fmt.Fprint(w, result)
		}))
		defer s.Close()
		c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
		params := coinm.ModifyBatchOrdersParams{}
		for _, input := range [][]coinm.ModifyBatchOrdersParamsItem{nil, {}, make([]coinm.ModifyBatchOrdersParamsItem, 6)} {
			params.BatchOrders = input
			if _, err := c.ModifyBatchOrders(ctx, params); err == nil || !strings.Contains(err.Error(), "batchOrders") {
				t.Errorf("array length %d: want parameter validation error, got %v", len(input), err)
			}
		}
		if calls.Load() != 0 {
			t.Fatalf("invalid arrays reached the transport %d time(s)", calls.Load())
		}
		params.BatchOrders = make([]coinm.ModifyBatchOrdersParamsItem, 5)
		for i := range params.BatchOrders {
			params.BatchOrders[i] = coinm.ModifyBatchOrdersParamsItem{Symbol: "BTCUSD_PERP", Side: "BUY", Quantity: "1", Price: "11.0"}
		}
		if _, err := c.ModifyBatchOrders(ctx, params); err != nil {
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
		if r.Method != "DELETE" || q.Get("signature") == "" || (!q.Has("orderIdList") && !q.Has("origClientOrderIdList")) {
			t.Errorf("unexpected cancel request: %s %s", r.Method, r.URL.RequestURI())
		}
		fmt.Fprint(w, `[]`)
	}))
	defer s.Close()
	c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	ctx := context.Background()
	for _, p := range []coinm.CancelBatchOrdersParams{
		{Symbol: "BTCUSD_PERP"},
		{Symbol: "BTCUSD_PERP", OrderIDList: []int64{}, OrigClientOrderIDList: []string{}},
		{Symbol: "BTCUSD_PERP", OrderIDList: make([]int64, 11)}, {Symbol: "BTCUSD_PERP", OrigClientOrderIDList: make([]string, 11)},
	} {
		if _, err := c.CancelBatchOrders(ctx, p); err == nil || (!strings.Contains(err.Error(), "orderIdList") && !strings.Contains(err.Error(), "origClientOrderIdList")) {
			t.Errorf("expected identifier list validation error, got %v", err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid cancels reached transport %d time(s)", calls.Load())
	}
	for _, p := range []coinm.CancelBatchOrdersParams{
		{Symbol: "BTCUSD_PERP", OrderIDList: []int64{9007199254740993}},
		{Symbol: "BTCUSD_PERP", OrigClientOrderIDList: []string{"test-id"}},
	} {
		if _, err := c.CancelBatchOrders(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("valid cancels sent %d requests", calls.Load())
	}
}
