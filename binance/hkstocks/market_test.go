package hkstocks_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/hkstocks"
	apierr "github.com/sleep-go/coin-go/pkg/errors"
)

func TestMarketContracts(t *testing.T) {
	const prefix = "/sapi/v1/equity-hk"
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("X-MBX-APIKEY") != "unit-key" {
			t.Error("incorrect method or API key")
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case prefix + "/market/exchangeInfo":
			if q.Encode() != "symbol=00700" {
				t.Errorf("exchangeInfo query: %s", q.Encode())
			}
			fmt.Fprint(w, `{"timezone":"Asia/Hong_Kong","symbols":[{"symbol":"00700","lotSize":"100","tickSize":"0.200","maxNumOrders":200,"capabilities":["TRADE"]}]}`)
		case prefix + "/market/tokenized-assets":
			if q.Encode() != "" {
				t.Errorf("tokenized-assets query: %s", q.Encode())
			}
			fmt.Fprint(w, `[{"assetCode":"03968B","underlyingEquitySymbol":"03968","multiplier":"1.0000","multiplierValid":null,"convertEligible":true,"convertEnabled":true},{"multiplierValid":false,"convertEligible":true,"convertEnabled":true}]`)
		case prefix + "/market/quote":
			if q.Encode() == "symbol=99999" {
				w.WriteHeader(400)
				fmt.Fprint(w, `{"code":-26004,"msg":"Unknown ticker"}`)
				return
			}
			if q.Encode() != "symbol=00700%2C03968" {
				t.Errorf("quote query: %s", q.Encode())
			}
			fmt.Fprint(w, `[{"symbol":"00700","bidPrice":"320.400","askPrice":"320.600","bidSize":1000,"quoteTime":1790000000000}]`)
		case prefix + "/fx/rate":
			signature := q.Get("signature")
			q.Del("signature")
			mac := hmac.New(sha256.New, []byte("unit-secret"))
			mac.Write([]byte(q.Encode()))
			if len(q) != 1 || q.Get("timestamp") == "" || signature != hex.EncodeToString(mac.Sum(nil)) {
				t.Error("incorrect FX signature")
			}
			fmt.Fprint(w, `[{"currency":"HKD","quoteAsset":"USDC","fxRate":"7.72682123456789"}]`)
		default:
			t.Errorf("unknown route: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("unit-key", "unit-secret", s.URL)
	ctx := context.Background()
	ex, err := hkstocks.ExchangeInfo(ctx, c, "00700")
	if err != nil || len(ex.Symbols) != 1 || ex.Symbols[0].LotSize != "100" || ex.Symbols[0].Symbol != "00700" {
		t.Fatalf("%+v %v", ex, err)
	}
	assets, err := hkstocks.TokenizedAssets(ctx, c)
	if err != nil || len(assets) != 2 || !assets[0].CanConvert() || assets[1].CanConvert() {
		t.Fatalf("%+v %v", assets, err)
	}
	quotes, err := hkstocks.Quotes(ctx, c, "00700", "03968")
	if err != nil || len(quotes) != 1 || quotes[0].BidPrice != "320.400" || quotes[0].QuoteTime != 1790000000000 {
		t.Fatalf("%+v %v", quotes, err)
	}
	if _, err := hkstocks.Quotes(ctx, c, "99999"); !errors.Is(err, apierr.New(-26004, "", "")) {
		t.Fatalf("error=%v", err)
	}
	rates, err := hkstocks.FXRates(ctx, c)
	if err != nil || len(rates) != 1 || rates[0].Rate != "7.72682123456789" {
		t.Fatalf("%+v %v", rates, err)
	}
}

func TestValidation(t *testing.T) {
	c := binance.NewClient("", "")
	for _, symbol := range []string{"", "700", "0070０", "00700,03968", "０７００１"} {
		if _, err := hkstocks.Quotes(context.Background(), c, symbol); err == nil || !strings.Contains(err.Error(), "five-digit") {
			t.Errorf("symbol %q unexpectedly accepted: %v", symbol, err)
		}
	}
	if _, err := hkstocks.TokenizedAssets(context.Background(), c); err == nil || !strings.Contains(err.Error(), "API key") {
		t.Errorf("missing API key accepted: %v", err)
	}
}
