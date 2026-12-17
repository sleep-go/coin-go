package binance

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestCredentialedRESTRequestsDoNotFollowRedirects(t *testing.T) {
	for _, tt := range []struct {
		name, method string
		signed       bool
		status       int
	}{
		{"signed write 307", http.MethodPost, true, http.StatusTemporaryRedirect},
		{"signed write 308", http.MethodPost, true, http.StatusPermanentRedirect},
		{"signed query", http.MethodGet, true, http.StatusTemporaryRedirect},
		{"key-only query", http.MethodGet, false, http.StatusTemporaryRedirect},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var count int
			client := NewClient("test-key", "fixture-secret", "https://original.invalid")
			client.HTTPClient = &http.Client{Transport: signingTestTransport(func(req *http.Request) (*http.Response, error) {
				count++
				return &http.Response{StatusCode: tt.status, Header: http.Header{"Location": {"https://redirect.invalid/another"}}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
			})}
			req := (&Request{Method: tt.method, Path: "/fixture"}).SetNeedSign(tt.signed)
			if tt.method == http.MethodPost {
				req.SetFormParam("fixture", "synthetic-body")
			}
			got, err := client.Do(context.Background(), req)
			if got != nil {
				got.Body.Close()
			}
			if err != nil || got == nil || got.StatusCode != tt.status || count != 1 {
				t.Fatalf("response=%v, error=%v, attempts=%d", got != nil, err, count)
			}
			if client.HTTPClient.CheckRedirect != nil {
				t.Error("caller client altered")
			}
		})
	}
}

func TestPublicRESTKeepsCustomRedirectBehavior(t *testing.T) {
	client := NewClient("", "", "https://original.invalid")
	var count int
	client.HTTPClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }, Transport: signingTestTransport(func(req *http.Request) (*http.Response, error) {
		count++
		r := &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("{}")), Request: req}
		if count == 1 {
			r.StatusCode = http.StatusTemporaryRedirect
			r.Header.Set("Location", "https://redirect.invalid/another")
		}
		return r, nil
	})}
	resp, err := client.Do(context.Background(), &Request{Method: http.MethodGet, Path: "/fixture"})
	if resp != nil {
		resp.Body.Close()
	}
	if err != nil || resp == nil || resp.StatusCode != http.StatusOK || count != 2 {
		t.Fatalf("public redirect failed: %v, %d", err, count)
	}
}
