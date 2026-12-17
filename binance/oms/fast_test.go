package oms

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

const fixtureBearer = "fixture-oauth.opaque+token_/~=="

func TestFastUserStatus(t *testing.T) {
	if fastStatusEndpoint != "https://www.binanceapis.com/oauth-api/v1/api-key/user-status" {
		t.Fatal("unexpected Fast API production endpoint")
	}
	for _, exists := range []bool{false, true} {
		t.Run(fmt.Sprint(exists), func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RequestURI() != "/oauth-api/v1/api-key/user-status" || r.Method != "GET" || r.Header.Get("X-MBX-APIKEY") != "" || r.ContentLength != 0 || r.Header.Get("Authorization") != "Bearer "+fixtureBearer {
					t.Error("unexpected Fast API request")
				}
				fmt.Fprintf(w, `{"code":"000000","message":"null","data":{"isExistFutureAccount":%t},"success":true}`, exists)
			}))
			defer s.Close()
			got, err := fastUserStatus(context.Background(), s.Client(), s.URL+"/oauth-api/v1/api-key/user-status", fixtureBearer)
			if err != nil || got == nil || got.HasFuturesAccount != exists {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestFastUserStatusFailures(t *testing.T) {
	var redirected atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { redirected.Add(1) }))
	defer target.Close()
	for _, tc := range []struct {
		name    string
		status  int
		payload string
	}{
		{"bad envelope", 200, `{"code":"000000","success":true,"data":{}}`},
		{"null account", 200, `{"code":"000000","success":true,"data":{"isExistFutureAccount":null}}`},
		{"API denial", 200, `{"code":"` + fixtureBearer + `","message":"` + fixtureBearer + `","success":false}`},
		{"HTTP denial", 401, fixtureBearer},
		{"malformed", 200, fixtureBearer},
		{"oversized", 200, strings.Repeat(" ", 1024*1024+1)},
		{"redirect", 307, fixtureBearer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.status == 307 {
					w.Header().Set("Location", target.URL+"/"+fixtureBearer)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.payload)
			}))
			defer s.Close()
			got, err := fastUserStatus(context.Background(), s.Client(), s.URL, fixtureBearer)
			if got != nil || err == nil || strings.Contains(err.Error(), fixtureBearer) {
				t.Error("expected redacted failure")
			}
		})
	}
	if redirected.Load() != 0 {
		t.Error("followed redirect")
	}
}

func TestFastUserStatusRejectsMalformedTokenAndPreservesCancellation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") }))
	defer s.Close()
	for _, token := range []string{"", "=abc", "abc=d", "Bearer fake", "first\nsecond", "你好"} {
		if _, err := fastUserStatus(context.Background(), s.Client(), s.URL, token); err == nil {
			t.Error("invalid token accepted")
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := fastUserStatus(ctx, s.Client(), s.URL, fixtureBearer); !errors.Is(err, context.Canceled) {
		t.Error("cancellation not preserved")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFastUserStatusRedactsTransportErrors(t *testing.T) {
	c := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("transport failure echoed %s", r.Header.Get("Authorization"))
	})}
	result, err := fastUserStatus(context.Background(), c, fastStatusEndpoint, fixtureBearer)
	if result != nil || err == nil || strings.Contains(err.Error(), fixtureBearer) {
		t.Error("expected a redacted transport failure")
	}
}
