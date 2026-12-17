package market

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestSupplementalContracts(t *testing.T) {
	t.Run("GetADLRisks", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/symbolAdlRisk", "", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetADLRisks(context.Background(), client)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolADLRisk", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/symbolAdlRisk", "symbol=BTCUSDT", `{"symbol":"BTCUSDT"}`)
		got, err := GetSymbolADLRisk(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || got.Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetBasis", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/futures/data/basis", "contractType=PERPETUAL&endTime=1700000000001&limit=10&pair=BTCUSDT&period=5m&startTime=1700000000000", `[{"indexPrice":"60000.23"}]`)
		got, err := GetBasis(context.Background(), client, "BTCUSDT", "PERPETUAL", "5m", 10, 1700000000000, 1700000000001)
		if err != nil || len(got) != 1 || got[0].IndexPrice != "60000.23" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetInsuranceFunds", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/insuranceBalance", "", `[{"symbols":["ETHUSDT"],"assets":[{"asset":"USDT","marginBalance":"123.45"}]}]`)
		got, err := GetInsuranceFunds(context.Background(), client)
		if err != nil || len(got) != 1 || len(got[0].Assets) != 1 || got[0].Assets[0].MarginBalance != "123.45" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetSymbolInsuranceFund", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/insuranceBalance", "symbol=BTCUSDT", `{"symbols":["BTCUSDT"],"assets":[]}`)
		got, err := GetSymbolInsuranceFund(context.Background(), client, "BTCUSDT")
		if err != nil || got == nil || len(got.Symbols) != 1 || got.Symbols[0] != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetRPIDepth", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/rpiDepth", "limit=10&symbol=BTCUSDT", `{"lastUpdateId":1700000000000}`)
		got, err := GetRPIDepth(context.Background(), client, "BTCUSDT", 10)
		if err != nil || got == nil || got.LastUpdateID != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradingSchedule", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Public, "GET", "/fapi/v1/tradingSchedule", "", `{"marketSchedules":{"EQUITY":{"sessions":[{"startTime":1725000000000,"type":"REGULAR"}]}}}`)
		got, err := GetTradingSchedule(context.Background(), client)
		if err != nil || got == nil || len(got.MarketSchedules["EQUITY"].Sessions) != 1 || got.MarketSchedules["EQUITY"].Sessions[0].Type != "REGULAR" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
