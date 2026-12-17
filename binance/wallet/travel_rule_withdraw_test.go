package wallet_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestTravelRuleWithdrawalSubmission(t *testing.T) {
	q, err := wallet.NewTravelRuleQuestionnaire([]byte(dummyTravelAnswers))
	if err != nil {
		t.Fatal(err)
	}
	pii, err := wallet.NewTravelRulePII([]byte(dummyBrokerPII))
	if err != nil {
		t.Fatal(err)
	}
	spot := wallet.WithdrawalWalletSpot
	fee := false
	opts := wallet.TravelRuleWithdrawalOptions{Coin: "ETH", Address: "synthetic-only", Amount: "0.000000000000000000001", Network: "ETH", AddressTag: "demo tag +/=", AddressName: "demo name", WithdrawOrderID: "sample-id", Wallet: &spot, FeeToDestination: &fee, Questionnaire: q}
	for _, tc := range []struct {
		route, nameField string
		broker           bool
	}{
		{"/sapi/v1/localentity/withdraw/apply", "name", false},
		{"/sapi/v1/localentity/broker/withdraw/apply", "addressName", true},
	} {
		t.Run(tc.route, func(t *testing.T) {
			params := map[string]string{"coin": "ETH", "address": "synthetic-only", "amount": "0.000000000000000000001", "questionnaire": dummyTravelAnswers, "network": "ETH", "addressTag": "demo tag +/=", "withdrawOrderId": "sample-id", "walletType": "0", "transactionFeeFlag": "false", tc.nameField: "demo name"}
			if tc.broker {
				params["originatorPii"] = dummyBrokerPII
			}
			s := newTravelFormServer(t, http.MethodPost, tc.route, params)
			defer s.Close()
			c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
			c.TimeOffset = 5000
			var out *wallet.TravelRuleSubmission
			var err error
			if tc.broker {
				broker := wallet.BrokerTravelRuleWithdrawalOptions{TravelRuleWithdrawalOptions: opts, Originator: pii}
				if strings.Contains(fmt.Sprintf("%+v %#v", broker, broker), "synthetic-only") {
					t.Error("broker fmt exposes destination")
				}
				out, err = wallet.SubmitBrokerTravelRuleWithdrawal(context.Background(), c, broker)
			} else {
				out, err = wallet.SubmitTravelRuleWithdrawal(context.Background(), c, opts)
			}
			if err != nil || out.TravelRuleID != 9007199254740995 || !out.Accepted {
				t.Fatalf("withdraw submission: %+v %v", out, err)
			}
		})
	}
}

func TestTravelRuleWithdrawalNoRetry(t *testing.T) {
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		fmt.Fprint(w, `{"code":-1000,"msg":"unknown outcome"}`)
	}))
	defer s.Close()
	q, err := wallet.NewTravelRuleQuestionnaire([]byte(dummyTravelAnswers))
	if err != nil {
		t.Fatal(err)
	}
	opts := wallet.TravelRuleWithdrawalOptions{Coin: "BTC", Address: "synthetic-only", Amount: "1", Questionnaire: q}
	_, err = wallet.SubmitTravelRuleWithdrawal(context.Background(), binance.NewClient("key", "secret", s.URL), opts)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1000 || calls.Load() != 1 {
		t.Fatalf("expected one attempt and underlying API error, got %v (%d calls)", err, calls.Load())
	}
	opts.Amount = "1e400"
	if _, err := wallet.SubmitTravelRuleWithdrawal(context.Background(), nil, opts); err == nil {
		t.Fatal("accepted invalid amount")
	}
	pii, err := wallet.NewTravelRulePII([]byte(dummyBrokerPII))
	if err != nil {
		t.Fatal(err)
	}
	opts.Amount = "1"
	if _, err := wallet.SubmitBrokerTravelRuleWithdrawal(context.Background(), nil, wallet.BrokerTravelRuleWithdrawalOptions{TravelRuleWithdrawalOptions: opts, Originator: pii}); err == nil {
		t.Fatal("accepted broker withdrawal without client order ID")
	}
}
