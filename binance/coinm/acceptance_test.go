package coinm_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/coinm"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

type contractTransport func(*http.Request) (*http.Response, error)

func (f contractTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// The cases use stand-alone wire fixtures based on the COIN-M catalog shapes
// (not generated from the implementation's manifest). No request leaves this process.
func TestNativeRESTWireAcceptance(t *testing.T) {
	ctx := context.Background()
	bigID := int64(9007199254740993)
	for _, tc := range []struct {
		name, method, path, auth, query, response string
		status                                    int
		call                                      func(*testing.T, *coinm.Client)
	}{
		{
			name: "public depth called with credentialed client", method: "GET", path: "/dapi/v1/depth", query: "limit=5&symbol=BTCUSD_PERP",
			response: `{"lastUpdateId":9007199254740993,"symbol":"BTCUSD_PERP","pair":"BTCUSD","E":1797480000001,"T":1797480000000,"bids":[["9638.00000000000001","431.000"]],"asks":[["9638.400","12.000"]]}`,
			call: func(t *testing.T, c *coinm.Client) {
				limit := int64(5)
				got, err := c.Depth(ctx, coinm.DepthParams{Symbol: "BTCUSD_PERP", Limit: &limit})
				if err != nil || got.LastUpdateID != bigID || got.Time != 1797480000000 || got.EventTime != 1797480000001 || len(got.Bids) != 1 || got.Bids[0] != [2]string{"9638.00000000000001", "431.000"} || len(got.Asks) != 1 || got.Asks[0] != [2]string{"9638.400", "12.000"} {
					t.Errorf("depth = %+v, %v", got, err)
				}
			},
		},
		{
			name: "historical trades key only", method: "GET", path: "/dapi/v1/historicalTrades", auth: "key", query: "fromId=9007199254740993&symbol=BTCUSD_PERP",
			response: `[{"id":9007199254740993,"price":"9642.200","qty":"1","baseQty":"0.01037108000000000001","time":1797480000000,"isBuyerMaker":true}]`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.HistoricalTrades(ctx, coinm.HistoricalTradesParams{Symbol: "BTCUSD_PERP", FromID: &bigID})
				if err != nil || len(got) != 1 || got[0].Id != bigID || got[0].BaseQty != "0.01037108000000000001" || !got[0].IsBuyerMaker {
					t.Errorf("trades = %+v, %v", got, err)
				}
			},
		},
		{
			name: "balance preserves settlement-unit amounts", method: "GET", path: "/dapi/v1/balance", auth: "signed",
			response: `[{"accountAlias":"mock-test","asset":"BTC","balance":"0.002500000000000001","withdrawAvailable":"0.001","crossWalletBalance":"0.00241969","crossUnPnl":"-0.000000010","availableBalance":"0.00241969","updateTime":1797480000000}]`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.Balances(ctx)
				if err != nil || len(got) != 1 || got[0].Asset != "BTC" || got[0].Balance != "0.002500000000000001" || got[0].CrossUnPnl != "-0.000000010" || got[0].UpdateTime != 1797480000000 {
					t.Errorf("balances = %+v, %v", got, err)
				}
			},
		},
		{
			name: "get order retains fills and large IDs", method: "GET", path: "/dapi/v1/order", auth: "signed", query: "orderId=9007199254740993&symbol=BTCUSD_PERP",
			response: `{"symbol":"BTCUSD_PERP","pair":"BTCUSD","orderId":9007199254740993,"avgPrice":"105001.0001","cumBase":"0.00095237","origQty":"1","executedQty":"1","status":"FILLED"}`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.QueryOrder(ctx, coinm.QueryOrderParams{Symbol: "BTCUSD_PERP", OrderID: &bigID})
				if err != nil || got.OrderID != bigID || got.Status != "FILLED" || got.AvgPrice != "105001.0001" || got.CumBase != "0.00095237" {
					t.Errorf("order = %+v, %v", got, err)
				}
			},
		},
		{
			name: "new order signs escaped ID and decodes current acknowledgement", method: "POST", path: "/dapi/v1/order", auth: "signed",
			query:    "newClientOrderId=sdk%3Aabc%2F1&price=105001.00000000000000001&quantity=1&reduceOnly=false&side=BUY&symbol=BTCUSD_PERP&timeInForce=GTC&type=LIMIT",
			response: `{"symbol":"BTCUSD_PERP","pair":"BTCUSD","orderId":9007199254740993,"clientOrderId":"sdk:abc/1","status":"NEW","price":"105001.00000000000000001","origQty":"1","executedQty":"0","reduceOnly":false}`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.PlaceOrder(ctx, coinm.PlaceOrderParams{Symbol: "BTCUSD_PERP", Side: "BUY", Type: "LIMIT", TimeInForce: "GTC", NewClientOrderID: "sdk:abc/1", Quantity: "1", Price: "105001.00000000000000001", ReduceOnly: "false"})
				if err != nil || got.OrderID != bigID || got.ClientOrderID != "sdk:abc/1" || got.Price != "105001.00000000000000001" || got.Status != "NEW" {
					t.Errorf("ack = %+v, %v", got, err)
				}
			},
		},
		{
			name: "conditional cancel reports string success code", method: "DELETE", path: "/dapi/v1/algoOrder", auth: "signed", query: "algoId=9007199254740993",
			response: `{"algoId":9007199254740993,"clientAlgoId":"algo-sdk-test","code":"200","msg":"success"}`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.CancelAlgoOrder(ctx, coinm.CancelAlgoOrderParams{AlgoID: &bigID})
				if err != nil || got.AlgoID != bigID || got.Code.String() != "200" || got.ClientAlgoID != "algo-sdk-test" {
					t.Errorf("algo cancel = %+v, %v", got, err)
				}
			},
		},
		{
			name: "start key only", method: "POST", path: "/dapi/v1/listenKey", auth: "key", response: `{"listenKey":"offline-fixture"}`,
			call: func(t *testing.T, c *coinm.Client) {
				got, err := c.StartUserStream(ctx)
				if err != nil || got.ListenKey != "offline-fixture" {
					t.Errorf("start = %+v, %v", got, err)
				}
			},
		},
		{
			name: "exchange errors remain distinct and writes are not retried", method: "POST", path: "/dapi/v1/order", auth: "signed", query: "side=BUY&symbol=BTCUSD_PERP&type=LIMIT",
			status: 503, response: `{"code":-1000,"msg":"temporary exchange failure"}`,
			call: func(t *testing.T, c *coinm.Client) {
				_, err := c.PlaceOrder(ctx, coinm.PlaceOrderParams{Symbol: "BTCUSD_PERP", Side: "BUY", Type: "LIMIT"})
				var remote *apierrors.Error
				if !errors.As(err, &remote) || remote.Code != -1000 {
					t.Errorf("expected exchange error -1000, got %v", err)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			client := binance.NewClient("fixture-key", "fixture-secret", "https://exchange.invalid")
			client.HTTPClient = &http.Client{Transport: contractTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != tc.method || r.URL.Path != tc.path || r.URL.Host != "exchange.invalid" {
					t.Errorf("route: %s %s", r.Method, r.URL)
				}
				wantKey := ""
				if tc.auth != "" {
					wantKey = "fixture-key"
				}
				if r.Header.Get("X-MBX-APIKEY") != wantKey {
					t.Error("incorrect API key transmission")
				}
				q := r.URL.Query()
				if tc.auth == "signed" {
					gotSig := q.Get("signature")
					q.Del("signature")
					mac := hmac.New(sha256.New, []byte("fixture-secret"))
					_, _ = mac.Write([]byte(q.Encode()))
					if !hmac.Equal([]byte(gotSig), []byte(hex.EncodeToString(mac.Sum(nil)))) || q.Get("timestamp") == "" {
						t.Error("incorrect signature or missing timestamp")
					}
					q.Del("timestamp")
				}
				if q.Encode() != tc.query {
					t.Errorf("query after auth = %q, want %q", q.Encode(), tc.query)
				}
				if r.Body != nil && r.Body != http.NoBody {
					t.Error("unexpected body")
				}
				status := tc.status
				if status == 0 {
					status = http.StatusOK
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(tc.response))}, nil
			})}
			tc.call(t, coinm.NewClient(client))
			if calls != 1 {
				t.Errorf("sent %d requests, want 1", calls)
			}
		})
	}
}
