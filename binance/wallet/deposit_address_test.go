package wallet_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
)

func TestDepositAddressWithLightningAmount(t *testing.T) {
	const amount = "0.00000100"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sapi/v1/capital/deposit/address" || r.Header.Get("X-MBX-APIKEY") != "offline-key" {
			t.Errorf("unexpected address lookup: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		signature := q.Get("signature")
		q.Del("signature")
		h := hmac.New(sha256.New, []byte("offline-secret"))
		fmt.Fprint(h, q.Encode())
		if !hmac.Equal([]byte(signature), []byte(hex.EncodeToString(h.Sum(nil)))) {
			t.Error("amount must be covered by the normal REST signature")
		}
		if q.Get("coin") != "BTC" || q.Get("network") != "LIGHTNING" || q.Get("amount") != amount || q.Get("timestamp") == "" {
			t.Errorf("unexpected signed address lookup parameters: %v", q)
		}
		fmt.Fprint(w, `{"address":"mock-lightning-invoice","coin":"BTC","tag":"","url":""}`)
	}))
	defer server.Close()

	c := binance.NewClient("offline-key", "offline-secret", server.URL)
	got, err := wallet.GetDepositAddressWithOptions(context.Background(), c, wallet.DepositAddressOptions{
		Coin: "BTC", Network: "LIGHTNING", Amount: amount,
	})
	if err != nil || got == nil || got.Address != "mock-lightning-invoice" {
		t.Fatalf("lookup returned %+v, %v", got, err)
	}
}

func TestDepositAddressOptionsRejectInvalidAmountBeforeNetwork(t *testing.T) {
	for _, tc := range []wallet.DepositAddressOptions{
		{Network: "LIGHTNING", Amount: "1"},
		{Coin: "BTC", Network: "LIGHTNING"},
		{Coin: "BTC", Network: "lightning"},
		{Coin: "BTC", Network: "LIGHTNING", Amount: "0"},
		{Coin: "BTC", Network: "LIGHTNING", Amount: "1e-6"},
		{Coin: "BTC", Network: "BTC", Amount: "-1"},
	} {
		if _, err := wallet.GetDepositAddressWithOptions(context.Background(), nil, tc); err == nil {
			t.Errorf("accepted invalid options: %+v", tc)
		}
	}
}
