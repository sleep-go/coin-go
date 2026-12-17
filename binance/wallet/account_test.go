package wallet_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAccountControls(t *testing.T) {
	tests := []struct {
		route    string
		params   map[string]string
		response string
		call     func(*testing.T, context.Context, *binance.Client)
	}{
		{"GET /sapi/v1/account/status", map[string]string{}, `{"data":"Normal"}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetAccountStatus(ctx, c)
			if err != nil || v.Data != "Normal" {
				t.Fatalf("account status: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/account/apiTradingStatus", map[string]string{}, `{"data":{"isLocked":true,"plannedRecoverTime":1947630471725,"triggerCondition":{"GCR":150,"IFER":151,"UFR":300}}}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetAPITradingStatus(ctx, c)
			if err != nil || !v.Data.IsLocked || v.Data.TriggerCondition.IFER != 151 {
				t.Fatalf("trading status: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/account/apiRestrictions", map[string]string{}, `{"ipRestrict":true,"createTime":1623840271000,"enableFixApiTrade":true,"enableWithdrawals":false}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetAPIKeyPermissions(ctx, c)
			if err != nil || !v.IPRestrict || !v.EnableFixAPITrade || v.EnableWithdrawals {
				t.Fatalf("key permissions: %+v %v", v, err)
			}
		}},
		{"GET /sapi/v1/accountSnapshot", map[string]string{"type": "FUTURES", "startTime": "100", "endTime": "100000000", "limit": "7"}, `{"code":200,"msg":"","snapshotVos":[{"data":{"assets":[{"walletBalance":"0.000000000000000000000001"}],"position":[{"unRealizedProfit":"1.0001"}]},"type":"futures"}]}`, func(t *testing.T, ctx context.Context, c *binance.Client) {
			v, err := wallet.GetAccountSnapshots(ctx, c, wallet.SnapshotFilter{Type: wallet.SnapshotFutures, StartTime: 100, EndTime: 100000000, Limit: 7})
			if err != nil || len(v.Snapshots) != 1 || len(v.Snapshots[0].Data.Positions) != 1 || v.Snapshots[0].Data.Positions[0].UnrealizedProfit != "1.0001" {
				t.Fatalf("snapshot: %+v %v", v, err)
			}
		}},
		{"POST /sapi/v1/account/enableFastWithdrawSwitch", map[string]string{}, ``, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := wallet.SetFastWithdrawal(ctx, c, true); err != nil {
				t.Fatal(err)
			}
		}},
		{"POST /sapi/v1/account/disableFastWithdrawSwitch", map[string]string{}, ``, func(t *testing.T, ctx context.Context, c *binance.Client) {
			if err := wallet.SetFastWithdrawal(ctx, c, false); err != nil {
				t.Fatal(err)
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

func TestSnapshotError(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"code":-1021,"msg":"bad timestamp"}`) }))
	defer s.Close()
	_, err := wallet.GetAccountSnapshots(context.Background(), binance.NewClient("key", "secret", s.URL), wallet.SnapshotFilter{Type: wallet.SnapshotSpot})
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1021 {
		t.Fatalf("expected wrapped API code, got %v", err)
	}
}
