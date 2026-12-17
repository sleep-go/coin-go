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
			params.BatchOrders[i] = coinm.ModifyBatchOrdersParamsItem{Symbol: "BTCUSD_PERP", Side: "BUY", Quantity: "1", Price: "11.0", OrigClientOrderID: "fixture-1"}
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

func TestModifyRequiresPriceAndQuantity(t *testing.T) {
	var calls atomic.Int32
	const price = "123.45600000000000000003"
	const quantity = "1.0"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		if r.Method != http.MethodPut || q.Get("signature") == "" {
			t.Error("expected signed PUT")
		}
		switch r.URL.Path {
		case "/dapi/v1/order":
			if q.Get("price") != price || q.Get("quantity") != quantity {
				t.Error("single modification did not preserve price and quantity")
			}
			if q.Get("origClientOrderId") != "fixture-1" || q.Has("orderId") {
				t.Error("single modification did not encode the client order ID")
			}
			fmt.Fprint(w, `{}`)
		case "/dapi/v1/batchOrders":
			var items []map[string]json.RawMessage
			if err := json.Unmarshal([]byte(q.Get("batchOrders")), &items); err != nil || len(items) != 2 {
				t.Errorf("decode batch: %d items, %v", len(items), err)
			}
			if len(items) == 2 && (string(items[0]["origClientOrderId"]) != `"fixture-1"` || string(items[1]["orderId"]) != "9007199254740993") {
				t.Error("batch modification did not preserve either order ID form")
			}
			for _, item := range items {
				if string(item["price"]) != fmt.Sprintf("%q", price) || string(item["quantity"]) != fmt.Sprintf("%q", quantity) {
					t.Error("batch modification did not preserve price and quantity")
				}
			}
			fmt.Fprint(w, `[]`)
		default:
			t.Errorf("unexpected route: %s", r.URL.Path)
		}
	}))
	defer s.Close()
	c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	ctx := context.Background()
	p := coinm.ModifyOrderParams{Symbol: "BTCUSD_PERP", Side: "BUY", Price: price, Quantity: quantity, OrigClientOrderID: "fixture-1"}
	item := coinm.ModifyBatchOrdersParamsItem{Symbol: p.Symbol, Side: p.Side, Price: p.Price, Quantity: p.Quantity, OrigClientOrderID: p.OrigClientOrderID}
	noID := p
	noID.OrigClientOrderID = " \t"
	if _, err := c.ModifyOrder(ctx, noID); err == nil || !strings.Contains(err.Error(), "orderId or origClientOrderId") {
		t.Errorf("missing order ID in single order: %v", err)
	}
	noItemID := item
	noItemID.OrigClientOrderID = ""
	if _, err := c.ModifyBatchOrders(ctx, coinm.ModifyBatchOrdersParams{BatchOrders: []coinm.ModifyBatchOrdersParamsItem{item, noItemID}}); err == nil || !strings.Contains(err.Error(), "batchOrders[1]") || !strings.Contains(err.Error(), "orderId or origClientOrderId") {
		t.Errorf("missing order ID in second item: %v", err)
	}
	for _, tc := range []struct {
		field, price, quantity string
	}{
		{"price", "", quantity},
		{"quantity", price, ""},
		{"price", " \t", quantity},
		{"quantity", price, " \t"},
	} {
		broken := p
		broken.Price, broken.Quantity = tc.price, tc.quantity
		if _, err := c.ModifyOrder(ctx, broken); err == nil || !strings.Contains(err.Error(), tc.field) {
			t.Errorf("missing %s in single order: %v", tc.field, err)
		}
		brokenItem := item
		brokenItem.Price, brokenItem.Quantity = tc.price, tc.quantity
		brokenItem.OrigClientOrderID = "fixture-2"
		batch := coinm.ModifyBatchOrdersParams{BatchOrders: []coinm.ModifyBatchOrdersParamsItem{item, brokenItem}}
		if _, err := c.ModifyBatchOrders(ctx, batch); err == nil || !strings.Contains(err.Error(), "batchOrders[1]."+tc.field) {
			t.Errorf("missing %s in second item: %v", tc.field, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid modifications sent %d HTTP requests", calls.Load())
	}
	if _, err := c.ModifyOrder(ctx, p); err != nil {
		t.Fatal(err)
	}
	second := item
	second.OrigClientOrderID = ""
	id := int64(9007199254740993)
	second.OrderID = &id
	if _, err := c.ModifyBatchOrders(ctx, coinm.ModifyBatchOrdersParams{BatchOrders: []coinm.ModifyBatchOrdersParamsItem{item, second}}); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Errorf("valid modifications sent %d HTTP requests", calls.Load())
	}
}
