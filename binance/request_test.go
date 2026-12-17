package binance

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOptionalQueryValues(t *testing.T) {
	type id uint64
	zero := uint64(0)
	for _, tc := range []struct {
		name  string
		value any
		want  string
	}{
		{"nil", nil, ""}, {"typed nil", (*uint64)(nil), ""},
		{"unsigned zero", uint(0), ""}, {"unsigned byte", uint8(8), "8"},
		{"unsigned short", uint16(16), "16"}, {"unsigned int", uint32(32), "32"},
		{"named ID", id(1<<64 - 1), "18446744073709551615"},
		{"explicit fromId", &zero, "0"}, {"false", false, "false"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := new(Request).SetOptionalParam("arg", tc.value)
			if r.query.Get("arg") != tc.want || r.query.Has("arg") != (tc.want != "") {
				t.Fatalf("query = %v; want %q", r.query, tc.want)
			}
		})
	}
}

func TestRESTSigningDoesNotMutateRequest(t *testing.T) {
	c := NewClient("test", "test-only", "https://example.invalid")
	c.TimeOffset = 5000
	r := &Request{Method: http.MethodPost, Path: "/test", form: url.Values{"extra": {"a+b"}}}
	r.SetNeedSign(true).SetParam("name", "a b")
	for i := 0; i < 2; i++ {
		req, err := c.request(context.Background(), r)
		if err != nil {
			t.Fatal(err)
		}
		query := req.URL.Query()
		sig := query.Get("signature")
		query.Del("signature")
		if query.Get("timestamp") == "" || query.Get("recvWindow") != "5000" || query.Get("name") != "a b" {
			t.Fatalf("unexpected query: %v", query)
		}
		mac := hmac.New(sha256.New, []byte(c.SecretKey))
		mac.Write([]byte(query.Encode() + r.form.Encode()))
		if sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Errorf("invalid signature on call %d", i+1)
		}
	}
	if got := r.query.Encode(); got != "name=a+b" {
		t.Errorf("signing changed original query: %s", got)
	}
}

type signingTestTransport func(*http.Request) (*http.Response, error)

func (f signingTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSignedRESTRequiresUsableKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ed25519.PrivateKey
		want string
	}{
		{"missing", nil, "signing key required"},
		{"invalid Ed25519", ed25519.PrivateKey{1}, "could not sign"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := NewClient("test-public", "", "https://example.invalid")
			if tc.key != nil {
				c.PrivateKey = tc.key
			}
			transportCalled := false
			c.HTTPClient = &http.Client{Transport: signingTestTransport(func(*http.Request) (*http.Response, error) {
				transportCalled = true
				return nil, http.ErrNotSupported
			})}
			r := (&Request{Method: http.MethodGet, Path: "/test"}).SetNeedSign(true)
			_, err := c.Do(context.Background(), r)
			if transportCalled {
				t.Error("sent signed request without a usable key")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %v; want %q", err, tc.want)
			}
		})
	}
}

func TestRESTInvalidURLLoggingOmitsQuery(t *testing.T) {
	c := NewClient("test-public", "test-secret", "://invalid")
	var logs bytes.Buffer
	c.Debug = true
	c.Logger = log.New(&logs, "", 0)
	r := (&Request{Path: "/test"}).SetNeedSign(true).SetParam("query", "omit-test-query")
	_, err := c.Do(context.Background(), r)
	if err == nil {
		t.Fatal("expected invalid URL error")
	}
	if strings.Contains(logs.String(), "omit-test-query") || strings.Contains(logs.String(), "signature=") {
		t.Error("debug logs included confidential query data")
	}
}

func TestPrivateKeyLoadersRejectInvalidPEM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(path, []byte("not PEM"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadRsaPrivateKey(path); err == nil {
		t.Error("RSA loader accepted invalid PEM")
	}
	if _, err := loadED25519PrivateKey(path); err == nil {
		t.Error("Ed25519 loader accepted invalid PEM")
	}
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadRsaPrivateKey(path); err == nil {
		t.Error("RSA loader accepted an Ed25519 key")
	}
}
