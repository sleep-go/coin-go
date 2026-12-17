package binance_test

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestSigningClientConstructors(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	_, edKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name      string
		key       crypto.Signer
		newClient func(string, string, ...string) (*binance.Client, error)
		legacy    func(string, string, ...string) *binance.Client
	}{
		{"RSA", rsaKey, binance.NewRSAClient, binance.NewRsaClient},
		{"Ed25519", edKey, binance.NewEd25519Client, binance.NewED25519Client},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "key.pem")
			if c, err := tc.newClient("test-id", path); err == nil || c != nil {
				t.Fatalf("missing file: client nil = %v, error = %v", c == nil, err)
			}
			if err := os.WriteFile(path, []byte("not a PEM file"), 0600); err != nil {
				t.Fatal(err)
			}
			if c, err := tc.newClient("test-id", path); err == nil || c != nil {
				t.Fatalf("malformed key: client nil = %v, error = %v", c == nil, err)
			}
			der, err := x509.MarshalPKCS8PrivateKey(tc.key)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0600); err != nil {
				t.Fatal(err)
			}
			const endpoint = "https://example.invalid"
			c, err := tc.newClient("test-id", path, endpoint)
			if err != nil {
				t.Fatal(err)
			}
			if c.APIKey != "test-id" || c.BaseURL != endpoint || c.HTTPClient != http.DefaultClient || c.Logger == nil || c.PrivateKey == nil {
				t.Fatal("constructor did not preserve client defaults or signer")
			}
			wantPublic, err := x509.MarshalPKIXPublicKey(tc.key.Public())
			if err != nil {
				t.Fatal(err)
			}
			gotPublic, err := x509.MarshalPKIXPublicKey(c.PrivateKey.Public())
			if err != nil || string(gotPublic) != string(wantPublic) {
				t.Fatalf("incorrect signer: %v", err)
			}
			if tc.legacy("test-id", path, endpoint).PrivateKey == nil {
				t.Fatal("legacy constructor lost signer")
			}
		})
	}
}
