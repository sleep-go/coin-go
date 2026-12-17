package account_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/account"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func signedClient(t *testing.T, fn http.HandlerFunc) *binance.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("offline-secret"))
		mac.Write([]byte(q.Encode()))
		if q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "offline-key" || sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("missing API key, timestamp or valid signature")
		}
		fn(w, r)
	}))
	t.Cleanup(s.Close)
	return binance.NewClient("offline-key", "offline-secret", s.URL)
}

func TestV3AccountQueries(t *testing.T) {
	c := signedClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method %s", r.Method)
		}
		switch r.URL.Path {
		case "/fapi/v3/account":
			io.WriteString(w, `{"totalWalletBalance":"120.0000000000000001","assets":[{"asset":"USDT","availableBalance":"77.0"}],"positions":[{"positionSide":"SHORT","positionAmt":"-1.000","unrealizedProfit":"3.200","updateTime":1751234567890}]}`)
		case "/fapi/v3/balance":
			io.WriteString(w, `[{"asset":"USDT","balance":"0.00000001","marginAvailable":true}]`)
		case "/fapi/v3/positionRisk":
			switch r.URL.Query().Get("symbol") {
			case "":
				if r.URL.Query().Has("symbol") {
					t.Error("empty symbol must be omitted")
				}
				io.WriteString(w, "[]")
			case "BTCUSDT":
				io.WriteString(w, `[{"symbol":"BTCUSDT","entryPrice":"12.34","unRealizedProfit":"-1.234","adl":2,"updateTime":1751234567890}]`)
			default:
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"code":-1121,"msg":"Invalid symbol."}`)
			}
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	})
	ctx := context.Background()
	info, err := account.GetAccountV3(ctx, c)
	if err != nil || info.TotalWalletBalance != "120.0000000000000001" || len(info.Assets) != 1 || info.Assets[0].AvailableBalance != "77.0" || len(info.Positions) != 1 || info.Positions[0].UpdateTime != 1751234567890 || info.Positions[0].UnrealizedProfit != "3.200" {
		t.Fatalf("account = %+v, %v", info, err)
	}
	b, err := account.GetBalancesV3(ctx, c)
	if err != nil || len(b) != 1 || !b[0].MarginAvailable || b[0].Balance != "0.00000001" {
		t.Fatalf("balances = %+v, %v", b, err)
	}
	p, err := account.GetPositionRiskV3(ctx, c, "BTCUSDT")
	if err != nil || len(p) != 1 || p[0].ADL != 2 || p[0].UnrealizedProfit != "-1.234" || p[0].UpdateTime != 1751234567890 {
		t.Fatalf("risk = %+v, %v", p, err)
	}
	all, err := account.GetPositionRiskV3(ctx, c, "")
	if err != nil || len(all) != 0 {
		t.Fatalf("all = %+v, %v", all, err)
	}
	_, err = account.GetPositionRiskV3(ctx, c, "BAD")
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1121 {
		t.Fatalf("error = %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = account.GetBalancesV3(cancelled, c); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}
