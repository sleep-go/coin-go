package market

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func TestFundingHistoryRateTypeAndSymbol(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/fapi/v1/fundingRate" || r.URL.Query().Get("symbol") != "EXAMPLEUSDT" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		fmt.Fprint(w, `[{"rateType":"Regular","fundingRate":"-0.010001"},{"rateType":"Special"},{"rateType":"FutureType"},{}]`)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("", "", s.URL)
	req := NewFundingRate(c).SetSymbol("EXAMPLEUSDT")
	rs, err := req.Call(context.Background(), "")
	if err != nil || len(rs) != 4 || rs[0].RateType != "Regular" || rs[0].FundingRate != "-0.010001" || rs[1].RateType != "Special" || rs[2].RateType != "FutureType" || rs[3].RateType != "" {
		t.Fatalf("%+v %v", rs, err)
	}
	if _, err := req.SetSymbol("OTHERUSDT").Call(context.Background(), "EXAMPLEUSDT"); err != nil {
		t.Fatal(err)
	}
}
