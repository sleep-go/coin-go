package account_test

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/sleep-go/coin-go/binance/futures/account"
)

func TestTradeHistory(t *testing.T) {
	c := signedClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/fapi/v1/userTrades" || q.Get("symbol") != "BTCUSDT" || q.Get("fromId") != "0" || q.Get("limit") != "25" || q.Has("startTime") {
			t.Error("incorrect trade query")
		}
		io.WriteString(w, `[{"id":1234567890123,"price":"123.4500","realizedPnl":"0.00000002"}]`)
	})
	var zero int64
	reply, err := account.GetUserTrades(context.Background(), c, account.TradeFilter{Symbol: "BTCUSDT", FromID: &zero, Limit: 25})
	if err != nil || len(reply) != 1 || reply[0].ID != 1234567890123 || reply[0].Price != "123.4500" {
		t.Fatalf("trades %+v, %v", reply, err)
	}
}
