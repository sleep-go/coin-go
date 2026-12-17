package coinm_test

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
	"github.com/sleep-go/coin-go/binance/coinm"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestReadContracts(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("unexpected method %s", r.Method)
		}
		q := r.URL.Query()
		switch r.URL.Path {
		case "/dapi/v1/markPriceKlines":
			if q.Encode() != "interval=1m&startTime=0&symbol=BTCUSD_PERP" {
				t.Errorf("bad query: %v", q)
			}
			fmt.Fprint(w, `[[100,"10.00000000000000001","11","9","10","0",200,"0",5,"0","0","0"]]`)
		case "/dapi/v1/account":
			if r.Header.Get("X-MBX-APIKEY") != "fixture" || q.Get("timestamp") == "" {
				t.Error("missing credentials")
			}
			sig := q.Get("signature")
			q.Del("signature")
			mac := hmac.New(sha256.New, []byte("not-a-key"))
			mac.Write([]byte(q.Encode()))
			if sig != hex.EncodeToString(mac.Sum(nil)) {
				t.Error("incorrect HMAC")
			}
			fmt.Fprint(w, `{"assets":[{"asset":"BTC","walletBalance":"0.0000000000001"}],"positions":[{"symbol":"BTCUSD_PERP","positionAmt":"2"}],"canTrade":true}`)
		case "/dapi/v1/depth":
			w.WriteHeader(400)
			fmt.Fprint(w, `{"code":-1121,"msg":"unknown"}`)
		default:
			t.Errorf("unknown path: %s", r.URL.Path)
		}
	}))
	defer s.Close()
	c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	ctx := context.Background()
	start := int64(0)
	bars, err := c.MarkPriceKlines(ctx, coinm.MarkPriceKlinesParams{Symbol: "BTCUSD_PERP", Interval: "1m", StartTime: &start})
	if err != nil || len(bars) != 1 || bars[0].Open != "10.00000000000000001" || bars[0].CloseTime != 200 {
		t.Fatalf("bars: %+v, %v", bars, err)
	}
	a, err := c.Account(ctx)
	if err != nil || len(a.Assets) != 1 || a.Assets[0].WalletBalance != "0.0000000000001" || len(a.Positions) != 1 || a.Positions[0].PositionAmt != "2" {
		t.Fatalf("account: %+v, %v", a, err)
	}
	_, err = c.Depth(ctx, coinm.DepthParams{Symbol: "BAD"})
	var e *apierrors.Error
	if !errors.As(err, &e) || e.Code != -1121 {
		t.Fatalf("server error: %v", err)
	}
}

func TestBatchOrderEncoding(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/dapi/v1/batchOrders" || r.URL.Query().Get("orderIdList") != "[9007199254740993,2]" || r.URL.Query().Get("signature") == "" {
			t.Error("incorrect batch request")
		}
		fmt.Fprint(w, `[{"orderId":9007199254740993},{"code":-2011,"msg":"unknown"}]`)
	}))
	defer s.Close()
	c := coinm.NewClient(binance.NewClient("fixture", "not-a-key", s.URL))
	out, err := c.CancelBatchOrders(context.Background(), coinm.CancelBatchOrdersParams{Symbol: "BTCUSD_PERP", OrderIDList: []int64{9007199254740993, 2}})
	if err != nil || len(out) != 2 || out[0].OrderID != 9007199254740993 || out[1].Code.String() != "-2011" {
		t.Fatalf("batch: %+v, %v", out, err)
	}
}
