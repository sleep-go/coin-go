package account

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestConfigurationContracts(t *testing.T) {
	t.Run("GetAccountConfig", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/accountConfig", "", `{"feeTier":2}`)
		got, err := GetAccountConfig(context.Background(), client)
		if err != nil || got == nil || got.FeeTier != 2 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolConfig", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/symbolConfig", "symbol=BTCUSDT", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetSymbolConfig(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetCommissionRate", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/commissionRate", "symbol=BTCUSDT", `{"symbol":"BTCUSDT"}`)
		got, err := GetCommissionRate(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetMultiAssetsMode", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/multiAssetsMargin", "", `{"multiAssetsMargin":true}`)
		got, err := GetMultiAssetsMode(context.Background(), client)
		if err != nil || got == nil || got.MultiAssetsMargin != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPositionMode", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/positionSide/dual", "", `{"dualSidePosition":true}`)
		got, err := GetPositionMode(context.Background(), client)
		if err != nil || got == nil || got.DualSidePosition != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetFeeBurn", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/feeBurn", "", `{"feeBurn":true}`)
		got, err := GetFeeBurn(context.Background(), client)
		if err != nil || got == nil || got.FeeBurn != true {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetFeeBurn", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/feeBurn", "feeBurn=false", `{"code":200}`)
		got, err := SetFeeBurn(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 200 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOrderRateLimits", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/rateLimit/order", "", `[{"rateLimitType":"ORDERS"}]`)
		got, err := GetOrderRateLimits(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].RateLimitType != "ORDERS" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPortfolioMarginInfo", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/pmAccountInfo", "asset=USDT", `{"maxWithdrawAmountUSD":"12.50"}`)
		got, err := GetPortfolioMarginInfo(context.Background(), client, "USDT")
		if err != nil || got == nil || got.MaxWithdrawAmountUSD != "12.50" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradingStatus", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/apiTradingStatus", "symbol=BTCUSDT", `{"indicators":{"ETHUSDT":[{"indicator":"UFR","value":0.5}]}}`)
		got, err := GetTradingStatus(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || len(got.Indicators["ETHUSDT"]) != 1 || got.Indicators["ETHUSDT"][0].Value != "0.5" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetLeverageBrackets", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/leverageBracket", "", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetLeverageBrackets(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolLeverageBrackets", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/leverageBracket", "symbol=BTCUSDT", `{"symbol":"BTCUSDT"}`)
		got, err := GetSymbolLeverageBrackets(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
