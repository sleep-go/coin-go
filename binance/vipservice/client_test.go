package vipservice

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
)

func TestVIPServiceReads(t *testing.T) {
	ctx := context.Background()
	p := PageParams{1, 3}
	for _, tc := range []struct {
		path, query, payload string
		call                 func(*Client) error
	}{
		{"/sapi/v1/vip/vip-portal/futures/ip-whitelists", "endpoint=FAPI-MM", `[{"endpoint":"FAPI-MM","ipConnections":{"198.51.100.1":2,"2001:db8::2":7}}]`, func(c *Client) error {
			v, e := c.FuturesIPWhitelists(ctx, "FAPI-MM")
			if e == nil && (len(v) != 1 || v[0].IPConnections["2001:db8::2"] != 7) {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/compliance/notice/detail", "type=offboard", `{"errorCode":null,"errorMsg":null}`, func(c *Client) error {
			v, e := c.ComplianceNotice(ctx, "offboard")
			if e == nil && (v.ErrorCode != nil || v.ErrorMsg != nil) {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/vip-portal/futures/rate-limits/ips", "productType=UM", `[{"ipAddress":"198.51.100.1","limit":500}]`, func(c *Client) error {
			v, e := c.FuturesIPRateLimits(ctx, "UM")
			if e == nil && (len(v) != 1 || v[0].Limit != 500) {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/vip-portal/futures/rate-limits/ips/pages", "pageIndex=1&pageSize=3&productType=CM", `{"total":1,"rows":[{"ipAddress":"198.51.100.1","limit":500}]}`, func(c *Client) error {
			v, e := c.FuturesIPRateLimitsPage(ctx, "CM", p)
			if e == nil && (v.Total != 1 || len(v.Rows) != 1 || v.Rows[0].IPAddress != "198.51.100.1") {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/vip-portal/futures/rate-limits/orders", "productType=CM", `[{"userId":9007199254740993,"limit":500}]`, func(c *Client) error {
			v, e := c.FuturesOrderRateLimits(ctx, "CM")
			if e == nil && (len(v) != 1 || v[0].UserID != 9007199254740993) {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/vip-portal/futures/rate-limits/orders/pages", "pageIndex=1&pageSize=3&productType=UM", `{"total":1,"rows":[{"userEmail":"test@example.invalid","limit":500}]}`, func(c *Client) error {
			v, e := c.FuturesOrderRateLimitsPage(ctx, "UM", p)
			if e == nil && (len(v.Rows) != 1 || v.Rows[0].UserEmail != "test@example.invalid") {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/liquidity-programs/overview", "", `[{"spotMakerTier":1,"spotMakerRebate":"0.012300"}]`, func(c *Client) error {
			v, e := c.LiquidityOverview(ctx)
			if e == nil && (len(v) != 1 || v[0].SpotMakerRebate != "0.012300") {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/liquidity-programs/performance", "dt=1770736694138", `[{"spotMakerProgram":{"date":1770736694138,"dailyStats":{"makerVol24h":"123.0000001"}}}]`, func(c *Client) error {
			v, e := c.LiquidityPerformance(ctx, 1770736694138)
			if e == nil && (len(v) != 1 || v[0].SpotMakerProgram == nil || v[0].SpotMakerProgram.DailyStats == nil || v[0].SpotMakerProgram.DailyStats.MakerVol24h != "123.0000001") {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/vip/liquidity-programs/weekly-result", "", `[{"umMakerProgram":{"finalRebateUsdt":1234567.123456789000001}}]`, func(c *Client) error {
			v, e := c.LiquidityWeeklyResults(ctx, 0)
			if e == nil && (len(v) != 1 || v[0].UMMakerProgram == nil || v[0].UMMakerProgram.FinalRebateUSDT != "1234567.123456789000001") {
				t.Error(v)
			}
			return e
		}},
		{"/sapi/v1/commission/queryCommissionFee", "symbol=BNBUSDT&userId=9007199254740993", `{"userId":9007199254740993,"makerCommission":"0.001","takerCommission":"0.002","symbol":"BNBUSDT"}`, func(c *Client) error {
			v, e := c.SymbolCommission(ctx, "BNBUSDT", 9007199254740993)
			if e == nil && (v.UserID != 9007199254740993 || v.MakerCommission != "0.001") {
				t.Error(v)
			}
			return e
		}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != tc.path || r.ContentLength != 0 {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				sig := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("vip-test-secret"))
				h.Write([]byte(q.Encode()))
				if sig != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "vip-test-key" {
					t.Error("wrong auth")
				}
				q.Del("timestamp")
				if q.Encode() != tc.query {
					t.Errorf("query %q want %q", q.Encode(), tc.query)
				}
				if tc.path == "/sapi/v1/compliance/notice/detail" || tc.path == "/sapi/v1/commission/queryCommissionFee" {
					fmt.Fprint(w, tc.payload)
					return
				}
				fmt.Fprintf(w, `{"status":"OK","type":"GENERAL","code":"000000000","data":%s}`, tc.payload)
			}))
			defer s.Close()
			if e := tc.call(NewClient(binance.NewClient("vip-test-key", "vip-test-secret", s.URL))); e != nil {
				t.Fatal(e)
			}
		})
	}
}

func TestMalformedVIPEnvelopes(t *testing.T) {
	for _, fixture := range []string{
		`{"status":"FAIL","type":"GENERAL","code":"other","data":[]}`,
		`{"status":"OK","type":"GENERAL","code":"000000000","data":null}`,
	} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, fixture) }))
		_, err := NewClient(binance.NewClient("vip-test-key", "vip-test-secret", s.URL)).LiquidityOverview(context.Background())
		s.Close()
		if err == nil {
			t.Errorf("expected an error for %s", fixture)
		}
	}
}
