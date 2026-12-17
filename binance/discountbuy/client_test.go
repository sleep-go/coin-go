package discountbuy

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestEndpoints(t *testing.T) {
	ctx := context.Background()
	p := PageParams{PageIndex: 1, PageSize: 10}
	for _, tc := range []struct {
		method, path, fields, payload string
		signed                        bool
		call                          func(*Client) error
	}{
		{"GET", "/list", "investAsset=USDT&pageIndex=1&pageSize=10&recvWindow=5000&targetAsset=BTC", `{"total":1,"list":[{"id":"10","orderId":9007199254740993,"knockOutApr":"0.3"}]}`, false, func(c *Client) error {
			r, e := c.Products(ctx, ProductParams{PageParams: p, TargetAsset: "BTC", InvestAsset: "USDT", RecvWindow: 5000})
			if e == nil && (r.Total != 1 || len(r.List) != 1 || r.List[0].OrderID != 9007199254740993 || r.List[0].KnockoutAPR != "0.3") {
				t.Errorf("product parse: %+v", r)
			}
			return e
		}},
		{"GET", "/sum-holding", "", `{"totalAmountInUSDT":"77.13289230","totalAmountInBTC":"0.01067982"}`, true, func(c *Client) error {
			r, e := c.Holdings(ctx)
			if e == nil && r.TotalAmountInUSDT != "77.13289230" {
				t.Errorf("holdings parse: %+v", r)
			}
			return e
		}},
		{"GET", "/position/list", "pageIndex=1&pageSize=10&status=PURCHASE_SUCCESS", `{"total":1,"list":[{"id":"10","knockoutApr":"0.2","purchaseStatus":"PURCHASE_SUCCESS"}]}`, true, func(c *Client) error {
			r, e := c.Positions(ctx, PositionParams{p, "PURCHASE_SUCCESS"})
			if e == nil && (len(r.List) != 1 || r.List[0].KnockoutAPR != "0.2" || r.List[0].PurchaseStatus != "PURCHASE_SUCCESS") {
				t.Errorf("position parse: %+v", r)
			}
			return e
		}},
		{"POST", "/subscribe", "depositAmount=100.120000000001&orderId=9007199254740993&projectId=10", `{"positionId":9007199254740993,"knockOutPrice":"118000","purchaseStatus":"SUBSCRIBING"}`, true, func(c *Client) error {
			r, e := c.Subscribe(ctx, SubscribeParams{10, "9007199254740993", "100.120000000001"})
			if e == nil && (r.PositionID != 9007199254740993 || r.KnockoutPrice != "118000") {
				t.Errorf("subscription parse: %+v", r)
			}
			return e
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != basePath+tc.path {
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
				params := r.URL.Query()
				if tc.method == "POST" {
					body, e := io.ReadAll(r.Body)
					if e != nil {
						t.Error(e)
					}
					if len(params) != 0 || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
						t.Error("expected body-only form")
					}
					params, e = url.ParseQuery(string(body))
					if e != nil {
						t.Error(e)
					}
				}
				if tc.signed {
					sig := params.Get("signature")
					params.Del("signature")
					h := hmac.New(sha256.New, []byte("test-only"))
					h.Write([]byte(params.Encode()))
					if sig != hex.EncodeToString(h.Sum(nil)) || r.Header.Get("X-MBX-APIKEY") != "test-key" || params.Get("timestamp") == "" {
						t.Error("invalid auth")
					}
					params.Del("timestamp")
				}
				if got := params.Encode(); got != tc.fields {
					t.Errorf("params %s, want %s", got, tc.fields)
				}
				fmt.Fprint(w, tc.payload)
			}))
			defer s.Close()
			if e := tc.call(NewClient(binance.NewClient("test-key", "test-only", s.URL))); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestValidationBeforeTransport(t *testing.T) {
	ctx := context.Background()
	c := NewClient(nil)
	if _, e := c.Products(ctx, ProductParams{PageParams: PageParams{1, 9}}); e == nil || e.Error() == "binance discount buy: REST client is required" {
		t.Fatalf("invalid page size not rejected: %v", e)
	}
	if _, e := c.Subscribe(ctx, SubscribeParams{1, "2", "0.00"}); e == nil || e.Error() == "binance discount buy: REST client is required" {
		t.Fatalf("zero amount not rejected: %v", e)
	}
}
