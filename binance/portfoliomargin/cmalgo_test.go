package portfoliomargin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestCMAlgoOrders(t *testing.T) {
	const item = `{"algoId":9007199254740993,"clientAlgoId":"client+/","quantity":"0.1234567890123456789","actualOrderId":"", "priceProtect":false}`
	ctx := context.Background()
	queries := map[string]string{
		"/papi/v1/cm/algo/algoOrder":      "algoId=9007199254740993&clientAlgoId=client%2B%2F",
		"/papi/v1/cm/algo/openAlgoOrders": "algoId=9007199254740993&algoType=CONDITIONAL&symbol=BTCUSD_PERP",
		"/papi/v1/cm/algo/allAlgoOrders":  "algoId=9007199254740993&endTime=1700000000001&limit=20&startTime=1700000000000&symbol=BTCUSD_PERP",
	}
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("local-only"))
		_, _ = mac.Write([]byte(q.Encode()))
		if r.Method != http.MethodGet || r.Header.Get("X-MBX-APIKEY") != "mock-key" || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" || sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Errorf("invalid signed contract: %s %s", r.Method, r.URL)
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		w.Header().Set("Content-Type", "application/json")
		switch {
		case q.Get("clientAlgoId") == "bad":
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"code":-2013,"msg":"Order does not exist"}`)
		case r.URL.Path == "/papi/v1/cm/algo/openAlgoOrders" && len(q) == 0:
			fmt.Fprint(w, "[]")
		default:
			if want, ok := queries[r.URL.Path]; !ok || q.Encode() != want {
				t.Errorf("unexpected route/query: %s?%s", r.URL.Path, q.Encode())
			}
			if r.URL.Path == "/papi/v1/cm/algo/algoOrder" {
				fmt.Fprint(w, item)
			} else {
				fmt.Fprint(w, "["+item+"]")
			}
		}
	}))
	defer s.Close()
	c := binance.NewClient("mock-key", "local-only", s.URL)
	c.TimeOffset = 5000
	id := int64(9007199254740993)
	check := func(x CMAlgoOrder) {
		t.Helper()
		if x.AlgoID == nil || *x.AlgoID != id || x.ClientAlgoID == nil || *x.ClientAlgoID != "client+/" || x.Quantity == nil || *x.Quantity != "0.1234567890123456789" || x.ActualOrderID == nil || *x.ActualOrderID != "" || x.PriceProtect == nil || *x.PriceProtect || x.ReduceOnly != nil {
			t.Fatalf("bad decoded order: %+v", x)
		}
	}
	x, err := GetCMAlgoOrder(ctx, c, CMAlgoOrderQuery{AlgoID: &id, ClientAlgoID: "client+/"})
	if err != nil {
		t.Fatal(err)
	}
	check(*x)
	open, err := ListOpenCMAlgoOrders(ctx, c, CMOpenAlgoOrdersQuery{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", AlgoID: &id})
	if err != nil || len(open) != 1 {
		t.Fatalf("open=%v err=%v", open, err)
	}
	check(open[0])
	start, end, limit := int64(1700000000000), int64(1700000000001), int64(20)
	history, err := ListCMAlgoOrderHistory(ctx, c, CMAlgoOrderHistoryQuery{Symbol: "BTCUSD_PERP", AlgoID: &id, StartTime: &start, EndTime: &end, Limit: &limit})
	if err != nil || len(history) != 1 {
		t.Fatalf("history=%v err=%v", history, err)
	}
	check(history[0])
	empty, err := ListOpenCMAlgoOrders(ctx, c, CMOpenAlgoOrdersQuery{})
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty=%v err=%v", empty, err)
	}
	_, err = GetCMAlgoOrder(ctx, c, CMAlgoOrderQuery{ClientAlgoID: "bad"})
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -2013 {
		t.Fatalf("error=%v", err)
	}
	if _, err = ListCMAlgoOrderHistory(ctx, c, CMAlgoOrderHistoryQuery{}); err == nil {
		t.Fatal("missing symbol accepted")
	}
	if _, err = GetCMAlgoOrder(ctx, nil, CMAlgoOrderQuery{AlgoID: &id}); err == nil {
		t.Fatal("nil client accepted")
	}
	if hits.Load() != 5 {
		t.Fatalf("unexpected HTTP request count %d", hits.Load())
	}
}
