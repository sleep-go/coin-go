package convert_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/convert"
)

func TestConvertEndpoints(t *testing.T) {
	ctx := context.Background()
	for _, tt := range []struct {
		name, method, path, params, response string
		signed                               bool
		call                                 func(*convert.Client) error
	}{
		{"pairs", "GET", "/exchangeInfo", "fromAsset=BTC&toAsset=USDT", `[{"fromAsset":"BTC","toAsset":"USDT","fromAssetMinAmount":"0.00000001"}]`, false, func(c *convert.Client) error {
			rows, e := c.Pairs(ctx, "BTC", "USDT")
			if e == nil && (len(rows) != 1 || rows[0].FromAssetMinAmount != "0.00000001") {
				t.Errorf("pairs: %+v", rows)
			}
			return e
		}},
		{"quote", "POST", "/getQuote", "fromAmount=0.123456789123456789&fromAsset=BTC&toAsset=USDT", `{"quoteId":"q-x","ratio":"1.234","validTimestamp":1700000000000}`, true, func(c *convert.Client) error {
			q, e := c.Quote(ctx, convert.QuoteParams{FromAsset: "BTC", ToAsset: "USDT", FromAmount: "0.123456789123456789"})
			if e == nil && q.ID != "q-x" {
				t.Errorf("quote: %+v", q)
			}
			return e
		}},
		{"accept", "POST", "/acceptQuote", "quoteId=q-x", `{"orderId":"9007199254740993","orderStatus":"SUCCESS"}`, true, func(c *convert.Client) error {
			o, e := c.AcceptQuote(ctx, "q-x")
			if e == nil && o.OrderID != "9007199254740993" {
				t.Errorf("order: %+v", o)
			}
			return e
		}},
		{"status", "GET", "/orderStatus", "orderId=9007199254740993", `{"orderId":9007199254740993,"orderStatus":"SUCCESS"}`, true, func(c *convert.Client) error {
			o, e := c.OrderStatus(ctx, "9007199254740993", "")
			if e == nil && o.OrderID != 9007199254740993 {
				t.Errorf("order: %+v", o)
			}
			return e
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method || r.URL.Path != "/fapi/v1/convert"+tt.path {
					t.Errorf("HTTP %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				if tt.signed {
					sig := q.Get("signature")
					q.Del("signature")
					h := hmac.New(sha256.New, []byte("only-test"))
					h.Write([]byte(q.Encode()))
					if sig != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
						t.Error("invalid auth")
					}
					q.Del("timestamp")
				} else if q.Has("signature") || q.Has("timestamp") {
					t.Error("public request signed")
				}
				if q.Encode() != tt.params {
					t.Errorf("query %s want %s", q.Encode(), tt.params)
				}
				fmt.Fprint(w, tt.response)
			}))
			defer s.Close()
			if e := tt.call(convert.NewClient(binance.NewClient("fixture-key", "only-test", s.URL))); e != nil {
				t.Fatal(e)
			}
		})
	}
}
