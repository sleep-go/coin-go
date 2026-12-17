package oms_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/oms"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestFuturesReports(t *testing.T) {
	rows := map[string]string{
		"overview":      `{"totalTradeUser":3,"totalTradeVol":"2.00000000001"}`,
		"tradeVol":      `[{"unit":"USDT","tradeVol":"2.00000000001","time":11}]`,
		"rebateVol":     `[{"unit":"USDT","rebateVol":"0.00000000001","time":11}]`,
		"traderNum":     `[{"newTrader":"1","oldTrader":"2","time":11}]`,
		"traderSummary": `[{"customerId":"A&B","tradeVol":"2.00000000001","rebateVol":"0.00000000001"}]`,
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		const prefix = "/fapi/v1/apiReferral/"
		q := r.URL.Query()
		if len(r.URL.Path) < len(prefix) || r.URL.Path[:len(prefix)] != prefix || r.Method != "GET" || r.Header.Get("X-MBX-APIKEY") != "fixture" {
			t.Errorf("request %s %s", r.Method, r.URL)
			http.NotFound(w, r)
			return
		}
		op := r.URL.Path[len(prefix):]
		payload := rows[op]
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("test-secret"))
		fmt.Fprint(mac, q.Encode())
		if sig != hex.EncodeToString(mac.Sum(nil)) || q.Get("timestamp") == "" {
			t.Error("bad signature")
		}
		if op == "overview" {
			if len(q) != 2 || q.Get("type") != "2" {
				t.Errorf("overview fields: %v", q)
			}
		} else if q.Get("startTime") != "10" || q.Get("endTime") != "20" || q.Get("limit") != "15" || q.Get("type") != "2" {
			t.Errorf("history fields %v", q)
		}
		if op == "traderSummary" && q.Get("customerId") != "A&B" {
			t.Errorf("customerId not forwarded: %v", q)
		}
		if payload == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, payload)
	}))
	defer s.Close()
	c := binance.NewClient("fixture", "test-secret", s.URL)
	ctx := context.Background()
	opts := oms.HistoryFilter{Market: oms.COINM, StartTime: 10, EndTime: 20, Limit: 15}
	if got, err := oms.Overview(ctx, c, oms.COINM); err != nil || got.TotalTraderCount != 3 || got.TotalTradeVolume != "2.00000000001" {
		t.Fatalf("overview %+v %v", got, err)
	}
	if got, err := oms.TradeVolume(ctx, c, opts); err != nil || len(got) != 1 || got[0].Volume != "2.00000000001" {
		t.Fatalf("trade volume %+v %v", got, err)
	}
	if got, err := oms.RebateVolume(ctx, c, opts); err != nil || len(got) != 1 || got[0].Volume != "0.00000000001" {
		t.Fatalf("rebate volume %+v %v", got, err)
	}
	if got, err := oms.TraderCounts(ctx, c, opts); err != nil || len(got) != 1 || got[0].ExistingTraders != "2" {
		t.Fatalf("trader count %+v %v", got, err)
	}
	if got, err := oms.TraderSummary(ctx, c, opts, "A&B"); err != nil || len(got) != 1 || got[0].CustomerID != "A&B" {
		t.Fatalf("trader summary %+v %v", got, err)
	}
}
func TestReportDefaultAndError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if len(q) != 2 || !q.Has("timestamp") || !q.Has("signature") {
			t.Errorf("defaults %v", q)
		}
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":-2015,"msg":"fixture denied"}`)
	}))
	defer s.Close()
	c := binance.NewClient("fixture", "test-secret", s.URL)
	var e *apierrors.Error
	if _, err := oms.TraderCounts(context.Background(), c, oms.HistoryFilter{}); !errors.As(err, &e) || e.Code != -2015 {
		t.Fatal(err)
	}
	if _, err := oms.TradeVolume(context.Background(), nil, oms.HistoryFilter{Limit: 1001}); err == nil {
		t.Fatal("invalid limit accepted")
	}
}
