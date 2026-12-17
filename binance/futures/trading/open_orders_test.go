package trading

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestOpen_ordersContracts(t *testing.T) {
	t.Run("GetOpenOrders", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/openOrders", "symbol=BTCUSDT", `[{"avgPrice":"60000.23"}]`)
		got, err := GetOpenOrders(context.Background(), client, "BTCUSDT")
		if err != nil || len(got) != 1 || got[0].AvgPrice != "60000.23" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOpenOrder", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/openOrder", "orderId=42&symbol=BTCUSDT", `{"avgPrice":"60000.23"}`)
		got, err := GetOpenOrder(context.Background(), client, "BTCUSDT", 42)
		if err != nil || got == nil || got.AvgPrice != "60000.23" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetOpenOrderByClientID", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/openOrder", "origClientOrderId=BTCUSDT&symbol=BTCUSDT", `{"avgPrice":"60000.23"}`)
		got, err := GetOpenOrderByClientID(context.Background(), client, "BTCUSDT", "BTCUSDT")
		if err != nil || got == nil || got.AvgPrice != "60000.23" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("GetForceOrders", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.Signed, "GET", "/fapi/v1/forceOrders", "autoCloseType=ADL&endTime=1700000000001&limit=10&startTime=1700000000000&symbol=BTCUSDT", `[{"orderId":1700000000000}]`)
		got, err := GetForceOrders(context.Background(), client, "BTCUSDT", "ADL", 1700000000000, 1700000000001, 10)
		if err != nil || len(got) != 1 || got[0].OrderID != 1700000000000 {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
