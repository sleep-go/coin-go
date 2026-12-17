package base

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGetUsesConfiguredClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Test-Transport") != "configured" {
			t.Error("request bypassed configured transport")
		}
		if r.Method != http.MethodGet || r.Header.Get("Accept") != "application/json" {
			t.Errorf("unexpected method %s or Accept header %q", r.Method, r.Header.Get("Accept"))
		}
		if want := "/events?limit=2&name=a%26b&name=c"; r.RequestURI != want {
			t.Errorf("URI = %q, want %q", r.RequestURI, want)
		}
	}))
	defer server.Close()
	hc := server.Client()
	transport := hc.Transport
	hc.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.Header.Set("X-Test-Transport", "configured")
		return transport.RoundTrip(r)
	})
	c := NewClient(hc, false)
	c.baseUrl = server.URL
	resp, err := c.Get("/events?limit=2", url.Values{"name": {"a&b", "c"}})
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestGetNilClientAndNoQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.RequestURI != "/events" {
			t.Errorf("unexpected URI %q", r.RequestURI)
		}
	}))
	defer server.Close()
	c := NewClient(nil, true)
	c.baseUrl = server.URL
	resp, err := c.Get("/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
}

func TestGetMalformedPath(t *testing.T) {
	c := NewClient(nil, false)
	c.baseUrl = "http://127.0.0.1:0"
	if _, err := c.Get("/%zz", nil); err == nil {
		t.Error("expected invalid URL error")
	}
}
