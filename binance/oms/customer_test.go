package oms_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/oms"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCustomerQueries(t *testing.T) {
	for _, tc := range []struct {
		product   oms.FuturesProduct
		path, typ string
		status    bool
	}{
		{oms.Futures, "/fapi/v1/apiReferral/userCustomization", "", false},
		{oms.PortfolioMargin, "/papi/v1/apiReferral/userCustomization", "", false},
		{oms.Futures, "/fapi/v1/apiReferral/ifNewUser", "2", true},
		{oms.PortfolioMargin, "/papi/v1/apiReferral/ifNewUser", "1", true},
	} {
		t.Run(tc.path+"/"+tc.typ, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != "GET" || r.URL.Path != tc.path || r.Header.Get("X-MBX-APIKEY") != "fixture" || q.Get("brokerId") != "broker" || q.Get("type") != tc.typ || q.Get("timestamp") == "" {
					t.Errorf("bad %s %s", r.Method, r.URL)
				}
				sig := q.Get("signature")
				q.Del("signature")
				mac := hmac.New(sha256.New, []byte("local-test"))
				fmt.Fprint(mac, q.Encode())
				if sig != hex.EncodeToString(mac.Sum(nil)) {
					t.Error("bad signature")
				}
				if tc.status {
					json.NewEncoder(w).Encode(map[string]any{"brokerId": "broker", "rebateWorking": false, "ifNewUser": true})
				} else {
					json.NewEncoder(w).Encode(map[string]string{"brokerId": "broker", "customerId": "client-id"})
				}
			}))
			defer s.Close()
			c := binance.NewClient("fixture", "local-test", s.URL)
			if tc.status {
				market := oms.USDM
				if tc.typ == "2" {
					market = oms.COINM
				}
				got, err := oms.NewUserStatus(context.Background(), c, tc.product, "broker", market)
				if err != nil || !got.IfNewUser || got.RebateWorking {
					t.Fatalf("got %+v %v", got, err)
				}
			} else {
				got, err := oms.CustomerID(context.Background(), c, tc.product, "broker")
				if err != nil || got.CustomerID != "client-id" {
					t.Fatalf("got %+v %v", got, err)
				}
			}
		})
	}
	if _, err := oms.CustomerID(context.Background(), nil, oms.Futures, "x y"); err == nil {
		t.Error("invalid code accepted")
	}
}
