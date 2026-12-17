package futures_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/account"
	"github.com/sleep-go/coin-go/binance/futures/enums"
	"github.com/sleep-go/coin-go/binance/futures/general"
	"github.com/sleep-go/coin-go/binance/futures/market"
	"github.com/sleep-go/coin-go/binance/futures/trading"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestUSDMRESTAcceptance(t *testing.T) {
	const price = "60000.012345678901234567"
	const quantity = "0.00001000000000000001"
	const serverTime int64 = 1790000000999
	count := make(chan string, 16)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		count <- p
		q := r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		switch p {
		case "/fapi/v1/time", "/fapi/v1/depth":
			if r.Method != http.MethodGet || q.Has("signature") || q.Has("timestamp") || r.Header.Get("X-MBX-APIKEY") != "" {
				t.Error("public endpoint unexpectedly authenticated")
			}
		case "/fapi/v3/account", "/fapi/v3/balance", "/fapi/v3/positionRisk", "/fapi/v1/order/test":
			if r.Header.Get("X-MBX-APIKEY") != "fixture-key" || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" {
				t.Error("signed request missing key/timing options")
			}
			signature := q.Get("signature")
			q.Del("signature")
			mac := hmac.New(sha256.New, []byte("fixture-secret"))
			mac.Write([]byte(q.Encode()))
			if signature != hex.EncodeToString(mac.Sum(nil)) {
				t.Error("invalid HMAC")
			}
		default:
			t.Errorf("unexpected USD-M method and path %s %s", r.Method, p)
			http.NotFound(w, r)
			return
		}

		switch p {
		case "/fapi/v1/time":
			if len(q) != 0 {
				t.Errorf("time query: %s", q.Encode())
			}
			fmt.Fprintf(w, `{"serverTime":%d}`, serverTime)
		case "/fapi/v1/depth":
			if q.Encode() != "symbol=BTCUSDT" {
				t.Errorf("depth default limit must be omitted: %s", q.Encode())
			}
			fmt.Fprintf(w, `{"lastUpdateId":1027024,"E":%d,"T":%d,"bids":[[%q,%q]],"asks":[]}`, serverTime, serverTime, price, quantity)
		case "/fapi/v3/account":
			fmt.Fprintf(w, `{"totalWalletBalance":%q,"assets":[{"asset":"USDT","walletBalance":%q}]}`, price, price)
		case "/fapi/v3/balance":
			fmt.Fprintf(w, `[{"asset":"USDT","availableBalance":%q,"marginAvailable":true}]`, quantity)
		case "/fapi/v3/positionRisk":
			if q.Get("symbol") != "BTCUSDT" {
				t.Error("missing position filter")
			}
			fmt.Fprintf(w, `[{"symbol":"BTCUSDT","positionAmt":%q,"entryPrice":%q}]`, quantity, price)
		case "/fapi/v1/order/test":
			if r.Method != http.MethodPost || q.Get("symbol") != "BTCUSDT" || q.Get("side") != "BUY" || q.Get("type") != "LIMIT" || q.Get("timeInForce") != "GTC" || q.Get("price") != price || q.Get("quantity") != quantity {
				t.Errorf("invalid test-order request: %s", r.Method)
			}
			if q.Get("newClientOrderId") == "reject-this" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprint(w, `{"code":-1111,"msg":"Precision is over the maximum defined for this asset."}`)
				return
			}
			fmt.Fprint(w, `{}`)
		}
	}))
	t.Cleanup(server.Close)
	ctx := context.Background()
	public := binance.NewClient("", "", server.URL)
	signed := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	signed.TimeOffset = 5000
	tm, err := general.NewTime(public).Call(ctx)
	if err != nil || tm.ServerTime != serverTime {
		t.Fatalf("server time=%+v err=%v", tm, err)
	}
	book, err := market.NewDepth(public, "BTCUSDT", 0).Call(ctx)
	if err != nil || len(book.Bids) != 1 || book.Bids[0][0] != price || book.Bids[0][1] != quantity {
		t.Fatalf("depth=%+v err=%v", book, err)
	}
	if _, err := market.NewDepth(public, "BTCUSDT", enums.Limit5000).Call(ctx); err == nil {
		t.Fatal("depth accepted undocumented limit")
	}
	a, err := account.GetAccountV3(ctx, signed)
	if err != nil || a.TotalWalletBalance != price {
		t.Fatalf("account=%+v err=%v", a, err)
	}
	b, err := account.GetBalancesV3(ctx, signed)
	if err != nil || len(b) != 1 || b[0].AvailableBalance != quantity {
		t.Fatalf("balance=%+v err=%v", b, err)
	}
	po, err := account.GetPositionRiskV3(ctx, signed, "BTCUSDT")
	if err != nil || len(po) != 1 || po[0].PositionAmt != quantity || po[0].EntryPrice != price {
		t.Fatalf("position=%+v err=%v", po, err)
	}
	order := trading.NewOrder(signed, "BTCUSDT").SetSide("BUY").SetType("LIMIT").SetTimeInForce("GTC").SetPrice(price).SetQuantity(quantity)
	if _, err := order.CallTest(ctx); err != nil {
		t.Fatalf("test only: %v", err)
	}
	if _, err := order.SetNewClientOrderId("reject-this").CallTest(ctx); !errors.Is(err, apierrors.New(-1111, "", "")) {
		t.Fatalf("expected exchange error -1111, got %v", err)
	}
	if len(count) != 7 {
		t.Fatalf("got %d HTTP requests; expected exactly 7", len(count))
	}
}
