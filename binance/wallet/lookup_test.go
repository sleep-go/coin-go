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

func TestWalletLookups(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"GET /sapi/v1/capital/deposit/address/list", map[string]string{"coin": "ETH", "network": "ARBITRUM"}, `[{"coin":"ETH","address":"fixture","tag":"","isDefault":1}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.ListDepositAddresses(ctx, c, "ETH", "ARBITRUM")
			if err != nil || len(v) != 1 || v[0].IsDefault != 1 {
				t.Fatalf("deposit address list: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/capital/withdraw/address/list", map[string]string{}, `[{"coin":"ETH","name":"fixture","whiteStatus":true}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.ListWithdrawalAddresses(ctx, c)
			if err != nil || len(v) != 1 || !v[0].WhiteStatus {
				t.Fatalf("withdrawal address list: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/assetDetail", map[string]string{"asset": "BTC"}, `{"BTC":{"minWithdrawAmount":"8","withdrawFee":0.000000000000000000000000001}}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetAssetDetails(ctx, c, "BTC")
			if err != nil || v["BTC"].WithdrawFee.String() != "0.000000000000000000000000001" {
				t.Fatalf("asset detail: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/assetDividend", map[string]string{"asset": "ETH", "limit": "20", "startTime": "2", "endTime": "4"}, `{"total":1,"rows":[{"id":9007199254740995,"direction":-1}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetDividendHistory(ctx, c, wallet.DividendFilter{Asset: "ETH", Limit: 20, StartTime: 2, EndTime: 4})
			if err != nil || v.Total != 1 || len(v.Rows) != 1 || v.Rows[0].Direction != -1 || v.Rows[0].ID != 9007199254740995 {
				t.Fatalf("dividend history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/transfer", map[string]string{"type": "ISOLATEDMARGIN_ISOLATEDMARGIN", "fromSymbol": "BTCUSDT", "toSymbol": "BNBUSDT", "current": "2", "size": "3"}, `{"total":1,"rows":[{"tranId":14,"timestamp":42,"amount":"15.000000000000000000000001"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetTransferHistory(ctx, c, wallet.TransferFilter{Type: "ISOLATEDMARGIN_ISOLATEDMARGIN", FromSymbol: "BTCUSDT", ToSymbol: "BNBUSDT", Current: 2, Size: 3})
			if err != nil || v.Total != 1 || len(v.Rows) != 1 || v.Rows[0].Amount != "15.000000000000000000000001" {
				t.Fatalf("transfer history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/dribblet", map[string]string{"accountType": "MARGIN", "startTime": "1", "endTime": "9"}, `{"total":1,"userAssetDribblets":[{"userAssetDribbletDetails":[{"transferedAmount":"0.002"}]}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetDustHistory(ctx, c, wallet.DustHistoryFilter{AccountType: "MARGIN", StartTime: 1, EndTime: 9})
			if err != nil || len(v.UserAssetDribblets) != 1 || len(v.UserAssetDribblets[0].UserAssetDribbletDetails) != 1 || v.UserAssetDribblets[0].UserAssetDribbletDetails[0].TransferredAmount != "0.002" {
				t.Fatalf("dust history: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/asset/dust-convert/query-convertible-assets", map[string]string{"targetAsset": "BTC", "accountType": "SPOT", "dustQuotaAssetToTargetAssetPrice": "0.000000000015"}, `{"dribbletBase":"10","details":[{"asset":"AR","toTargetAssetOffExchange":"0.03607184"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetDustQuote(ctx, c, wallet.DustQuoteFilter{TargetAsset: "BTC", AccountType: "SPOT", DustQuotaAssetToTargetAssetPrice: "0.000000000015"})
			if err != nil || len(v.Details) != 1 || v.Details[0].ToTargetAssetOffExchange != "0.03607184" {
				t.Fatalf("dust quote: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/ledger-transfer/cloud-mining/queryByPage", map[string]string{"asset": "BTC", "clientTranId": "fixture", "tranId": "987", "startTime": "1", "endTime": "9"}, `{"total":1,"rows":[{"type":249,"status":"S"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetMiningPaymentHistory(ctx, c, wallet.MiningPaymentFilter{Asset: "BTC", ClientTranID: "fixture", TranID: 987, StartTime: 1, EndTime: 9})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].Type != 249 {
				t.Fatalf("cloud mining history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/asset/custody/transfer-history", map[string]string{"email": "demo+sub@example.invalid", "type": "DELEGATE", "asset": "BTC", "startTime": "10", "endTime": "90"}, `{"total":1,"rows":[{"clientTranId":"293915932290879488","transferType":"Delegate"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetDelegationHistory(ctx, c, wallet.DelegationFilter{Email: "demo+sub@example.invalid", Type: "DELEGATE", Asset: "BTC", StartTime: 10, EndTime: 90})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].ClientTranID != "293915932290879488" {
				t.Fatalf("delegation history: %+v %v", v, err)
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
