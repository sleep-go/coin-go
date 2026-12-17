package market_test

import (
	"context"
	"errors"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/market"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistoricalBlockTrades(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/api/v3/historicalBlockTrades" || q.Has("timestamp") || q.Has("signature") || r.Header.Get("X-MBX-APIKEY") != "offline" {
			t.Error("wrong request")
		}
		if q.Get("symbol") != "BTCUSDT" {
			t.Error("wrong symbol")
		}
		switch q.Get("fromId") {
		case "0":
			if q.Has("limit") {
				t.Error("expected default limit")
			}
			fmt.Fprint(w, `[{"id":9007199254740993,"price":"0.05200000","qty":"5838","quoteQty":"303.576","time":1772506983321,"isBuyerMaker":true}]`)
		case "123":
			if q.Get("limit") != "1000" {
				t.Error("bad limit")
			}
			w.WriteHeader(400)
			fmt.Fprint(w, `{"code":-1121,"msg":"invalid symbol"}`)
		default:
			t.Error("missing id")
		}
	}))
	defer s.Close()
	c := binance.NewClient("offline", "", s.URL)
	trades, err := market.GetHistoricalBlockTrades(context.Background(), c, "BTCUSDT", 0, 0)
	if err != nil || len(trades) != 1 || trades[0].ID != 9007199254740993 || !trades[0].IsBuyerMaker || trades[0].Price != "0.05200000" {
		t.Fatalf("trades: %+v %v", trades, err)
	}
	_, err = market.GetHistoricalBlockTrades(context.Background(), c, "BTCUSDT", 123, 1000)
	var api *apierrors.Error
	if !errors.As(err, &api) || api.Code != -1121 {
		t.Fatalf("unexpected error: %v", err)
	}
}
