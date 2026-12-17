package margin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMarginSpecialKeyREST(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"GET /sapi/v1/margin/apiKey", map[string]string{"apiKey": "placeholder-key", "symbol": "ETHUSDT"}, `{"apiKey":"placeholder-key","type":"RSA","permissionMode":"TRADE","ip":"192.0.2.1"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetSpecialKey(ctx, c, "placeholder-key", "ETHUSDT")
			if err != nil || v.PermissionMode != "TRADE" || v.Type != "RSA" {
				t.Fatalf("%v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/api-key-list", map[string]string{}, `[{"apiKey":"placeholder-key","apiName":"test-name","permissionMode":"READ"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.ListSpecialKeys(ctx, c, "")
			if err != nil || len(v) != 1 || v[0].APIName != "test-name" || v[0].PermissionMode != "READ" {
				t.Fatalf("%v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/apiKey", map[string]string{"apiName": "our key", "ip": "192.0.2.1,192.0.2.2", "publicKey": "public key +/=\n", "permissionMode": "READ"}, `{"apiKey":"placeholder-key","secretKey":null,"type":"ED25519"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CreateSpecialKey(ctx, c, margin.CreateSpecialKeyOptions{Name: "our key", IPs: []string{"192.0.2.1", "192.0.2.2"}, PublicKey: "public key +/=\n", PermissionMode: "READ"})
			if err != nil || v.Type != "ED25519" || v.SecretKey != nil {
				t.Fatalf("%v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/apiKey", map[string]string{"apiName": "test HMAC"}, `{"apiKey":"redaction-key","secretKey":"redaction-secret","type":"HMAC_SHA256"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.CreateSpecialKey(ctx, c, margin.CreateSpecialKeyOptions{Name: "test HMAC"})
			if err != nil || v.Type != "HMAC_SHA256" || v.SecretKey == nil || *v.SecretKey != "redaction-secret" {
				t.Fatalf("%v %v", v, err)
			}
			for _, fmtstr := range []string{"%v", "%+v", "%#v"} {
				s := fmt.Sprintf(fmtstr, v)
				if strings.Contains(s, "redaction-secret") || strings.Contains(s, "redaction-key") {
					t.Error("credential leaked in formatted output")
				}
			}
		}},
		{"DELETE /sapi/v1/margin/apiKey", map[string]string{"apiName": "test name", "symbol": "ETHUSDT"}, ``, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := margin.DeleteSpecialKey(ctx, c, margin.SpecialKeyReference{Name: "test name", Symbol: "ETHUSDT"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"PUT /sapi/v1/margin/apiKey/ip", map[string]string{"apiKey": "placeholder-key", "ip": "192.0.2.2"}, ``, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := margin.SetSpecialKeyIPs(ctx, c, "placeholder-key", "", []string{"192.0.2.2"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"POST /sapi/v1/margin/exit-special-key-mode", map[string]string{}, `{}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := margin.ExitSpecialKeyMode(ctx, c); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method+" "+r.URL.Path != tt.route || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(h, q.Encode())
				if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
					t.Error("invalid timestamp or signature")
				}
				q.Del("timestamp")
				q.Del("recvWindow")
				if len(q) != len(tt.params) {
					t.Errorf("unexpected parameters: %v", q)
				}
				for k, v := range tt.params {
					if q.Get(k) != v {
						t.Errorf("parameter %s = %q, want %q", k, q.Get(k), v)
					}
				}
				fmt.Fprint(w, tt.response)
			}))
			defer srv.Close()
			tt.call(t, context.Background(), binance.NewClient("test-key", "test-secret", srv.URL))
		})
	}
}

type failTransport struct{}

func (failTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, io.ErrUnexpectedEOF
}

func TestMarginKeyTransportErrorRedactsSignedURL(t *testing.T) {
	c := binance.NewClient("test-key", "test-secret", "https://only-fixture.invalid")
	c.HTTPClient = &http.Client{Transport: failTransport{}}
	_, err := margin.GetSpecialKey(context.Background(), c, "sensitive-key-identifier", "")
	if !errors.Is(err, io.ErrUnexpectedEOF) || strings.Contains(err.Error(), "sensitive-key-identifier") || strings.Contains(err.Error(), "signature") {
		t.Fatalf("invalid transport redaction: %v", err)
	}
}
