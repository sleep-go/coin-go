package vipcaas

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

func TestWire(t *testing.T) {
	ctx := context.Background()
	p := PageParams{1, 10}
	rates := MarkupRates{"0.002000001", "0"}
	report := ReportParams{PageParams: p, StartTime: 1000, EndTime: 2000, GroupCode: "FG001", SubUserID: 9007199254740993}
	rp := "endTime=2000&groupCode=FG001&pageIndex=1&pageSize=10&startTime=1000&subUserId=9007199254740993"
	cases := []struct {
		method, path, query, body, encoding string
		call                                func(*Client) error
	}{
		{"GET", groups, "pageIndex=1&pageSize=10", "", "", func(c *Client) error {
			v, e := c.FeeGroups(ctx, p)
			if e == nil && v.Total != 1 {
				t.Error(v)
			}
			return e
		}},
		{"POST", groups, "", "groupName=Name+%2B+More&makerMarkup=0.002000001&takerMarkup=0", "form", func(c *Client) error {
			v, e := c.CreateFeeGroup(ctx, "Name + More", rates)
			if e == nil && v.GroupCode != "FG001" {
				t.Error(v)
			}
			return e
		}},
		{"DELETE", groups, "groupCode=FG001", "", "", func(c *Client) error { return c.DeleteFeeGroup(ctx, "FG001") }},
		{"PUT", groups + "/commission", "groupCode=FG001", `{"makerMarkup":0.002000001,"takerMarkup":0}`, "json", func(c *Client) error { return c.UpdateFeeGroupCommission(ctx, "FG001", rates) }},
		{"GET", members, "groupCode=FG001&pageIndex=1&pageSize=10", "", "", func(c *Client) error { _, e := c.FeeGroupMembers(ctx, "FG001", p); return e }},
		{"POST", members, "groupCode=FG001", `{"subUserIds":[9007199254740993]}`, "json", func(c *Client) error {
			v, e := c.AssignMembers(ctx, "FG001", []int64{9007199254740993})
			if e == nil && (len(v.FailedList) != 1 || v.FailedList[0].SubUserID != 9007199254740993) {
				t.Error(v)
			}
			return e
		}},
		{"DELETE", members, "groupCode=FG001", `{"subUserIds":[7]}`, "json", func(c *Client) error { _, e := c.UnassignMembers(ctx, "FG001", []int64{7}); return e }},
		{"GET", "/member-fee-group", "subUserId=9007199254740993", "", "", func(c *Client) error {
			v, e := c.MemberFeeGroup(ctx, 9007199254740993)
			if e == nil && v.SubUserID != 9007199254740993 {
				t.Error(v)
			}
			return e
		}},
		{"GET", "/markup-trade-aggregations", rp, "", "", func(c *Client) error {
			v, e := c.TradeAggregations(ctx, report)
			if e == nil && (len(v.Rows) != 1 || v.Rows[0].MarkupMakerIncome != "0.12345678901") {
				t.Error(v)
			}
			return e
		}},
		{"GET", "/markup-trade-details", rp + "&symbol=BTCUSDT", "", "", func(c *Client) error {
			v, e := c.TradeDetails(ctx, TradeDetailParams{report, "BTCUSDT"})
			if e == nil && (len(v.Rows) != 1 || v.Rows[0].OrderID != 9007199254740993) {
				t.Error(v)
			}
			return e
		}},
	}
	for _, tc := range cases {
		t.Run(tc.method+tc.path, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != basePath+tc.path {
					t.Errorf("method/path = %s %s", r.Method, r.URL.Path)
				}
				content, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				q := r.URL.Query()
				b := string(content)
				signed := q
				if tc.encoding == "form" {
					signed, err = url.ParseQuery(b)
					if err != nil {
						t.Error(err)
					}
					if r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" {
						t.Error("form media type")
					}
				}
				if tc.encoding == "json" && r.Header.Get("Content-Type") != "application/json" {
					t.Error("JSON media type")
				}
				sig := signed.Get("signature")
				signed.Del("signature")
				h := hmac.New(sha256.New, []byte("test-only"))
				h.Write([]byte(signed.Encode()))
				if sig != hex.EncodeToString(h.Sum(nil)) || signed.Get("timestamp") == "" || signed.Get("recvWindow") != "5000" || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Error("incorrect signed data or authentication")
				}
				signed.Del("timestamp")
				signed.Del("recvWindow")
				if tc.encoding == "form" {
					b = signed.Encode()
				}
				if b != tc.body || q.Encode() != tc.query {
					t.Errorf("encoded fields = %q %q; want %q %q", q.Encode(), b, tc.query, tc.body)
				}
				fmt.Fprint(w, `{"code":"000000000","status":"OK","data":{"total":1,"groupCode":"FG001","subUserId":9007199254740993,"failedList":[{"subUserId":9007199254740993,"errorMessage":"test"}],"rows":[{"orderId":9007199254740993,"markupMakerIncome":"0.12345678901"}]}}`)
			}))
			defer srv.Close()
			rest := binance.NewClient("test-key", "test-only", srv.URL)
			rest.TimeOffset = 5000
			if err := tc.call(NewClient(rest)); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestResponseValidation(t *testing.T) {
	for _, fixture := range []string{`{"code":"000000","data":{}}`, `{"code":"000000000","data":null}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, fixture) }))
		_, err := NewClient(binance.NewClient("test-key", "test-only", srv.URL)).MemberFeeGroup(context.Background(), 1)
		srv.Close()
		if err == nil {
			t.Errorf("accepted invalid payload %s", fixture)
		}
	}
}
