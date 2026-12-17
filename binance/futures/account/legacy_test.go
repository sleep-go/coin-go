package account

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestLegacyContracts(t *testing.T) {
	t.Run("GetAccountV2", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v2/account", "", `{"feeTier":2}`)
		got, err := GetAccountV2(context.Background(), client)
		if err != nil || got == nil || got.FeeTier != 2 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetBalancesV2", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v2/balance", "", `[{"accountAlias":"foo"}]`)
		got, err := GetBalancesV2(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].AccountAlias != "foo" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetPositionRiskV2", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v2/positionRisk", "symbol=BTCUSDT", `[{"entryPrice":"60000.23"}]`)
		got, err := GetPositionRiskV2(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].EntryPrice != "60000.23" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
