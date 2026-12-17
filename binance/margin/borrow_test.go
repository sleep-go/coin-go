package margin_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMarginBorrowRepay(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"POST /sapi/v1/margin/borrow-repay", map[string]string{"asset": "BTC", "type": "BORROW", "amount": "0.00000000000000000001", "isIsolated": "TRUE", "symbol": "BTCUSDT"}, `{"tranId":9007199254740995}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SubmitBorrowRepay(ctx, c, margin.LoanOptions{Asset: "BTC", Type: margin.Borrow, Amount: "0.00000000000000000001", IsolatedSymbol: "BTCUSDT"})
			if err != nil || v.TranID != 9007199254740995 {
				t.Fatalf("borrow: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/borrow-repay", map[string]string{"asset": "USDT", "type": "REPAY", "amount": "2.5", "isIsolated": "FALSE"}, `{"tranId":63}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SubmitBorrowRepay(ctx, c, margin.LoanOptions{Asset: "USDT", Type: margin.Repay, Amount: "2.5"})
			if err != nil || v.TranID != 63 {
				t.Fatalf("repay: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/borrow-repay", map[string]string{"asset": "BTC", "type": "BORROW", "txId": "9007199254740995", "isolatedSymbol": "BTCUSDT", "current": "1", "size": "2"}, `{"rows":[{"txId":9007199254740995,"amount":"0.00000000000000000001","status":"CONFIRMED"}],"total":1}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetBorrowRepayHistory(ctx, c, margin.BorrowRepayHistoryFilter{Asset: "BTC", Type: margin.Borrow, TxID: 9007199254740995, IsolatedSymbol: "BTCUSDT", Current: 1, Size: 2})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].TxID != 9007199254740995 {
				t.Fatalf("borrow history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/interestHistory", map[string]string{"asset": "BTC", "isolatedSymbol": "BTCUSDT", "startTime": "100", "endTime": "200", "current": "1", "size": "5"}, `{"rows":[{"interestAccuredTime":1672160400000,"interest":"0.00024995"}],"total":1}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetInterestHistory(ctx, c, margin.InterestHistoryFilter{Asset: "BTC", IsolatedSymbol: "BTCUSDT", StartTime: 100, EndTime: 200, Current: 1, Size: 5})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].InterestAccruedTime != 1672160400000 {
				t.Fatalf("interest history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/next-hourly-interest-rate", map[string]string{"assets": "BTC,ETH", "isIsolated": "FALSE"}, `[{"asset":"BTC","nextHourlyInterestRate":"0.00000571"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetNextHourlyRates(ctx, c, []string{"BTC", "ETH"}, false)
			if err != nil || len(v) != 1 || v[0].NextHourlyInterestRate != "0.00000571" {
				t.Fatalf("hourly rate: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/interestRateHistory", map[string]string{"asset": "ETH", "vipLevel": "0", "startTime": "100", "endTime": "101"}, `[{"asset":"ETH","vipLevel":0,"dailyInterestRate":"0.00025000"}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			zero := int64(0)
			v, err := margin.GetInterestRateHistory(ctx, c, margin.RateHistoryFilter{Asset: "ETH", VIPLevel: &zero, StartTime: 100, EndTime: 101})
			if err != nil || len(v) != 1 || v[0].DailyInterestRate != "0.00025000" {
				t.Fatalf("rate history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/maxBorrowable", map[string]string{"asset": "BTC", "isolatedSymbol": "BTCUSDT"}, `{"amount":"1.69248805","borrowLimit":"60"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetMaxBorrowable(ctx, c, "BTC", "BTCUSDT")
			if err != nil || v.BorrowLimit != "60" {
				t.Fatalf("max borrowable: %+v %v", v, err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method+" "+r.URL.Path != tt.route || r.Header.Get("X-MBX-APIKEY") != "test-key" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				q := r.URL.Query()
				signature := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("test-secret"))
				fmt.Fprint(h, q.Encode())
				if signature != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" {
					t.Error("invalid timestamp or signature")
				}
				q.Del("timestamp")
				q.Del("recvWindow")
				if len(q) != len(tt.params) {
					t.Errorf("unexpected parameters: %v", q)
				}
				for k, v := range tt.params {
					if q.Get(k) != v {
						t.Errorf("parameter %s = %q, want %q", k, q.Get(k), v)
					}
				}
				fmt.Fprint(w, tt.response)
			}))
			defer srv.Close()
			tt.call(t, context.Background(), binance.NewClient("test-key", "test-secret", srv.URL))
		})
	}
}
