//go:build integration

package spot_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/general"
)

const spotWebSocketTestnet = "wss://ws-api.testnet.binance.vision/ws-api/v3"

// TestSpotPublicWebSocketTestnet sends only public ping and time messages.
func TestSpotPublicWebSocketTestnet(t *testing.T) {
	if os.Getenv("COIN_GO_SPOT_TESTNET_READONLY") != "1" {
		t.Skip("set COIN_GO_SPOT_TESTNET_READONLY=1 for the credential-free Testnet smoke")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	c := binance.NewWsApiHMACClient("", "", spotWebSocketTestnet)
	defer c.Close()
	if err := general.WSPing(ctx, c); err != nil {
		t.Fatalf("public WebSocket ping: %v", err)
	}
	if serverTime, err := general.WSServerTime(ctx, c); err != nil || serverTime <= 0 {
		t.Fatalf("public WebSocket time: %v", err)
	}
}
