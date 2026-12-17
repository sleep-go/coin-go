package oms_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/oms"
)

func TestSignedOMSReadsDoNotFollowRedirects(t *testing.T) {
	var destinationCalls atomic.Int64
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		destinationCalls.Add(1)
		http.Error(w, "unexpected redirect", http.StatusTeapot)
	}))
	defer destination.Close()

	var originCalls atomic.Int64
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		originCalls.Add(1)
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-MBX-APIKEY") != "fixture" || r.URL.Query().Get("signature") == "" {
			t.Error("expected a signed non-OAuth request")
		}
		http.Redirect(w, r, destination.URL+r.URL.RequestURI(), http.StatusTemporaryRedirect)
	}))
	defer origin.Close()

	ctx := context.Background()
	c := binance.NewClient("fixture", "fixture-secret", origin.URL)

	if _, err := oms.SpotPartnerCustomers(ctx, c, oms.CustomerFilter{}); err == nil {
		t.Error("Spot treated redirect as success")
	}
	if _, err := oms.Overview(ctx, c, oms.COINM); err == nil {
		t.Error("Futures treated redirect as success")
	}
	if _, err := oms.CustomerID(ctx, c, oms.PortfolioMargin, "fixture-broker"); err == nil {
		t.Error("Portfolio Margin treated redirect as success")
	}
	if got := originCalls.Load(); got != 3 {
		t.Errorf("expected three signed reads, got %d", got)
	}
	if got := destinationCalls.Load(); got != 0 {
		t.Errorf("credentialed requests followed %d redirects", got)
	}
}

func TestSignedOMSReadsRejectInvalidSuccessBodies(t *testing.T) {
	for _, payload := range []string{"null", "[] []", `[{"customerId":123}]`, "["} {
		t.Run(payload, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, payload)
			}))
			defer s.Close()
			c := binance.NewClient("fixture", "fixture-secret", s.URL)
			result, err := oms.SpotPartnerCustomers(context.Background(), c, oms.CustomerFilter{})
			if err == nil || result != nil {
				t.Errorf("invalid payload returned %+v, %v", result, err)
			}
		})
	}
}
