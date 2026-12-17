package derivrest

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

type stub func(*http.Request) (*http.Response, error)

func (f stub) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestMissingCredentials(t *testing.T) {
	c := binance.NewClient("", "", "https://example.invalid")
	c.HTTPClient = &http.Client{Transport: stub(func(*http.Request) (*http.Response, error) { t.Fatal("transport reached"); return nil, nil })}
	for _, auth := range []Auth{APIKey, Signed, Auth(99)} {
		if _, err := Call[struct{}](context.Background(), c, &binance.Request{Method: "GET", Path: "/test"}, auth); err == nil {
			t.Error("expected an error")
		}
	}
	c.APIKey = "fixture"
	if _, err := Call[struct{}](context.Background(), c, &binance.Request{Method: "GET", Path: "/test"}, Signed); err == nil {
		t.Error("missing signer was accepted")
	}
}

func TestEmptyResponses(t *testing.T) {
	for _, tc := range []struct {
		body  string
		valid bool
	}{{"", true}, {"{}", true}, {"null", false}, {"not json", false}, {"{} {}", false}} {
		c := binance.NewClient("test", "", "https://example.invalid")
		c.HTTPClient = &http.Client{Transport: stub(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})}
		_, err := Call[struct{}](context.Background(), c, &binance.Request{Method: "DELETE", Path: "/test"}, APIKey)
		if (err == nil) != tc.valid {
			t.Errorf("body %q: %v", tc.body, err)
		}
	}
}

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := binance.NewClient("", "", "https://example.invalid")
	c.HTTPClient = &http.Client{Transport: stub(func(req *http.Request) (*http.Response, error) {
		return nil, req.Context().Err()
	})}
	if _, err := Call[struct{}](ctx, c, &binance.Request{Method: "GET", Path: "/test"}, Public); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestRejectMalformedCandles(t *testing.T) {
	for _, raw := range []string{`[]`, `[1,2,3]`, `[1,null,"3","1","2","0",2,"0",1,"0","0","0"]`, `[1,2,"3","1","2","0",2,"0",1,"0","0","0"]`} {
		var c Candle
		if json.Unmarshal([]byte(raw), &c) == nil {
			t.Errorf("accepted bad row: %s", raw)
		}
	}
}
