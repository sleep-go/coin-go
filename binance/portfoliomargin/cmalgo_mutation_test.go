package portfoliomargin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestCMAlgoMutationsOffline(t *testing.T) {
	const precise = "0.1234567890123456789"
	const largeID = int64(9007199254740993)
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fake-secret"))
		_, _ = mac.Write([]byte(q.Encode()))
		if q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" || r.Header.Get("X-MBX-APIKEY") != "fake-key" || sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Errorf("unsigned or invalid query: %s", r.URL)
		}
		if body, err := io.ReadAll(r.Body); err != nil || len(body) != 0 {
			t.Errorf("unexpected signed body %q: %v", body, err)
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		var want, body string
		switch r.Method + " " + r.URL.Path {
		case "POST /papi/v1/cm/algo/order":
			want = "activatePrice=12000.00000001&algoType=CONDITIONAL&callbackRate=0.1234567890123456789&clientAlgoId=client%2B%2F&priceProtect=false&quantity=1&reduceOnly=false&side=BUY&symbol=BTCUSD_PERP&type=TRAILING_STOP_MARKET"
			body = `{"algoId":9007199254740993,"quantity":"1","activatePrice":"12000.00000001","callbackRate":"0.1234567890123456789"}`
		case "DELETE /papi/v1/cm/algo/order":
			want = "algoId=9007199254740993"
			body = `{"complete":true}`
		case "DELETE /papi/v1/cm/algo/allOpenOrders":
			want = "symbol=BTCUSD_PERP"
			body = `{"code":200,"msg":"success"}`
		default:
			t.Errorf("unexpected route %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
			return
		}
		if q.Encode() != want {
			t.Errorf("query=%q want=%q", q.Encode(), want)
		}
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	c := binance.NewClient("fake-key", "fake-secret", srv.URL)
	c.TimeOffset = 5000
	ctx := context.Background()
	no := false
	base := CMAlgoOrderRequest{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "TRAILING_STOP_MARKET"}
	p := base
	p.Quantity = "1"
	p.ActivatePrice = "12000.00000001"
	p.CallbackRate = precise
	p.ClientAlgoID = "client+/"
	p.PriceProtect = &no
	p.ReduceOnly = &no
	created, e := CreateCMAlgoOrder(ctx, c, p)
	if e != nil || created == nil || created.AlgoID == nil || *created.AlgoID != largeID || created.ActivatePrice == nil || *created.ActivatePrice != "12000.00000001" || created.CallbackRate == nil || *created.CallbackRate != precise {
		t.Fatalf("created=%+v err=%v", created, e)
	}
	id := largeID
	cancelled, e := CancelCMAlgoOrder(ctx, c, CMAlgoOrderQuery{AlgoID: &id})
	if e != nil || cancelled == nil || cancelled.Complete == nil || !*cancelled.Complete {
		t.Fatalf("cancelled=%+v err=%v", cancelled, e)
	}
	all, e := CancelAllCMAlgoOrders(ctx, c, "BTCUSD_PERP")
	if e != nil || all == nil || all.Code == nil || *all.Code != 200 || all.Msg == nil || *all.Msg != "success" {
		t.Fatalf("all=%+v err=%v", all, e)
	}
	yes := true
	for _, invalid := range []CMAlgoOrderRequest{
		{},
		{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "STOP", Price: "1", PriceMatch: "OPPONENT"},
		{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "STOP_MARKET", Quantity: "1", ClosePosition: &yes},
		{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "STOP_MARKET", ReduceOnly: &no, ClosePosition: &yes},
		{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "STOP_MARKET", PositionSide: "LONG", ReduceOnly: &no},
		{AlgoType: "CONDITIONAL", Symbol: "BTCUSD_PERP", Side: "BUY", Type: "STOP_MARKET", Quantity: "NaN"},
	} {
		if _, e = CreateCMAlgoOrder(ctx, c, invalid); e == nil {
			t.Errorf("accepted invalid request %+v", invalid)
		}
	}
	if _, e = CancelAllCMAlgoOrders(ctx, c, ""); e == nil {
		t.Error("accepted missing symbol")
	}
	if _, e = CancelCMAlgoOrder(ctx, c, CMAlgoOrderQuery{}); e == nil {
		t.Error("accepted missing identity")
	}
	if calls.Load() != 3 {
		t.Errorf("expected three calls, got %d", calls.Load())
	}
}
