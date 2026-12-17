package options_test

import (
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/derivtest"
	"github.com/sleep-go/coin-go/binance/options"
)

func TestRESTManifest(t *testing.T) {
	c := binance.NewClient("fixture", "not-a-key", "https://example.invalid")
	derivtest.Check(t, "options", options.NewClient(c), c)
}
