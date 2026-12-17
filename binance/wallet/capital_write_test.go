package wallet_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCapitalWrites(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/capital/deposit/credit-apply", map[string]string{"depositId": "9100000000000001", "txId": "dummy/test", "subAccountId": "sub", "subUserId": "103"}, `{"code":"000000","message":"success","data":true,"success":true}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.ApplyDepositCredit(ctx, c, wallet.DepositCreditOptions{DepositID: 9100000000000001, TxID: "dummy/test", SubAccountID: "sub", SubUserID: 103})
			if err != nil || v.Code != "000000" || !v.Data || !v.Success {
				t.Fatalf("deposit credit: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/capital/withdraw/apply", map[string]string{"coin": "ETH", "address": "dummy/test", "amount": "0.000000000000000000000001", "network": "ETH", "name": "Two Words", "withdrawOrderId": "test-1", "walletType": "0", "transactionFeeFlag": "false"}, `{"id":"test-2"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			spot := wallet.WithdrawalWalletSpot
			fee := false
			v, err := wallet.SubmitStandardWithdrawal(ctx, c, wallet.StandardWithdrawalOptions{Coin: "ETH", Address: "dummy/test", Amount: "0.000000000000000000000001", Network: "ETH", Name: "Two Words", WithdrawOrderID: "test-1", Wallet: &spot, FeeToDestination: &fee})
			if err != nil || v.ID != "test-2" {
				t.Fatalf("withdraw apply: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/capital/withdraw/cancel", map[string]string{"id": "test-2"}, `{"success":true}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.CancelWithdrawal(ctx, c, "test-2")
			if err != nil || !v.Success {
				t.Fatalf("withdraw cancel: %+v %v", v, err)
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

func TestCapitalWriteValidation(t *testing.T) {
	ctx := context.Background()
	// A nil client is deliberate: invalid input must never reach transport.
	for _, amount := range []string{"", "0.000", "-.1", "-1", "NaN", "1e6", "1.2.3", "1.", " 1", "1/2"} {
		if _, err := wallet.SubmitStandardWithdrawal(ctx, nil, wallet.StandardWithdrawalOptions{Coin: "ETH", Address: "unused", Amount: amount}); err == nil {
			t.Errorf("accepted invalid amount %q", amount)
		}
	}
	wrong := wallet.WithdrawalWallet(17)
	if _, err := wallet.SubmitStandardWithdrawal(ctx, nil, wallet.StandardWithdrawalOptions{Coin: "ETH", Address: "unused", Amount: "1", Wallet: &wrong}); err == nil {
		t.Error("accepted invalid wallet")
	}
	if _, err := wallet.CancelWithdrawal(ctx, nil, " "); err == nil {
		t.Error("accepted blank cancellation ID")
	}
	if _, err := wallet.ApplyDepositCredit(ctx, nil, wallet.DepositCreditOptions{}); err == nil {
		t.Error("accepted unidentified deposit")
	}
}
