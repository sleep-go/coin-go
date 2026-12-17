package linkplus

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"net/http"
	"net/http/httptest"
	"testing"
)

func fixture(t *testing.T, path, query, body string) *Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/sapi/v1/vip/"+path || r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		h := hmac.New(sha256.New, []byte("local-only"))
		h.Write([]byte(q.Encode()))
		if sig != hex.EncodeToString(h.Sum(nil)) || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" {
			t.Error("invalid signature or signing parameters")
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		if q.Encode() != query {
			t.Errorf("query: %q want %q", q.Encode(), query)
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(s.Close)
	r := binance.NewClient("fixture", "local-only", s.URL)
	r.TimeOffset = 5000
	return NewClient(r)
}
func TestReads(t *testing.T) {
	ctx := context.Background()
	const start = `{"status":"OK","type":"GENERAL","code":"000000000","data":`
	const ids = "groupId=9007199254740993&groupId=9"
	const large = 9007199254740993
	const lp = "liquidity-programs/subgroups/"
	o, err := fixture(t, "link-plus/overview", "", start+`{"30dSpotVol":"0.12345678901234567890"}}`).Overview(ctx)
	if err != nil || o.SpotVolume30d != "0.12345678901234567890" {
		t.Fatal(o, err)
	}
	g, err := fixture(t, "link-plus/subgroups/detail", ids, start+`[{"groupId":9007199254740993,"subAccounts":[{"accountId":9007199254740993}]}]}`).Groups(ctx, large, 9)
	if err != nil || len(g) != 1 || g[0].GroupID != large || len(g[0].SubAccounts) != 1 || g[0].SubAccounts[0].AccountID != large {
		t.Fatal(g, err)
	}
	l, err := fixture(t, lp+"overview", "", start+`[{"umMakerRebate":"-0.00010"}]}`).LiquidityOverview(ctx)
	if err != nil || len(l) != 1 || l[0].UMMakerRebate != "-0.00010" {
		t.Fatal(l, err)
	}
	p, err := fixture(t, lp+"performance", "date=1716940800000&"+ids, start+`[{"umMakerProgram":{"dailyStats":{"makerVol24hPctUSDC":"1.23"}}}]}`).Performance(ctx, 1716940800000, large, 9)
	if err != nil || len(p) != 1 || p[0].UMMakerProgram.DailyStats.MakerVol24hPctUSDC != "1.23" {
		t.Fatal(p, err)
	}
	w, err := fixture(t, lp+"weekly-result", "groupId=1", start+`[{"umTakerProgram":{"finalUsdcDiscount":"-0.01","weeklyStats":{"weeklyTakerVolBTC":"10.00"}}}]}`).WeeklyResults(ctx, 0, 1)
	if err != nil || len(w) != 1 || w[0].UMTakerProgram.FinalUSDCDiscount != "-0.01" || w[0].UMTakerProgram.WeeklyStats.WeeklyTakerVolBTC != "10.00" {
		t.Fatal(w, err)
	}
}
func TestReject(t *testing.T) {
	ctx := context.Background()
	for _, body := range []string{`{"status":"OK","code":"1","data":[]}`, `{"status":"ERR","code":"000000000","data":[]}`, `{"status":"OK","code":"000000000","data":null}`, `[]`, `{"status":"OK","code":"000000000","data":[{"groupId":1.2}]}`} {
		if _, err := fixture(t, "link-plus/subgroups/detail", "", body).Groups(ctx); err == nil {
			t.Fatal(body)
		}
	}
	c := fixture(t, "never", "", "")
	many := make([]int64, 51)
	for i := range many {
		many[i] = int64(i + 1)
	}
	for _, ids := range [][]int64{many, {0}, {-1}} {
		if _, err := c.Groups(ctx, ids...); err == nil {
			t.Fatal(ids)
		}
	}
	if _, err := c.Performance(ctx, -1); err == nil {
		t.Fatal("negative date")
	}
	if _, err := NewClient(nil).Overview(ctx); err == nil {
		t.Fatal("nil client")
	}
}

func TestGroupLimit(t *testing.T) {
	ids := make([]int64, 50)
	var query string
	for i := range ids {
		ids[i] = int64(i + 1)
		if i > 0 {
			query += "&"
		}
		query += fmt.Sprintf("groupId=%d", ids[i])
	}
	c := fixture(t, "link-plus/subgroups/detail", query, `{"status":"OK","type":"GENERAL","code":"000000000","data":[]}`)
	rows, err := c.Groups(context.Background(), ids...)
	if err != nil || rows == nil || len(rows) != 0 {
		t.Fatal(rows, err)
	}
}
