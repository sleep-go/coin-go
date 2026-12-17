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

func TestTravelRuleHistories(t *testing.T) {
	f := false
	z := int64(0)
	for _, tt := range []struct {
		path, query, body string
		call              func(*testing.T, *binance.Client)
	}{
		{"/sapi/v1/localentity/deposit/history", "offset=0&pendingQuestionnaire=false&trId=101%2C102&travelRuleStatus=0", `[{"trId":9007199254740993,"amount":"0.0000000000001","travelRuleStatusV2":"PENDING","requireQuestionnaire":false}]`,
			func(t *testing.T, c *binance.Client) {
				o, err := wallet.GetTravelRuleDepositHistoryV1(context.Background(), c, wallet.TravelRuleDepositFilterV1{TravelRuleIDs: "101,102", TravelRuleStatus: &z, PendingQuestionnaire: &f, Page: wallet.TravelRuleHistoryPage{Offset: &z}})
				if err != nil || len(o) != 1 || o[0].TravelRuleID != 9007199254740993 || o[0].TravelRuleStatusV2 != "PENDING" || o[0].Amount != "0.0000000000001" || o[0].RequireQuestionnaire == nil || *o[0].RequireQuestionnaire {
					t.Fatalf("deposit v1: %+v, %v", o, err)
				}
			}},
		{"/sapi/v2/localentity/deposit/history", "coin=ETH&depositId=9007199254740993&retrieveQuestionnaire=false", `[{"depositId":"00123","travelRuleReqStatus":0,"questionnaire":{"vaspName":"Fixture Exchange","depositOriginator":0}}]`,
			func(t *testing.T, c *binance.Client) {
				o, err := wallet.GetTravelRuleDepositHistoryV2(context.Background(), c, wallet.TravelRuleDepositFilterV2{DepositID: 9007199254740993, RetrieveQuestionnaire: &f, Page: wallet.TravelRuleHistoryPage{Coin: "ETH"}})
				if err != nil || len(o) != 1 || o[0].DepositID != "00123" || o[0].Questionnaire == nil || o[0].Questionnaire.DepositOriginator == nil || *o[0].Questionnaire.DepositOriginator != 0 {
					t.Fatalf("deposit v2: %+v, %v", o, err)
				}
			}},
		{"/sapi/v1/localentity/withdraw/history", "network=ETH&offset=0&travelRuleStatus=0&withdrawOrderId=test-id", `[{"id":"00123","trId":9007199254740993,"walletType":0,"withdrawalStatus":6}]`,
			func(t *testing.T, c *binance.Client) {
				o, err := wallet.GetTravelRuleWithdrawalHistoryV1(context.Background(), c, wallet.TravelRuleWithdrawalFilter{WithdrawOrderID: "test-id", TravelRuleStatus: &z, Page: wallet.TravelRuleHistoryPage{Network: "ETH", Offset: &z}})
				if err != nil || len(o) != 1 || o[0].ID != "00123" || o[0].TravelRuleID != 9007199254740993 || o[0].WalletType == nil || *o[0].WalletType != 0 {
					t.Fatalf("withdraw v1: %+v, %v", o, err)
				}
			}},
		{"/sapi/v2/localentity/withdraw/history", "trId=101%2C102&txId=test-tx", `[{"id":"00124","transactionFee":"0.000000000007"}]`,
			func(t *testing.T, c *binance.Client) {
				o, err := wallet.GetTravelRuleWithdrawalHistoryV2(context.Background(), c, wallet.TravelRuleWithdrawalFilter{TravelRuleIDs: "101,102", TransactionID: "test-tx"})
				if err != nil || len(o) != 1 || o[0].ID != "00124" || o[0].TransactionFee != "0.000000000007" {
					t.Fatalf("withdraw v2: %+v, %v", o, err)
				}
			}},
	} {
		t.Run(tt.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				sig := q.Get("signature")
				q.Del("signature")
				mac := hmac.New(sha256.New, []byte("fixture-secret"))
				mac.Write([]byte(q.Encode()))
				if r.Method != http.MethodGet || r.URL.Path != tt.path || r.Header.Get("X-MBX-APIKEY") != "test-key" || q.Get("timestamp") == "" || sig != hex.EncodeToString(mac.Sum(nil)) {
					t.Error("incorrect signed route")
				}
				q.Del("timestamp")
				if q.Encode() != tt.query {
					t.Errorf("query %q want %q", q.Encode(), tt.query)
				}
				fmt.Fprint(w, tt.body)
			}))
			defer s.Close()
			tt.call(t, binance.NewClient("test-key", "fixture-secret", s.URL))
		})
	}
}
