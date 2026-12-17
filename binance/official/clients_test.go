package official_test

import (
	"testing"

	"github.com/sleep-go/coin-go/binance/official/algo"
	"github.com/sleep-go/coin-go/binance/official/alpha"
	"github.com/sleep-go/coin-go/binance/official/c2c"
	"github.com/sleep-go/coin-go/binance/official/cms"
	"github.com/sleep-go/coin-go/binance/official/coinm"
	"github.com/sleep-go/coin-go/binance/official/convert"
	"github.com/sleep-go/coin-go/binance/official/copytrading"
	"github.com/sleep-go/coin-go/binance/official/cryptoloan"
	"github.com/sleep-go/coin-go/binance/official/dualinvestment"
	"github.com/sleep-go/coin-go/binance/official/fiat"
	"github.com/sleep-go/coin-go/binance/official/giftcard"
	"github.com/sleep-go/coin-go/binance/official/margin"
	"github.com/sleep-go/coin-go/binance/official/mining"
	"github.com/sleep-go/coin-go/binance/official/options"
	"github.com/sleep-go/coin-go/binance/official/pay"
	"github.com/sleep-go/coin-go/binance/official/portfolio"
	"github.com/sleep-go/coin-go/binance/official/portfoliopro"
	"github.com/sleep-go/coin-go/binance/official/rebate"
	"github.com/sleep-go/coin-go/binance/official/simpleearn"
	"github.com/sleep-go/coin-go/binance/official/spot"
	"github.com/sleep-go/coin-go/binance/official/staking"
	"github.com/sleep-go/coin-go/binance/official/stocks"
	"github.com/sleep-go/coin-go/binance/official/subaccount"
	"github.com/sleep-go/coin-go/binance/official/usdm"
	"github.com/sleep-go/coin-go/binance/official/viploan"
	"github.com/sleep-go/coin-go/binance/official/w3wprediction"
	"github.com/sleep-go/coin-go/binance/official/wallet"
)

func TestNewClients(t *testing.T) {
	t.Run("algo/REST", func(t *testing.T) {
		c, err := algo.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("alpha/REST", func(t *testing.T) {
		c, err := alpha.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("alpha/Streams", func(t *testing.T) {
		c, err := alpha.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("c2c/REST", func(t *testing.T) {
		c, err := c2c.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("cms/Streams", func(t *testing.T) {
		c, err := cms.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("coinm/REST", func(t *testing.T) {
		c, err := coinm.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("coinm/WS", func(t *testing.T) {
		c, err := coinm.NewWS()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("coinm/Streams", func(t *testing.T) {
		c, err := coinm.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("convert/REST", func(t *testing.T) {
		c, err := convert.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("copytrading/REST", func(t *testing.T) {
		c, err := copytrading.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("cryptoloan/REST", func(t *testing.T) {
		c, err := cryptoloan.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("dualinvestment/REST", func(t *testing.T) {
		c, err := dualinvestment.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("fiat/REST", func(t *testing.T) {
		c, err := fiat.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("giftcard/REST", func(t *testing.T) {
		c, err := giftcard.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("margin/REST", func(t *testing.T) {
		c, err := margin.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("margin/Streams", func(t *testing.T) {
		c, err := margin.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("mining/REST", func(t *testing.T) {
		c, err := mining.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("options/REST", func(t *testing.T) {
		c, err := options.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("options/Streams", func(t *testing.T) {
		c, err := options.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("pay/REST", func(t *testing.T) {
		c, err := pay.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("portfolio/REST", func(t *testing.T) {
		c, err := portfolio.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("portfolio/Streams", func(t *testing.T) {
		c, err := portfolio.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("portfoliopro/REST", func(t *testing.T) {
		c, err := portfoliopro.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("portfoliopro/Streams", func(t *testing.T) {
		c, err := portfoliopro.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("rebate/REST", func(t *testing.T) {
		c, err := rebate.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("simpleearn/REST", func(t *testing.T) {
		c, err := simpleearn.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("spot/REST", func(t *testing.T) {
		c, err := spot.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("spot/WS", func(t *testing.T) {
		c, err := spot.NewWS()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("spot/Streams", func(t *testing.T) {
		c, err := spot.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("staking/REST", func(t *testing.T) {
		c, err := staking.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("stocks/REST", func(t *testing.T) {
		c, err := stocks.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("stocks/Streams", func(t *testing.T) {
		c, err := stocks.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("subaccount/REST", func(t *testing.T) {
		c, err := subaccount.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("usdm/REST", func(t *testing.T) {
		c, err := usdm.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("usdm/WS", func(t *testing.T) {
		c, err := usdm.NewWS()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("usdm/Streams", func(t *testing.T) {
		c, err := usdm.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("viploan/REST", func(t *testing.T) {
		c, err := viploan.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("w3wprediction/REST", func(t *testing.T) {
		c, err := w3wprediction.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("w3wprediction/Streams", func(t *testing.T) {
		c, err := w3wprediction.NewStreams()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
	t.Run("wallet/REST", func(t *testing.T) {
		c, err := wallet.NewREST()
		if err != nil || c == nil {
			t.Fatalf("constructor failed: %v", err)
		}
	})
}
