package account

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestHistoryContracts(t *testing.T) {
	t.Run("RequestOrderHistoryExport", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/order/asyn", "endTime=1700000000001&startTime=1700000000000", `{"avgCostTimestampOfLast30d":1700000000000}`)
		got, err := RequestOrderHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOrderHistoryLink", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/order/asyn/id", "downloadId=123", `{"downloadId":"report-123"}`)
		got, err := GetOrderHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "report-123" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("RequestTradeHistoryExport", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/trade/asyn", "endTime=1700000000001&startTime=1700000000000", `{"avgCostTimestampOfLast30d":1700000000000}`)
		got, err := RequestTradeHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetTradeHistoryLink", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/trade/asyn/id", "downloadId=123", `{"downloadId":"report-123"}`)
		got, err := GetTradeHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "report-123" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("RequestIncomeHistoryExport", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/income/asyn", "endTime=1700000000001&startTime=1700000000000", `{"avgCostTimestampOfLast30d":1700000000000}`)
		got, err := RequestIncomeHistoryExport(context.Background(), client, 1700000000000, 1700000000001)
		if err != nil || got == nil || got.AvgCostTimestampOfLast30d != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetIncomeHistoryLink", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/income/asyn/id", "downloadId=123", `{"downloadId":"report-123"}`)
		got, err := GetIncomeHistoryLink(context.Background(), client, "123")
		if err != nil || got == nil || got.DownloadID != "report-123" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetIncomeHistory", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/income", "endTime=1700000000001&incomeType=FUNDING_FEE&limit=10&startTime=1700000000000&symbol=BTCUSDT", `[{"symbol":"BTCUSDT"}]`)
		got, err := GetIncomeHistory(context.Background(), client, "BTCUSDT", "FUNDING_FEE", 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].Symbol != "BTCUSDT" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
