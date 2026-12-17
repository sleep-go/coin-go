package trading

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestPositionsContracts(t *testing.T) {
	t.Run("SetInitialLeverage", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/leverage", "leverage=42&symbol=BTCUSDT", `{"leverage":10}`)
		got, err := SetInitialLeverage(context.Background(), client, "BTCUSDT", 42)
		if err != nil || got == nil || got.Leverage != 10 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetMarginType", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/marginType", "marginType=ISOLATED&symbol=BTCUSDT", `{"code":200}`)
		got, err := SetMarginType(context.Background(), client, "BTCUSDT", "ISOLATED")
		if err != nil || got == nil || got.Code != 200 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetMultiAssetsMode", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/multiAssetsMargin", "multiAssetsMargin=false", `{"code":200}`)
		got, err := SetMultiAssetsMode(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 200 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("SetPositionMode", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/positionSide/dual", "dualSidePosition=false", `{"code":200}`)
		got, err := SetPositionMode(context.Background(), client, false)
		if err != nil || got == nil || got.Code != 200 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetADLQuantiles", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/adlQuantile", "symbol=BTCUSDT", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetADLQuantiles(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetMarginChanges", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/positionMargin/history", "endTime=1700000000001&limit=10&startTime=1700000000000&symbol=BTCUSDT&type=1", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetMarginChanges(context.Background(), client, "BTCUSDT", 1, 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("ModifyIsolatedMargin", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "POST", "/fapi/v1/positionMargin", "amount=1.230&positionSide=BOTH&symbol=BTCUSDT&type=1", `{"amount":1.2}`)
		got, err := ModifyIsolatedMargin(context.Background(), client, "BTCUSDT", "1.230", 1, "BOTH")
		if err != nil || got == nil || got.Amount != "1.2" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
