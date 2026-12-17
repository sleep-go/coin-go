package wallet_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
)

func TestCapitalHistoryRejectsUnsupportedLimitsBeforeRequest(t *testing.T) {
	var calls atomic.Int64
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, `[]`)
	}))
	defer s.Close()

	ctx := context.Background()
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	day := (24 * time.Hour).Milliseconds()
	for _, test := range []struct {
		name     string
		deposit  *wallet.DepositFilter
		withdraw *wallet.WithdrawalFilter
	}{
		{name: "deposit-limit", deposit: &wallet.DepositFilter{Limit: 1001}},
		{name: "deposit-90-days", deposit: &wallet.DepositFilter{StartTime: 1, EndTime: 90*day + 1}},
		{name: "deposit-reversed", deposit: &wallet.DepositFilter{StartTime: 3, EndTime: 2}},
		{name: "withdraw-limit", withdraw: &wallet.WithdrawalFilter{Limit: 1001}},
		{name: "withdraw-90-days", withdraw: &wallet.WithdrawalFilter{StartTime: 1, EndTime: 90*day + 1}},
		{name: "withdraw-order-id-7-days", withdraw: &wallet.WithdrawalFilter{WithdrawOrderID: "fixture", StartTime: 1, EndTime: 7*day + 1}},
		{name: "withdraw-46-ids", withdraw: &wallet.WithdrawalFilter{IDs: strings.Split(strings.Repeat("fixture,", 45)+"fixture", ",")}},
		{name: "withdraw-packed-46-ids", withdraw: &wallet.WithdrawalFilter{IDs: []string{strings.Repeat("fixture,", 45) + "fixture"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var err error
			if test.deposit != nil {
				_, err = wallet.GetDepositHistory(ctx, c, *test.deposit)
			} else {
				_, err = wallet.GetWithdrawalHistory(ctx, c, *test.withdraw)
			}
			if err == nil {
				t.Error("expected validation error")
			}
		})
	}
	if got := calls.Load(); got != 0 {
		t.Errorf("unsupported filters reached transport %d times", got)
	}
}

func TestCapitalHistoryValidBoundaryStillSignedAndDecoded(t *testing.T) {
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		got := q.Get("signature")
		q.Del("signature")
		h := hmac.New(sha256.New, []byte("fixture-secret"))
		fmt.Fprint(h, q.Encode())
		if !hmac.Equal([]byte(got), []byte(hex.EncodeToString(h.Sum(nil)))) || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "fixture-key" || r.Method != http.MethodGet {
			t.Error("request was not signed as expected")
		}
		if q.Get("limit") != "1000" || q.Has("offset") {
			t.Errorf("unexpected pagination: %v", q)
		}
		switch r.URL.Path {
		case "/sapi/v1/capital/deposit/hisrec":
			if q.Get("startTime") != "1" || q.Get("endTime") != fmt.Sprint((90*24*time.Hour).Milliseconds()) || q.Get("includeSource") != "true" || q.Get("status") != "0" {
				t.Errorf("unexpected deposit filters: %v", q)
			}
			fmt.Fprint(w, `[{"id":"9007199254740995","amount":"0.000000000000000001","status":0,"sourceAddress":"fixture-source","completeTime":1753053392000}]`)
		case "/sapi/v1/capital/withdraw/history":
			if q.Get("startTime") != "1" || q.Get("endTime") != fmt.Sprint((7*24*time.Hour).Milliseconds()) || q.Get("status") != "7" || q.Get("withdrawOrderId") != "fixture-order" || len(strings.Split(q.Get("idList"), ",")) != 45 {
				t.Errorf("unexpected withdrawal filters: %v", q)
			}
			fmt.Fprint(w, `[{"id":"fixture-withdrawal","status":7,"transactionFee":"0.000000000000000001","walletType":0}]`)
		default:
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer mock.Close()
	c := binance.NewClient("fixture-key", "fixture-secret", mock.URL)
	zero, seven := int64(0), int64(7)
	deposits, err := wallet.GetDepositHistory(context.Background(), c, wallet.DepositFilter{StartTime: 1, EndTime: (90 * 24 * time.Hour).Milliseconds(), IncludeSource: true, Status: &zero, Limit: 1000})
	if err != nil || len(deposits) != 1 || deposits[0].ID != "9007199254740995" || deposits[0].SourceAddress != "fixture-source" || deposits[0].Amount != "0.000000000000000001" || deposits[0].CompleteTime != 1753053392000 {
		t.Fatalf("unexpected deposits: %+v %v", deposits, err)
	}
	IDs := strings.Split(strings.Repeat("fixture,", 44)+"fixture", ",")
	withdrawals, err := wallet.GetWithdrawalHistory(context.Background(), c, wallet.WithdrawalFilter{WithdrawOrderID: "fixture-order", StartTime: 1, EndTime: (7 * 24 * time.Hour).Milliseconds(), Status: &seven, Limit: 1000, IDs: IDs})
	if err != nil || len(withdrawals) != 1 || withdrawals[0].Status != 7 || withdrawals[0].TransactionFee != "0.000000000000000001" {
		t.Fatalf("unexpected withdrawals: %+v %v", withdrawals, err)
	}
}

func TestCapitalHistoryDefaultAndOneSidedBoundsRemainOmitted(t *testing.T) {
	for _, tc := range []struct {
		name     string
		deposit  *wallet.DepositFilter
		withdraw *wallet.WithdrawalFilter
		want     string
	}{
		{name: "default-deposit", deposit: &wallet.DepositFilter{}},
		{name: "end-only-deposit", deposit: &wallet.DepositFilter{EndTime: 1}, want: "endTime=1"},
		{name: "default-withdraw", withdraw: &wallet.WithdrawalFilter{}},
		{name: "withdraw-order-with-server-default-window", withdraw: &wallet.WithdrawalFilter{WithdrawOrderID: "fixture"}, want: "withdrawOrderId=fixture"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				q.Del("signature")
				q.Del("timestamp")
				q.Del("recvWindow")
				if got := q.Encode(); got != tc.want {
					t.Errorf("default query changed: got %q; want %q", got, tc.want)
				}
				fmt.Fprint(w, `[]`)
			}))
			defer server.Close()
			client := binance.NewClient("fixture-key", "fixture-secret", server.URL)
			var err error
			if tc.deposit != nil {
				_, err = wallet.GetDepositHistory(context.Background(), client, *tc.deposit)
			} else {
				_, err = wallet.GetWithdrawalHistory(context.Background(), client, *tc.withdraw)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
