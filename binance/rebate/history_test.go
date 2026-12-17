package rebate_test

import (
	"context"
	"fmt"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/rebate"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistory(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != "GET" || r.URL.Path != "/sapi/v1/rebate/taxQuery" || !q.Has("timestamp") || !q.Has("signature") || r.Header.Get("X-MBX-APIKEY") != "test-id" {
			t.Errorf("incorrect signed request: %s %s", r.Method, r.URL.Path)
		}
		q.Del("timestamp")
		q.Del("signature")
		if q.Encode() != "page=2" {
			t.Errorf("query: %s", q.Encode())
		}
		fmt.Fprint(w, `{"status":"OK","code":"000000","data":{"page":2,"totalRecords":1,"data":[{"asset":"BNB","type":1,"amount":"0.123456789123"}]}}`)
	}))
	defer s.Close()
	out, err := rebate.History(context.Background(), binance.NewClient("test-id", "test-key", s.URL), rebate.HistoryFilter{Page: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data.Records) != 1 || out.Data.Records[0].Amount != "0.123456789123" {
		t.Fatalf("unexpected response: %+v", out)
	}
}
