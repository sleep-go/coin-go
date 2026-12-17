package binance

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestSignedTransportErrorOmitsQueryAndPreservesCause(t *testing.T) {
	failure := errors.New("fixture transport failed")
	client := NewClient("fixture-key", "fixture-secret", "https://example.invalid")
	client.HTTPClient = &http.Client{Transport: signingTestTransport(func(r *http.Request) (*http.Response, error) { return nil, failure })}
	request := (&Request{Method: http.MethodGet, Path: "/fixture"}).SetNeedSign(true).SetParam("memo", "private-fixture")
	resp, err := client.Do(context.Background(), request)
	var urlErr *url.Error
	if resp != nil || !errors.Is(err, failure) || !errors.As(err, &urlErr) {
		t.Fatal("transport cause or type lost")
	}
	if strings.Contains(err.Error(), "private-fixture") || strings.Contains(err.Error(), "signature=") || urlErr.URL != "/fixture" {
		t.Fatal("transport error exposed query or lost route")
	}
}
