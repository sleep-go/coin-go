// Package contracttest checks USD-M request contracts against a loopback server.
package contracttest

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

// Auth identifies the credentials required to call an endpoint.
type Auth uint8

const (
	Public Auth = iota
	APIKey
	Signed
)

// Client checks the exact method, path, auth and encoded business parameters.
// The test must make exactly one request, even when the response is empty.
func Client(t *testing.T, auth Auth, method, path, query, response string) *binance.Client {
	t.Helper()
	var key, secret string
	if auth != Public {
		key = "test-key"
	}
	if auth == Signed {
		secret = "test-secret"
	}
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("X-MBX-APIKEY") != key {
			t.Error("unexpected API key")
		}
		q := r.URL.Query()
		if auth == Signed {
			sig := q.Get("signature")
			q.Del("signature")
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write([]byte(q.Encode()))
			if q.Get("timestamp") == "" || sig != hex.EncodeToString(mac.Sum(nil)) {
				t.Error("missing timestamp or invalid signature")
			}
			q.Del("timestamp")
		}
		if r.Method != method || r.URL.Path != path || q.Encode() != query {
			t.Errorf("got %s %s?%s; want %s %s?%s", r.Method, r.URL.Path, q.Encode(), method, path, query)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, response)
	}))
	t.Cleanup(func() {
		s.Close()
		if n := calls.Load(); n != 1 {
			t.Errorf("got %d requests; want 1", n)
		}
	})
	return binance.NewClient(key, secret, s.URL)
}
