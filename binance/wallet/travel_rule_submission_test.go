package wallet_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
)

const dummyTravelAnswers = `{"demo":"测试 +/=&"}`
const dummyBrokerPII = `{"piiType":1,"latinName":"Fictitious Fixture Entity","registrationCountry":"zz"}`

func newTravelFormServer(t *testing.T, method, path string, params map[string]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method || r.URL.Path != path || r.URL.RawQuery != "" || r.Header.Get("X-MBX-APIKEY") != "fixture-key" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
			t.Errorf("unexpected signed form request: %s %s", r.Method, r.URL)
		}
		wire, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
			return
		}
		q, err := url.ParseQuery(string(wire))
		if err != nil {
			t.Error(err)
			return
		}
		signature := q.Get("signature")
		q.Del("signature")
		hash := hmac.New(sha256.New, []byte("fixture-secret"))
		fmt.Fprint(hash, q.Encode())
		if signature != hex.EncodeToString(hash.Sum(nil)) || q.Get("timestamp") == "" {
			t.Error("expected timestamp and exact body HMAC")
		}
		q.Del("timestamp")
		if q.Get("recvWindow") != "5000" {
			t.Error("expected recvWindow in signed form")
		}
		q.Del("recvWindow")
		if len(q) != len(params) {
			t.Errorf("unexpected form field count: %d", len(q))
		}
		for k, want := range params {
			if q.Get(k) != want {
				t.Errorf("incorrect %s form value", k)
			}
		}
		fmt.Fprint(w, `{"trId":9007199254740995,"accepted":true,"info":"fixture accepted"}`)
	}))
}

func TestTravelRuleDepositSubmission(t *testing.T) {
	q, err := wallet.NewTravelRuleQuestionnaire([]byte(dummyTravelAnswers))
	if err != nil {
		t.Fatal(err)
	}
	pii, err := wallet.NewTravelRulePII([]byte(dummyBrokerPII))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%v/%#v", q, pii), "Fixture") || strings.Contains(fmt.Sprintf("%v/%#v", q, pii), "测试") {
		t.Fatal("request values leaked in fmt")
	}
	tests := []struct {
		path   string
		params map[string]string
		call   func(context.Context, *binance.Client) (*wallet.TravelRuleSubmission, error)
	}{
		{"/sapi/v1/localentity/deposit/provide-info", map[string]string{"tranId": "9007199254740995", "questionnaire": dummyTravelAnswers}, func(ctx context.Context, c *binance.Client) (*wallet.TravelRuleSubmission, error) {
			return wallet.SubmitDepositQuestionnaireV1(ctx, c, 9007199254740995, q)
		}},
		{"/sapi/v2/localentity/deposit/provide-info", map[string]string{"depositId": "9007199254740995", "questionnaire": dummyTravelAnswers}, func(ctx context.Context, c *binance.Client) (*wallet.TravelRuleSubmission, error) {
			return wallet.SubmitDepositQuestionnaireV2(ctx, c, 9007199254740995, q)
		}},
		{"/sapi/v1/localentity/broker/deposit/provide-info", map[string]string{"depositId": "9007199254740995", "subAccountId": "fake-sub", "questionnaire": dummyTravelAnswers, "beneficiaryPii": dummyBrokerPII, "network": "BTC", "coin": "BTC", "amount": "0.0000000000000000001", "address": "fixture-address", "addressTag": "fake-tag"}, func(ctx context.Context, c *binance.Client) (*wallet.TravelRuleSubmission, error) {
			return wallet.SubmitBrokerDepositQuestionnaire(ctx, c, wallet.BrokerDepositQuestionnaire{DepositID: 9007199254740995, SubAccountID: "fake-sub", Questionnaire: q, Beneficiary: pii, Network: "BTC", Coin: "BTC", Amount: "0.0000000000000000001", Address: "fixture-address", AddressTag: "fake-tag"})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			s := newTravelFormServer(t, http.MethodPut, tt.path, tt.params)
			defer s.Close()
			c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
			c.TimeOffset = 5000
			out, err := tt.call(context.Background(), c)
			if err != nil || out.TravelRuleID != 9007199254740995 || !out.Accepted {
				t.Fatalf("submission: %+v %v", out, err)
			}
		})
	}
}

func TestTravelRuleInvalidSubmission(t *testing.T) {
	for _, s := range []string{"", "null", "[]", "{}", "true", "3", "%7B%7D", `{"answer":true}{}`} {
		if _, err := wallet.NewTravelRuleQuestionnaire([]byte(s)); err == nil {
			t.Errorf("accepted invalid questionnaire %q", s)
		}
	}
	for _, s := range []string{`{"piiType":null}`, `{"piiType":3}`, `{"piiType":1}`, `{"piiType":0,"residenceCountry":"zz","latinNames":[{}]}`} {
		if _, err := wallet.NewTravelRulePII([]byte(s)); err == nil {
			t.Errorf("accepted invalid broker PII %q", s)
		}
	}
	q, err := wallet.NewTravelRuleQuestionnaire([]byte(dummyTravelAnswers))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wallet.SubmitDepositQuestionnaireV1(context.Background(), nil, 0, q); err == nil {
		t.Fatal("accepted zero transfer ID")
	}
	if _, err := wallet.SubmitDepositQuestionnaireV2(context.Background(), nil, 1, wallet.TravelRuleQuestionnaire{}); err == nil {
		t.Fatal("accepted empty questionnaire")
	}
}
