package stream

import (
	"context"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/internal/contracttest"
)

func TestListenkeyContracts(t *testing.T) {
	t.Run("Start", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.APIKey, "POST", "/fapi/v1/listenKey", "", `{"listenKey":"user-stream-key"}`)
		got, err := Start(context.Background(), client)
		if err != nil || got == nil || got.ListenKey != "user-stream-key" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("KeepAlive", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.APIKey, "PUT", "/fapi/v1/listenKey", "", `{"listenKey":"user-stream-key"}`)
		got, err := KeepAlive(context.Background(), client)
		if err != nil || got == nil || got.ListenKey != "user-stream-key" {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
	t.Run("Close", func(t *testing.T) {
		client := contracttest.Client(t, contracttest.APIKey, "DELETE", "/fapi/v1/listenKey", "", `{}`)
		got, err := Close(context.Background(), client)
		if err != nil || got == nil {
			t.Fatalf("result = %+v, error = %v", got, err)
		}
	})
}
