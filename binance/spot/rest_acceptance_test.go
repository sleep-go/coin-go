package spot_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/account"
	"github.com/sleep-go/coin-go/binance/spot/enums"
	"github.com/sleep-go/coin-go/binance/spot/general"
	"github.com/sleep-go/coin-go/binance/spot/market"
	"github.com/sleep-go/coin-go/binance/spot/trading"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// TestSpotRESTPublicToSignedAcceptance exercises separate clients for public
// and signed traffic through the same local exchange fixture. The only write
// it accepts is Binance's nonmatching order/test route.
func TestSpotRESTPublicToSignedAcceptance(t *testing.T) {
	const asset, symbol = "BTC", "BTCUSDT"
	const amount = "0.010000000000000001"
	const orderID int64 = 9007199254740993
	const credential, secret = "fixture-spot-key", "fixture-spot-secret"
	type exchangeStep struct {
		method, route, query, body string
		authorized                 bool
		status                     int
	}
	steps := []exchangeStep{
		{"GET", "/api/v3/ping", "", `{}`, false, 200},
		{"GET", "/api/v3/time", "", `{"serverTime":1770736694138}`, false, 200},
		{"GET", "/api/v3/exchangeInfo", "symbols=%5B%22BTCUSDT%22%5D", `{"symbols":[{"symbol":"BTCUSDT","status":"TRADING","filters":[{"filterType":"PRICE_FILTER","tickSize":"0.01000000"}]}]}`, false, 200},
		{"GET", "/api/v3/depth", "limit=5&symbol=BTCUSDT", `{"lastUpdateId":9007199254740993,"bids":[["100.1234567891234567","0.2"]],"asks":[["101.00","0.3"]]}`, false, 200},
		{"GET", "/api/v3/klines", "interval=1m&limit=5&symbol=BTCUSDT", `[[1770736620000,"100.1234567891234567","105.00","95.00","99.00","12.00",1770736679999,"1190.00",5,"6.00","600.00","0"]]`, false, 200},
		{"GET", "/api/v3/account", "omitZeroBalances=true", `{"accountType":"SPOT","canTrade":true,"balances":[{"asset":"BTC","free":"0.010000000000000001","locked":"0"}]}`, true, 200},
		{"GET", "/api/v3/myTrades", "fromId=1&limit=5&orderId=9007199254740993&symbol=BTCUSDT", `[{"id":9007199254740995,"orderId":9007199254740993,"symbol":"BTCUSDT","price":"100.1234567891234567","qty":"0.010000000000000001"}]`, true, 200},
		{"POST", "/api/v3/order/test", "quantity=0.010000000000000001&side=BUY&strategyType=1000001&symbol=BTCUSDT&type=MARKET", `{}`, true, 200},
		{"POST", "/api/v3/order/test", "computeCommissionRates=true&quantity=0.010000000000000001&side=BUY&strategyType=1000001&symbol=BTCUSDT&type=MARKET", `{"standardCommissionForOrder":{"maker":"0.00100001","taker":"0.00100002"}}`, true, 200},
		{"POST", "/api/v3/order/test", "quantity=0.010000000000000001&side=BUY&strategyType=1000001&symbol=BTCUSDT&type=MARKET", `{"code":-1013,"msg":"fixture lot-size failure"}`, true, 400},
	}
	var mu sync.Mutex
	var seen int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		i := seen
		seen++
		mu.Unlock()
		if i >= len(steps) {
			t.Error("unexpected extra request")
			http.Error(w, "unexpected request", 500)
			return
		}
		step := steps[i]
		if r.Method != step.method || r.URL.Path != step.route {
			t.Errorf("step %d: got %s %s, expected %s %s", i, r.Method, r.URL.Path, step.method, step.route)
			http.Error(w, "incorrect route", 400)
			return
		}
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		if step.authorized {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write([]byte(q.Encode()))
			if sig != hex.EncodeToString(mac.Sum(nil)) || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != credential {
				t.Errorf("step %d: invalid auth", i)
			}
		} else if sig != "" || q.Has("timestamp") || r.Header.Get("X-MBX-APIKEY") != "" {
			t.Errorf("step %d: public client sent credentials", i)
		}
		q.Del("timestamp")
		if q.Encode() != step.query {
			t.Errorf("step %d: request parameters got %q, want %q", i, q.Encode(), step.query)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(step.status)
		fmt.Fprint(w, step.body)
	}))
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pub := binance.NewClient("", "", s.URL)
	auth := binance.NewClient(credential, secret, s.URL)
	if _, err := general.NewPing(pub).Call(ctx); err != nil {
		t.Fatal(err)
	}
	clock, err := general.NewTime(pub).Call(ctx)
	if err != nil || clock.ServerTime != 1770736694138 {
		t.Fatalf("time fixture: %v", err)
	}
	rules, err := general.NewExchangeInfo(pub, []string{symbol}, nil).Call(ctx)
	if err != nil || len(rules.Symbols) != 1 || len(rules.Symbols[0].Filters) != 1 || rules.Symbols[0].Filters[0].TickSize != "0.01000000" {
		t.Fatalf("symbol rules fixture: %v", err)
	}
	book, err := market.NewDepth(pub, symbol, enums.Limit5).Call(ctx)
	if err != nil || int64(book.LastUpdateId) != orderID || len(book.Bids) == 0 || book.Bids[0][0] != "100.1234567891234567" {
		t.Fatalf("depth fixture: %v", err)
	}
	candles, err := market.NewKlines(pub, symbol, enums.Limit5).SetInterval(enums.KlineIntervalType1m).Call(ctx)
	if err != nil || len(candles) != 1 || (*candles[0])[1] != "100.1234567891234567" {
		t.Fatalf("candles fixture: %v", err)
	}
	acc, err := account.NewGetAccount(auth).SetOmitZeroBalances(true).Call(ctx)
	if err != nil || !acc.CanTrade || len(acc.Balances) != 1 || acc.Balances[0].Asset != asset || acc.Balances[0].Free != amount {
		t.Fatalf("account fixture: %v", err)
	}
	fills, err := account.NewMyTrades(auth, symbol, enums.Limit5).SetOrderId(orderID).SetFromId(1).Call(ctx)
	if err != nil || len(fills) != 1 || int64(fills[0].OrderId) != orderID || fills[0].Qty != amount {
		t.Fatalf("fill fixture: %v", err)
	}
	order := trading.NewOrder(auth, symbol).SetSide(enums.SideTypeBuy).SetType(enums.OrderTypeMarket).SetQuantity(amount).SetStrategyType(1000001)
	if _, err := order.CallTest(ctx, false); err != nil {
		t.Fatal(err)
	}
	fees, err := order.CallTest(ctx, true)
	if err != nil || fees.StandardCommissionForOrder.Maker != "0.00100001" {
		t.Fatalf("fee fixture: %v", err)
	}
	_, err = order.CallTest(ctx, false)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1013 {
		t.Fatalf("expected typed filter error, got %v", err)
	}
	mu.Lock()
	total := seen
	mu.Unlock()
	if total != len(steps) {
		t.Fatalf("fixture only received %d of %d planned calls", total, len(steps))
	}
}
