package hkstocks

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

func conversionFixture(t *testing.T, route, query, response string, status int) *binance.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/sapi/v1/equity-hk/tokenized/"+route || r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
			t.Errorf("invalid request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		mac.Write([]byte(q.Encode()))
		if sig != hex.EncodeToString(mac.Sum(nil)) || q.Get("timestamp") == "" || q.Get("recvWindow") != "5000" {
			t.Error("invalid signed query")
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		if q.Encode() != query {
			t.Errorf("query %q want %q", q.Encode(), query)
		}
		w.WriteHeader(status)
		fmt.Fprint(w, response)
	}))
	t.Cleanup(s.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	c.TimeOffset = 5000
	return c
}

func TestConvertStatus(t *testing.T) {
	const id int64 = 9007199254740995
	ctx := context.Background()
	c := conversionFixture(t, "convert-status", "clientOrderId=mint%2Bone%26two&convertType=MINT", `{"tranId":9007199254740995,"clientOrderId":"mint+one&two","convertType":"MINT","status":"P","tokenizedAssetAmount":"0.1234567890123456789","totalAmount":null}`, 200)
	got, err := ConvertStatus(ctx, c, ConvertStatusParams{ClientOrderID: "mint+one&two", ConvertType: Mint})
	if err != nil || got.TranID != id || got.Status != "P" || got.TokenizedAssetAmount != "0.1234567890123456789" || got.TotalAmount != nil {
		t.Fatal(got, err)
	}
	c = conversionFixture(t, "convert-status", "convertType=REDEEM&tranId=9007199254740995", `{"tranId":9007199254740995,"status":"S","totalAmount":"100.1230000"}`, 200)
	got, err = ConvertStatus(ctx, c, ConvertStatusParams{TranID: id, ConvertType: Redeem})
	if err != nil || got.TotalAmount == nil || *got.TotalAmount != "100.1230000" {
		t.Fatal(got, err)
	}
}

func TestConvertHistory(t *testing.T) {
	ctx := context.Background()
	c := conversionFixture(t, "history", "endTime=1790000000000&fromId=7382910000000000000&limit=100&startTime=1789000000000&symbol=03968B", `{"rows":[{"id":7382900000000000000,"tranId":9007199254740995,"fee":"0.00000000","externalId":"broker-fixture","updatedAt":1790000060000}],"hasMore":true,"nextLastId":7382900000000000000}`, 200)
	got, err := ConvertHistory(ctx, c, ConvertHistoryParams{StartTime: 1789000000000, EndTime: 1790000000000, FromID: 7382910000000000000, Limit: 100, Symbol: "03968B"})
	if err != nil || len(got.Rows) != 1 || got.Rows[0].TranID != 9007199254740995 || got.Rows[0].Fee != "0.00000000" || !got.HasMore || got.NextLastID == nil || *got.NextLastID != 7382900000000000000 {
		t.Fatal(got, err)
	}
	c = conversionFixture(t, "history", "", `{"rows":[],"hasMore":false,"nextLastId":null}`, 200)
	got, err = ConvertHistory(ctx, c, ConvertHistoryParams{})
	if err != nil || got.NextLastID != nil || got.Rows == nil || got.HasMore {
		t.Fatal(got, err)
	}
}

func TestConversionReject(t *testing.T) {
	ctx := context.Background()
	c := conversionFixture(t, "MUST-NOT-REACH", "", "", 400)
	for _, p := range []ConvertStatusParams{
		{ConvertType: Mint}, {ConvertType: Mint, ClientOrderID: "x", TranID: 1}, {TranID: 1}, {TranID: -1, ConvertType: Redeem},
	} {
		if _, err := ConvertStatus(ctx, c, p); err == nil {
			t.Fatal(p)
		}
	}
	for _, p := range []ConvertHistoryParams{{Limit: 101}, {Limit: -1}, {EndTime: 1, StartTime: 2}, {FromID: -1}, {StartTime: -1}, {EndTime: -1}} {
		if _, err := ConvertHistory(ctx, c, p); err == nil {
			t.Fatal(p)
		}
	}
	if _, err := ConvertHistory(ctx, nil, ConvertHistoryParams{}); err == nil {
		t.Fatal("missing API key")
	}
	c = conversionFixture(t, "history", "", `{"code":-2015,"msg":"fixture rejection"}`, 403)
	if _, err := ConvertHistory(ctx, c, ConvertHistoryParams{}); err == nil {
		t.Fatal("expected HTTP error")
	}
}

func TestConversionAbsentFields(t *testing.T) {
	ctx := context.Background()
	c := conversionFixture(t, "convert-status", "convertType=MINT&tranId=1", `{"tranId":1,"status":"S"}`, 200)
	status, err := ConvertStatus(ctx, c, ConvertStatusParams{TranID: 1, ConvertType: Mint})
	if err != nil || status.TotalAmount != nil {
		t.Fatal(status, err)
	}
	c = conversionFixture(t, "history", "", `{"rows":[],"hasMore":false}`, 200)
	page, err := ConvertHistory(ctx, c, ConvertHistoryParams{})
	if err != nil || page.NextLastID != nil {
		t.Fatal(page, err)
	}
}
