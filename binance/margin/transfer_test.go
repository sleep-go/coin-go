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

func TestMarginTransfers(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"GET /sapi/v1/margin/transfer", map[string]string{"asset": "BTC", "type": "ROLL_OUT", "isolatedSymbol": "BTCUSDT", "startTime": "10", "endTime": "20", "current": "2", "size": "10"}, `{"rows":[{"txId":9007199254740995,"amount":"0.001","timestamp":1566898617,"transFrom":"ISOLATED_MARGIN","toSymbol":"BTCUSDT"}],"total":1}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetTransferHistory(ctx, c, margin.TransferHistoryFilter{Asset: "BTC", Type: "ROLL_OUT", IsolatedSymbol: "BTCUSDT", StartTime: 10, EndTime: 20, Current: 2, Size: 10})
			if err != nil || len(v.Rows) != 1 || v.Rows[0].TxID != 9007199254740995 || v.Rows[0].TransFrom != "ISOLATED_MARGIN" {
				t.Fatalf("transfer history: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/margin/maxTransferable", map[string]string{"asset": "BTC"}, `{"amount":"0.00000000000000000001"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := margin.GetMaxTransferable(ctx, c, "BTC", "")
			if err != nil || v.Amount != "0.00000000000000000001" {
				t.Fatalf("transfer max: %+v %v", v, err)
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
