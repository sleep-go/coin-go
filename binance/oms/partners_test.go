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

func TestPartnerCustomers(t *testing.T) {
	const spotPath = "/sapi/v1/apiReferral/customization"
	const futuresPath = "/fapi/v1/apiReferral/customization"
	const email = "sample+alias@example.com"
	for _, tc := range []struct {
		name, path, params string
		filter             oms.CustomerFilter
		page, limit        int
	}{
		{"spot default", spotPath, "", oms.CustomerFilter{}, 0, 0},
		{"spot email", spotPath, "email=sample%2Balias%40example.com", oms.CustomerFilter{Email: email}, 0, 0},
		{"futures default", futuresPath, "", oms.CustomerFilter{}, 0, 0},
		{"futures id and pagination", futuresPath, "customerId=0009&limit=1000&page=2", oms.CustomerFilter{CustomerID: "0009"}, 2, 1000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				sig := q.Get("signature")
				q.Del("signature")
				mac := hmac.New(sha256.New, []byte("fixture-secret"))
				fmt.Fprint(mac, q.Encode())
				if r.Method != "GET" || r.URL.Path != tc.path || r.Header.Get("X-MBX-APIKEY") != "fixture" || q.Get("timestamp") == "" || sig != hex.EncodeToString(mac.Sum(nil)) {
					t.Errorf("incorrect signed request: %v", r.URL.Path)
				}
				q.Del("timestamp")
				if q.Encode() != tc.params {
					t.Errorf("got %q, want %q", q.Encode(), tc.params)
				}
				fmt.Fprint(w, `[{"customerId":"0009","email":"sample+alias@example.com"}]`)
			}))
			defer s.Close()
			c := binance.NewClient("fixture", "fixture-secret", s.URL)
			var rows []oms.PartnerCustomer
			var err error
			if tc.path == spotPath {
				rows, err = oms.SpotPartnerCustomers(context.Background(), c, tc.filter)
			} else {
				rows, err = oms.FuturesPartnerCustomers(context.Background(), c, tc.filter, tc.page, tc.limit)
			}
			if err != nil || len(rows) != 1 || rows[0].CustomerID != "0009" || rows[0].Email != email {
				t.Fatalf("result=%+v err=%v", rows, err)
			}
		})
	}
}

func TestInvalidPartnerCustomers(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("invalid filter sent to server") }))
	defer s.Close()
	c := binance.NewClient("fixture", "fixture-secret", s.URL)
	ctx := context.Background()
	for _, f := range []oms.CustomerFilter{{CustomerID: "id", Email: "a@example.org"}, {CustomerID: " "}, {Email: "bad address"}} {
		if _, err := oms.SpotPartnerCustomers(ctx, c, f); err == nil {
			t.Error("accepted invalid spot filter")
		}
		if _, err := oms.FuturesPartnerCustomers(ctx, c, f, 0, 0); err == nil {
			t.Error("accepted invalid futures filter")
		}
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {1, 1001}} {
		if _, err := oms.FuturesPartnerCustomers(ctx, c, oms.CustomerFilter{}, p[0], p[1]); err == nil {
			t.Errorf("accepted pagination %v", p)
		}
	}
}
