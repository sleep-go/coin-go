package portfoliomargin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestCOINMHistoryContracts(t *testing.T) {
	const id = "054692+ /&"
	ctx := context.Background()
	for _, tc := range []struct {
		route  string
		create func(context.Context, *binance.Client, int64, int64) (*HistoryExportJob, error)
		lookup func(context.Context, *binance.Client, string) (*HistoryExportLink, error)
	}{
		{"order", RequestCMOrderHistoryExport, GetCMOrderHistoryLink},
		{"trade", RequestCMTradeHistoryExport, GetCMTradeHistoryLink},
		{"income", RequestCMIncomeHistoryExport, GetCMIncomeHistoryLink},
	} {
		t.Run(tc.route, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path := "/papi/v1/cm/" + tc.route + "/asyn"
				q := r.URL.Query()
				actualSig := q.Get("signature")
				q.Del("signature")
				h := hmac.New(sha256.New, []byte("loopback-secret"))
				_, _ = h.Write([]byte(q.Encode()))
				if r.Method != "GET" || r.Header.Get("X-MBX-APIKEY") != "loopback-key" ||
					actualSig != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" {
					t.Errorf("bad signed query: %s %s %v", r.Method, r.URL, r.Header)
				}
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case path:
					if len(q) != 4 || q.Get("startTime") != "1700000000000" || q.Get("endTime") != "1700000000001" {
						t.Errorf("bad request query: %v", q)
					}
					fmt.Fprint(w, `{"avgCostTimestampOfLast30d":7241837,"downloadId":"054692+ /&"}`)
				case path + "/id":
					if q.Get("downloadId") == "not-found" {
						w.WriteHeader(http.StatusBadRequest)
						fmt.Fprint(w, `{"code":-1102,"msg":"not found"}`)
						return
					}
					if len(q) != 3 || q.Get("downloadId") != id {
						t.Errorf("bad lookup query: %v", q)
					}
					fmt.Fprint(w, `{"downloadId":"054692+ /&","status":"processing","url":"","s3Link":"null","notified":false,"expirationTimestamp":-1,"isExpired":"null"}`)
				default:
					t.Errorf("unexpected route: %s", r.URL.Path)
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			c := binance.NewClient("loopback-key", "loopback-secret", srv.URL)
			c.TimeOffset = 5000
			job, e := tc.create(ctx, c, 1700000000000, 1700000000001)
			if e != nil || job == nil || job.DownloadID != id || job.AvgCostTimestampOfLast30d != 7241837 {
				t.Fatalf("job=%+v error=%v", job, e)
			}
			link, e := tc.lookup(ctx, c, id)
			if e != nil || link == nil || link.DownloadID != id || link.Status != "processing" || link.URL != "" || link.S3Link != "null" || link.IsExpired != "null" || link.Notified || link.ExpirationTimestamp != -1 {
				t.Fatalf("link=%+v error=%v", link, e)
			}
			_, e = tc.lookup(ctx, c, "not-found")
			var apiErr *apierrors.Error
			if !errors.As(e, &apiErr) || apiErr.Code != -1102 {
				t.Fatalf("lookup error: %v", e)
			}
		})
	}
}

func TestCOINMHistoryValidation(t *testing.T) {
	ctx := context.Background()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("invalid input reached transport: %s", r.URL.Path)
		http.Error(w, "unexpected request", http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := binance.NewClient("loopback-key", "loopback-secret", srv.URL)
	for _, pair := range [][2]int64{{0, 1}, {1, 0}, {2, 1}} {
		if _, err := RequestCMOrderHistoryExport(ctx, c, pair[0], pair[1]); err == nil {
			t.Fatalf("accepted invalid time bounds %v", pair)
		}
	}
	if _, err := GetCMOrderHistoryLink(ctx, c, ""); err == nil {
		t.Fatal("accepted missing ID")
	}
	if _, err := GetCMOrderHistoryLink(ctx, nil, "opaque"); err == nil {
		t.Fatal("accepted nil client")
	}
}
