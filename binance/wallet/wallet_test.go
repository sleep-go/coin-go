package wallet_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWalletQueries(t *testing.T) {
	ctx := context.Background()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("signature") == "" || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test" {
			t.Error("expected signed request")
		}
		check := func(key, want string) {
			if q.Get(key) != want {
				t.Errorf("unexpected %s: %q", key, q.Get(key))
			}
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /sapi/v1/account/info":
			fmt.Fprint(w, `{"vipLevel":2,"isMarginEnabled":true}`)
		case "GET /sapi/v1/asset/wallet/balance":
			check("quoteAsset", "USDT")
			check("needBalanceDetail", "true")
			fmt.Fprint(w, `[{"walletName":"Spot","activate":true,"balance":"120.000001","assetBalances":[{"asset":"BTC","free":"0.005"}]}]`)
		case "POST /sapi/v3/asset/getUserAsset":
			check("asset", "BTC")
			check("needBtcValuation", "true")
			fmt.Fprint(w, `[{"asset":"BTC","free":"0.000000001","btcValuation":"0.000000001"}]`)
		case "POST /sapi/v1/asset/get-funding-asset":
			if q.Has("asset") {
				t.Error("unexpected asset filter")
			}
			fmt.Fprint(w, `[{"asset":"USD","free":"10"}]`)
		case "GET /sapi/v1/asset/tradeFee":
			check("symbol", "BTCUSDT")
			fmt.Fprint(w, `[{"makerCommission":"0.001"}]`)
		case "GET /sapi/v1/capital/config/getall":
			fmt.Fprint(w, `[{"coin":"BTC","networkList":[{"network":"BTC","withdrawFee":"0.001"}]}]`)
		case "GET /sapi/v1/capital/deposit/address":
			check("coin", "BTC")
			check("network", "BTC")
			fmt.Fprint(w, `{"address":"fixture","tag":"test"}`)
		case "GET /sapi/v1/capital/deposit/hisrec":
			check("coin", "BTC")
			check("status", "0")
			check("includeSource", "true")
			check("txId", "tx +1")
			check("limit", "10")
			fmt.Fprint(w, `[{"id":"9007199254740995","amount":"0.00000001","insertTime":1661493146000,"status":0}]`)
		case "GET /sapi/v1/capital/withdraw/history":
			check("status", "0")
			check("idList", "a,b")
			check("withdrawOrderId", "client")
			fmt.Fprint(w, `[{"id":"withdraw","amount":"9","status":0,"applyTime":"2026-10-01 10:00:00"}]`)
		case "GET /sapi/v1/capital/withdraw/quota":
			fmt.Fprint(w, `{"wdQuota":"10000","usedWdQuota":"0"}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	c := binance.NewClient("test", "fixture", s.URL)
	if v, err := wallet.GetAccountInfo(ctx, c); err != nil || v.VIPLevel != 2 || !v.IsMarginEnabled {
		t.Fatalf("account: %+v %v", v, err)
	}
	if v, err := wallet.GetBalances(ctx, c, wallet.BalanceFilter{QuoteAsset: "USDT", NeedBalanceDetail: true}); err != nil || len(v) != 1 || len(v[0].AssetBalances) != 1 || v[0].AssetBalances[0].Free != "0.005" {
		t.Fatalf("balance: %+v %v", v, err)
	}
	if v, err := wallet.GetUserAssets(ctx, c, wallet.AssetFilter{Asset: "BTC", NeedBTCValuation: true}); err != nil || len(v) != 1 || v[0].BTCValuation != "0.000000001" {
		t.Fatalf("assets: %+v %v", v, err)
	}
	if v, err := wallet.GetFundingAssets(ctx, c, wallet.AssetFilter{}); err != nil || len(v) != 1 || v[0].Free != "10" {
		t.Fatalf("funding: %+v %v", v, err)
	}
	if v, err := wallet.GetTradeFees(ctx, c, "BTCUSDT"); err != nil || len(v) != 1 || v[0].MakerCommission != "0.001" {
		t.Fatalf("fees: %+v %v", v, err)
	}
	if v, err := wallet.GetCoins(ctx, c); err != nil || len(v) != 1 || len(v[0].NetworkList) != 1 || v[0].NetworkList[0].WithdrawFee != "0.001" {
		t.Fatalf("coins: %+v %v", v, err)
	}
	if v, err := wallet.GetDepositAddress(ctx, c, "BTC", "BTC"); err != nil || v.Address != "fixture" {
		t.Fatalf("address: %+v %v", v, err)
	}
	zero := int64(0)
	if v, err := wallet.GetDepositHistory(ctx, c, wallet.DepositFilter{Coin: "BTC", Status: &zero, IncludeSource: true, TxID: "tx +1", Limit: 10}); err != nil || len(v) != 1 || v[0].ID != "9007199254740995" || v[0].InsertTime != 1661493146000 {
		t.Fatalf("deposits: %+v %v", v, err)
	}
	if v, err := wallet.GetWithdrawalHistory(ctx, c, wallet.WithdrawalFilter{Status: &zero, IDs: []string{"a", "b"}, WithdrawOrderID: "client"}); err != nil || len(v) != 1 || v[0].ID != "withdraw" {
		t.Fatalf("withdrawals: %+v %v", v, err)
	}
	if v, err := wallet.GetWithdrawalQuota(ctx, c); err != nil || v.WDQuota != "10000" {
		t.Fatalf("quota: %+v %v", v, err)
	}
}

func TestWalletErrors(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(400)
		fmt.Fprint(w, `{"code":-1021,"msg":"invalid timestamp"}`)
	}))
	defer s.Close()
	c := binance.NewClient("test", "fixture", s.URL)
	_, err := wallet.GetAccountInfo(context.Background(), c)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1021 {
		t.Fatalf("API error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := wallet.GetBalances(ctx, c, wallet.BalanceFilter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
