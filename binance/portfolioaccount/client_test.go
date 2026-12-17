package portfolioaccount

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

func TestPortfolioAccountRoutes(t *testing.T) {
	ctx := context.Background()
	days := Days{"20260601", "20260605"}
	for _, tt := range []struct {
		method, path, q, body string
		call                  func(*Client) error
	}{
		{"GET", teamBase + "/portfolio-basic-info", "portfolioAccountId=9007199254740993", `[{"portfolioAccountId":9007199254740993,"investorInfos":[{"investorAllocation":"0.011"}]}]`, func(c *Client) error {
			v, e := c.TradingTeamPortfolios(ctx, 9007199254740993)
			if e == nil && (len(v) != 1 || v[0].PortfolioAccountID != 9007199254740993 || len(v[0].InvestorInfos) != 1 || v[0].InvestorInfos[0].InvestorAllocation != "0.011") {
				t.Error(v)
			}
			return e
		}},
		{"GET", teamBase + "/portfolio-nav-info", "beginNavDay=20260601&endNavDay=20260605&portfolioAccountId=7", `{"portfolioNavs":[{"date":"20260601","navPerAllocation":"123.000001"}]}`, func(c *Client) error {
			v, e := c.TradingTeamNAV(ctx, 7, days)
			if e == nil && (len(v.PortfolioNAVs) != 1 || v.PortfolioNAVs[0].NAVPerAllocation != "123.000001") {
				t.Error(v)
			}
			return e
		}},
		{"GET", teamBase + "/investor-portfolio-his-info", "investorId=8&portfolioAccountId=7", `{"investorSubscriptions":[{"date":123,"result":null}]}`, func(c *Client) error {
			v, e := c.TradingTeamInvestorHistory(ctx, 7, 8)
			if e == nil && (len(v.InvestorSubscriptions) != 1 || v.InvestorSubscriptions[0].Result != nil || v.InvestorSubscriptions[0].Date != 123) {
				t.Error(v)
			}
			return e
		}},
		{"GET", "/sapi/v2/capital-connect/trading-team/redemption/calendar", "", `{"items":[{"currencyTotals":[{"currency":"USDT","totalAmount":"20.1"}]}]}`, func(c *Client) error {
			v, e := c.RedemptionCalendar(ctx)
			if e == nil && (len(v.Items) != 1 || len(v.Items[0].CurrencyTotals) != 1 || v.Items[0].CurrencyTotals[0].TotalAmount != "20.1") {
				t.Error(v)
			}
			return e
		}},
		{"GET", teamBase + "/api-sharing-status", "portfolioAccountId=CC-TEST", `{"portfolioAccountId":"CC-TEST","apiSharingEnabled":true}`, func(c *Client) error {
			v, e := c.APISharingStatus(ctx, "CC-TEST")
			if e == nil && !v.APISharingEnabled {
				t.Error(v)
			}
			return e
		}},
		{"POST", teamBase + "/change-api-sharing-switch", "enabled=false&portfolioAccountId=CC-TEST", `{"portfolioAccountId":"CC-TEST","apiSharingEnabled":false}`, func(c *Client) error {
			v, e := c.ChangeAPISharing(ctx, "CC-TEST", false)
			if e == nil && (v.APISharingEnabled || v.PortfolioAccountID != "CC-TEST") {
				t.Error(v)
			}
			return e
		}},
		{"GET", investorBase + "/portfolio-nav-info", "beginNavDay=20260601&endNavDay=20260605&portfolioId=CC-TEST", `{"portfolioNavs":[{"navPerAllocation":"0.00000001"}]}`, func(c *Client) error {
			v, e := c.InvestorNAV(ctx, "CC-TEST", days)
			if e == nil && (len(v.PortfolioNAVs) != 1 || v.PortfolioNAVs[0].NAVPerAllocation != "0.00000001") {
				t.Error(v)
			}
			return e
		}},
		{"GET", investorBase + "/portfolio-history-info", "beginDay=20260601&endDay=20260605&portfolioId=CC-TEST", `{"historyRecords":[{"type":"SUBSCRIPTION","amount":"10.01"}]}`, func(c *Client) error {
			v, e := c.InvestorHistory(ctx, "CC-TEST", days)
			if e == nil && (len(v.HistoryRecords) != 1 || v.HistoryRecords[0].Amount != "10.01") {
				t.Error(v)
			}
			return e
		}},
		{"GET", investorBase + "/portfolio-realtime-asset-value", "portfolioId=CC-TEST", `{"timestamp":"1709020800000","investorNav":"99.0001"}`, func(c *Client) error {
			v, e := c.InvestorAssetValue(ctx, "CC-TEST")
			if e == nil && (v.Timestamp != "1709020800000" || v.InvestorNAV != "99.0001") {
				t.Error(v)
			}
			return e
		}},
	} {
		t.Run(tt.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method || r.URL.Path != tt.path || r.ContentLength != 0 {
					t.Errorf("unexpected request: %s %s, body bytes %d", r.Method, r.URL.Path, r.ContentLength)
				}
				q := r.URL.Query()
				sig := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-only"))
				h.Write([]byte(q.Encode()))
				if sig != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Error("invalid auth")
				}
				q.Del("timestamp")
				if got := q.Encode(); got != tt.q {
					t.Errorf("query=%q, want %q", got, tt.q)
				}
				fmt.Fprint(w, tt.body)
			}))
			defer s.Close()
			if e := tt.call(NewClient(binance.NewClient("test-key", "test-only", s.URL))); e != nil {
				t.Fatal(e)
			}
		})
	}
}
