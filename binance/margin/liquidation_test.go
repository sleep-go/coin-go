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

func TestMarginLiquidationREST(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"GET /sapi/v1/margin/forceLiquidationRec", map[string]string{"startTime": "1", "endTime": "10", "current": "2", "size": "5", "isolatedSymbol": "ETHUSDT"}, `{"total":1,"rows":[{"orderId":9007199254740995,"updatedTime":1558941374745,"isIsolated":true}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetForceLiquidations(ctx, c, margin.HistoryPageFilter{StartTime: 1, EndTime: 10, Current: 2, Size: 5}, "ETHUSDT")
			if err != nil || len(v.Rows) != 1 || v.Rows[0].OrderID != 9007199254740995 {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/manual-liquidation", map[string]string{"type": "ISOLATED", "symbol": "ETHUSDT"}, `{"asset":"ETH","liabilityQty":0.355200000000000000001}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.SubmitManualLiquidation(ctx, c, margin.LiquidateIsolated, "ETHUSDT")
			if err != nil || v.LiabilityQty.String() != "0.355200000000000000001" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/exchange-small-liability", map[string]string{}, `[{"asset":"ETH","liabilityQty":0.3552}]`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetExchangeableLiabilities(ctx, c)
			if err != nil || len(v) != 1 || v[0].Asset != "ETH" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/exchange-small-liability", map[string]string{"assetNames": "BTC,ETH"}, ``, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := margin.ExchangeSmallLiabilities(ctx, c, []string{"BTC", "ETH"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"GET /sapi/v1/margin/exchange-small-liability-history", map[string]string{"current": "1", "size": "10", "startTime": "1", "endTime": "2"}, `{"rows":[{"targetAmount":"1.37576819","bizType":"EXCHANGE_SMALL_LIABILITY"}],"total":1}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetSmallLiabilityHistory(ctx, c, margin.HistoryPageFilter{StartTime: 1, EndTime: 2})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].TargetAmount != "1.37576819" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/liquidation-loan", map[string]string{}, `{"asset":"USDC","repaidAmount":"300.00000000","remainingAmount":"700.00000000"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetLiquidationLoan(ctx, c)
			if err != nil || v.RemainingAmount != "700.00000000" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/margin/liquidation-loan/repay", map[string]string{"asset": "USDC", "amount": "0.0000000000000000001"}, `{"repayId":9007199254740995,"status":"PENDING"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.RepayLiquidationLoan(ctx, c, "USDC", "0.0000000000000000001")
			if err != nil || v.RepayID != 9007199254740995 || v.Status != "PENDING" {
				t.Fatalf("%+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/liquidation-loan/repay-history", map[string]string{"current": "2", "size": "15"}, `{"rows":[{"repayId":1234,"status":"SUCCESS","createTime":1714492800000}],"total":25}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetLiquidationRepaymentHistory(ctx, c, margin.HistoryPageFilter{Current: 2, Size: 15})
			if err != nil || len(v.Rows) != 1 || v.Total != 25 || v.Rows[0].CreateTime != 1714492800000 {
				t.Fatalf("%+v %v", v, err)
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
