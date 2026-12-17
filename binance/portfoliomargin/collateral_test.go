package portfoliomargin_test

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
	"github.com/sleep-go/coin-go/binance/portfoliomargin"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestCollateralMarketDataRoutes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("X-MBX-APIKEY") != "fake-key" {
			t.Errorf("unexpected method or API key")
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/sapi/v2/portfolio/collateralRate":
			sig := q.Get("signature")
			q.Del("signature")
			m := hmac.New(sha256.New, []byte("fake-secret"))
			_, _ = m.Write([]byte(q.Encode()))
			if sig != hex.EncodeToString(m.Sum(nil)) || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" || len(q) != 2 {
				t.Errorf("invalid Pro signature or signed parameters: %v", q)
			}
			fmt.Fprint(w, `[{"asset":"BNB","collateralInfo":[{"tierFloor":"0.00000000","tierCap":"1000.00000001","collateralRate":"0.99990000","cum":"0.00000000"}]}]`)
		case "/sapi/v2/portfolio/retail/collateralRate":
			if len(q) != 0 {
				t.Errorf("retail must not sign or add query fields: %v", q)
			}
			fmt.Fprint(w, `[{"asset":"BNB","collateralInfo":[{"tierFloor":"0.00000000","tierCap":"1000.00000001","collateralRate":"0.99990000","cum":"0.00000000"}]}]`)
		case "/sapi/v1/portfolio/collateralRate":
			if len(q) != 0 {
				t.Errorf("classic must not sign or add query fields: %v", q)
			}
			fmt.Fprint(w, `[{"asset":"USDC","collateralRate":"1.0000"}]`)
		case "/sapi/v1/portfolio/asset-index-price":
			if len(q) != 1 || q.Get("asset") != "BTC" {
				t.Errorf("unexpected unsigned market query: %v", q)
			}
			fmt.Fprint(w, `[{"asset":"BTC","assetIndexPrice":"28251.913690600001","time":1683518338121}]`)
		default:
			t.Errorf("unknown endpoint %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	c := binance.NewClient("fake-key", "fake-secret", srv.URL)
	c.TimeOffset = 5000
	ctx := context.Background()
	classic, e := portfoliomargin.ClassicCollateralRates(ctx, c)
	if e != nil || len(classic) != 1 || classic[0].Asset != "USDC" || classic[0].CollateralRate != "1.0000" {
		t.Fatalf("classic: %+v %v", classic, e)
	}
	for name, f := range map[string]func(context.Context, *binance.Client) ([]portfoliomargin.TieredCollateralRate, error){"retail": portfoliomargin.RetailTieredCollateralRates, "pro": portfoliomargin.ProTieredCollateralRates} {
		list, e := f(ctx, c)
		if e != nil || len(list) != 1 || list[0].Asset != "BNB" || len(list[0].CollateralInfo) != 1 {
			t.Fatalf("%s: %+v %v", name, list, e)
		}
		a := list[0].CollateralInfo[0]
		if a.TierFloor != "0.00000000" || a.TierCap != "1000.00000001" || a.CollateralRate != "0.99990000" || a.Cum != "0.00000000" {
			t.Fatalf("%s lost precision: %+v", name, a)
		}
	}
	xs, e := portfoliomargin.AssetIndexPrices(ctx, c, "BTC")
	if e != nil || len(xs) != 1 || xs[0].Asset != "BTC" || xs[0].AssetIndexPrice != "28251.913690600001" || xs[0].Time != 1683518338121 {
		t.Fatalf("asset index: %+v %v", xs, e)
	}
}

func TestCollateralAPIErrorAndLocalKeyChecks(t *testing.T) {
	ctx := context.Background()
	c := binance.NewClient("", "", "http://127.0.0.1:1")
	if _, e := portfoliomargin.RetailTieredCollateralRates(ctx, c); !errors.Is(e, portfoliomargin.ErrCollateralAPIKeyRequired) {
		t.Fatalf("missing key error: %v", e)
	}
	c.APIKey = "fake-key"
	if _, e := portfoliomargin.ProTieredCollateralRates(ctx, c); !errors.Is(e, portfoliomargin.ErrCollateralSignerRequired) {
		t.Fatalf("missing signer error: %v", e)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"code":-2015,"msg":"key unavailable"}`)
	}))
	defer srv.Close()
	c.BaseURL = srv.URL
	_, e := portfoliomargin.RetailTieredCollateralRates(ctx, c)
	var apiErr *apierrors.Error
	if !errors.As(e, &apiErr) || apiErr.Code != -2015 {
		t.Fatalf("unexpected venue error %v", e)
	}
}
