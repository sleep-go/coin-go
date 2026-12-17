package institutionalloan_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	loan "github.com/sleep-go/coin-go/binance/institutionalloan"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// Check the actual request, including all business parameters, independently
// of the SDK's request builder. Each call must make exactly one HTTP request.
func fixture(t *testing.T, path, query, body string) *binance.Client {
	t.Helper()
	var calls atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		q := r.URL.Query()
		ts, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
		if r.Method != "GET" || r.URL.EscapedPath() != path || r.Header.Get("X-MBX-APIKEY") != "fixture-key" || ts <= 0 || err != nil || r.ContentLength != 0 {
			t.Errorf("invalid signed GET %s %s", r.Method, r.URL.Path)
		}
		sig := q.Get("signature")
		if len(q["timestamp"]) != 1 || len(q["signature"]) != 1 {
			t.Error("missing or duplicate auth fields")
		}
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		io.WriteString(mac, q.Encode())
		if sig != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("incorrect signature")
		}
		q.Del("timestamp")
		if got := q.Encode(); got != query {
			t.Errorf("query = %q; want %q", got, query)
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(func() {
		s.Close()
		if n := calls.Load(); n != 1 {
			t.Errorf("calls = %d; want 1", n)
		}
	})
	return binance.NewClient("fixture-key", "fixture-secret", s.URL)
}

func TestRiskUnits(t *testing.T) {
	ctx := context.Background()
	unit, err := loan.GetRiskUnit(ctx, fixture(t, "/sapi/v1/margin/loan-group", "", `{"groupId":9007199254740993,"ltv":"0.8100","liabilities":[{"principal":"301.23000"}],"accountInfos":[{"accountType":"SPOT","maintainMargin":"0E-8"}]}`))
	if err != nil || unit.GroupID != 9007199254740993 || unit.LTV != "0.8100" || len(unit.Liabilities) != 1 || unit.Liabilities[0].Principal != "301.23000" || len(unit.AccountInfos) != 1 || unit.AccountInfos[0].MaintainMargin != "0E-8" {
		t.Fatalf("unit = %+v, %v", unit, err)
	}
	active, err := loan.ActiveRiskUnits(ctx, fixture(t, "/sapi/v1/margin/loan-groups/activated", "", `[{"groupId":7,"members":[{"type":"CREDIT","enableSpot":true}]}]`))
	if err != nil || len(active) != 1 || len(active[0].Members) != 1 || !active[0].Members[0].EnableSpot {
		t.Fatalf("active = %+v, %v", active, err)
	}
	closed, err := loan.ClosedRiskUnits(ctx, fixture(t, "/sapi/v1/margin/loan-groups/closed", "current=2&size=100", `{"total":119,"rows":[{"groupId":5,"closeTime":1753422899052}]}`), loan.Page{Current: 2, Size: 100})
	if err != nil || closed.Total != 119 || len(closed.Rows) != 1 || closed.Rows[0].CloseTime != 1753422899052 {
		t.Fatalf("closed = %+v, %v", closed, err)
	}
	details, err := loan.LTVDetails(ctx, fixture(t, "/sapi/v1/margin/loan-group/ltv-details", "groupId=9007199254740993", `[{"groupId":9007199254740993,"liquidationExitLtv":"0.800","collateralAccounts":[{"wallets":[{"accountType":"SPOT","netEquity":"5.12000"}]}]}]`), 9007199254740993)
	if err != nil || len(details) != 1 || details[0].LiquidationExitLTV != "0.800" || len(details[0].CollateralAccounts) != 1 || len(details[0].CollateralAccounts[0].Wallets) != 1 || details[0].CollateralAccounts[0].Wallets[0].NetEquity != "5.12000" {
		t.Fatalf("details = %+v, %v", details, err)
	}
	empty, err := loan.LTVDetails(ctx, fixture(t, "/sapi/v1/margin/loan-group/ltv-details", "", `[]`), 0)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty = %+v, %v", empty, err)
	}
}

func TestMaxBorrowable(t *testing.T) {
	for _, tc := range []struct {
		group       int64
		query, body string
		null        bool
	}{
		{7, "assetName=USDT&groupId=7&recvWindow=5000", `{"maxBorrowableAmount":"0.00000000"}`, false},
		{0, "assetName=USDT&recvWindow=5000", `{"maxBorrowableAmount":null}`, true},
	} {
		c := fixture(t, "/sapi/v1/margin/loan-group/max-borrowable", tc.query, tc.body)
		c.TimeOffset = 5000
		got, err := loan.MaxBorrowable(context.Background(), c, "USDT", tc.group)
		if err != nil || (got.MaxBorrowableAmount == nil) != tc.null || (!tc.null && *got.MaxBorrowableAmount != "0.00000000") {
			t.Fatalf("amount = %+v, %v", got, err)
		}
	}
}

func TestValidationAndErrors(t *testing.T) {
	ctx := context.Background()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected request") }))
	defer s.Close()
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	if _, err := loan.ClosedRiskUnits(ctx, c, loan.Page{Size: 101}); err == nil {
		t.Error("accepted oversized page")
	}
	if _, err := loan.LTVDetails(ctx, c, -1); err == nil {
		t.Error("accepted negative id")
	}
	if _, err := loan.MaxBorrowable(ctx, c, " ", 1); err == nil {
		t.Error("accepted blank asset")
	}
	rejected := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"code":-2015,"msg":"not permitted"}`, 403)
	}))
	defer rejected.Close()
	var apiErr *apierrors.Error
	if _, err := loan.GetRiskUnit(ctx, binance.NewClient("fixture-key", "fixture-secret", rejected.URL)); !errors.As(err, &apiErr) || apiErr.Code != -2015 {
		t.Fatalf("permission error: %v", err)
	}
}
