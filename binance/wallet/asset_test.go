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

func TestAssetOperations(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/asset/transfer", map[string]string{"type": "MARGIN_ISOLATEDMARGIN", "asset": "BTC", "amount": "0.000000000000000000000001", "toSymbol": "BTCUSDT"}, `{"tranId":9007199254740995}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.SubmitUniversalTransfer(ctx, c, wallet.UniversalTransferOptions{Type: "MARGIN_ISOLATEDMARGIN", Asset: "BTC", Amount: "0.000000000000000000000001", ToSymbol: "BTCUSDT"})
			if err != nil || v.TranID != 9007199254740995 {
				t.Fatalf("universal transfer: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/bnbBurn", map[string]string{"spotBNBBurn": "false", "interestBNBBurn": "true"}, `{"spotBNBBurn":false,"interestBNBBurn":true}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			f, tv := false, true
			v, err := wallet.SetBNBBurn(ctx, c, wallet.BNBBurnOptions{Spot: &f, Interest: &tv})
			if err != nil || v.SpotBNBBurn || !v.InterestBNBBurn {
				t.Fatalf("BNB burn: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/asset/dust-convert/convert", map[string]string{"asset": "ETH", "accountType": "MARGIN", "clientId": "our/test", "targetAsset": "BTC", "thirdPartyClientId": "ext", "dustQuotaAssetToTargetAssetPrice": "0.012"}, `{"totalTransfered":"0.0001","transferResult":[{"tranId":9007199254740995,"transferedAmount":"0.0001"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.ConvertDust(ctx, c, wallet.DustConvertOptions{Asset: "ETH", AccountType: "MARGIN", ClientID: "our/test", TargetAsset: "BTC", ThirdPartyClientID: "ext", DustQuotaAssetToTargetAssetPrice: "0.012"})
			if err != nil || len(v.TransferResult) != 1 || v.TransferResult[0].TranID != 9007199254740995 || v.TotalTransferred != "0.0001" {
				t.Fatalf("dust convert: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/asset/dust", map[string]string{"asset": "ETH,ADA"}, `{"totalServiceCharge":"0.02","transferResult":[{"fromAsset":"ETH"},{"fromAsset":"ADA"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.ConvertDustToBNB(ctx, c, []string{"ETH", "ADA"}, "")
			if err != nil || len(v.TransferResult) != 2 || v.TotalServiceCharge != "0.02" {
				t.Fatalf("BNB dust convert: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/asset/dust-btc", map[string]string{"accountType": "MARGIN"}, `{"totalTransferBtc":"0.015","details":[{"asset":"ETH","toBNBOffExchange":"0.0015"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetConvertibleDustToBNB(ctx, c, "MARGIN")
			if err != nil || v.TotalTransferBTC != "0.015" || len(v.Details) != 1 || v.Details[0].ToBNBOffExchange != "0.0015" {
				t.Fatalf("BNB dust quote: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/spot/asset/tags", map[string]string{"tag": "Layer1_Layer2,BSC"}, `[{"assetCode":"BNB","trading":true,"tags":["BSC"]}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetSpotAssetTags(ctx, c, []string{"Layer1_Layer2", "BSC"})
			if err != nil || len(v) != 1 || !v[0].Trading || v[0].AssetCode != "BNB" {
				t.Fatalf("asset tags: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/spot/open-symbol-list", map[string]string{}, `[{"openTime":1686161202000,"symbols":["BNBBTC"]}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetOpenSymbols(ctx, c)
			if err != nil || len(v) != 1 || v[0].OpenTime != 1686161202000 || len(v[0].Symbols) != 1 {
				t.Fatalf("open symbols: %+v %v", v, err)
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
				if r.Method == http.MethodGet {
					if signature != "" || q.Has("timestamp") {
						t.Error("expected key-only request")
					}
				} else {
					q.Del("signature")
					h := hmac.New(sha256.New, []byte("test-secret"))
					fmt.Fprint(h, q.Encode())
					if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
						t.Error("invalid timestamp or signature")
					}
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
