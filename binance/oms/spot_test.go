package oms_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/oms"
)

func TestSpotAttributionAndReports(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		fmt.Fprint(mac, q.Encode())
		if sig != hex.EncodeToString(mac.Sum(nil)) || q.Get("timestamp") == "" || r.Method != "GET" || r.Header.Get("X-MBX-APIKEY") != "fixture" {
			t.Errorf("bad signed request %s", r.URL.Path)
		}
		switch r.URL.Path {
		case "/sapi/v1/apiReferral/userCustomization":
			if q.Get("apiAgentCode") != "PARTNER" {
				t.Errorf("missing agentCode %v", q)
			}
			fmt.Fprint(w, `{"customerId":"U1"}`)
		case "/sapi/v1/apiReferral/ifNewUser":
			if q.Get("apiAgentCode") != "PARTNER" {
				t.Errorf("missing agentCode %v", q)
			}
			fmt.Fprint(w, `{"apiAgentCode":"PARTNER","ifNewUser":true,"rebateWorking":false,"referrerId":9007199254740993}`)
		case "/sapi/v1/apiReferral/kickback/recentRecord":
			if len(q) != 1 {
				t.Errorf("expected omitted defaults %v", q)
			}
			fmt.Fprint(w, `[{"income":"0.00000000001","asset":"USDC","symbol":"BTCUSDC","time":17}]`)
		case "/sapi/v1/apiReferral/rebate/recentRecord":
			if q.Get("customerId") != "U1" || q.Get("startTime") != "10" || q.Get("endTime") != "15" || q.Get("limit") != "500" {
				t.Errorf("wrong report filters %v", q)
			}
			fmt.Fprint(w, `[{"customerId":"U1","orderId":9007199254740993,"commission":"0.00000000001"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	c := binance.NewClient("fixture", "fixture-secret", s.URL)
	ctx := context.Background()
	if got, err := oms.SpotCustomerID(ctx, c, "PARTNER"); err != nil || got.CustomerID != "U1" {
		t.Fatalf("customer %+v %v", got, err)
	}
	if got, err := oms.SpotNewUserStatus(ctx, c, "PARTNER"); err != nil || !got.IfNewUser || got.ReferrerID != 9007199254740993 {
		t.Fatalf("status %+v %v", got, err)
	}
	if got, err := oms.SpotKickback(ctx, c, oms.SpotHistoryFilter{}); err != nil || len(got) != 1 || got[0].Income != "0.00000000001" {
		t.Fatalf("kickback %+v %v", got, err)
	}
	if got, err := oms.SpotPartnerRebate(ctx, c, oms.SpotHistoryFilter{StartTime: 10, EndTime: 15, Limit: 500}, "U1"); err != nil || len(got) != 1 || got[0].OrderID != 9007199254740993 || got[0].Commission != "0.00000000001" {
		t.Fatalf("rebate %+v %v", got, err)
	}
	if _, err := oms.SpotPartnerRebate(ctx, c, oms.SpotHistoryFilter{}, ""); err == nil {
		t.Fatal("accepted missing required range")
	}
}
