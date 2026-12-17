package hkstocks

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

func estimateFixture(t *testing.T, endpoint string, query url.Values, status int, body string) *binance.Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/sapi/v1/equity-hk/order/"+endpoint ||
			r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		sig := q.Get("signature")
		q.Del("signature")
		mac := hmac.New(sha256.New, []byte("fixture-secret"))
		mac.Write([]byte(q.Encode()))
		ts, err := strconv.ParseInt(q.Get("timestamp"), 10, 64)
		if sig != hex.EncodeToString(mac.Sum(nil)) || err != nil || ts <= 0 || q.Get("recvWindow") != "5000" {
			t.Error("invalid signed query")
		}
		q.Del("timestamp")
		q.Del("recvWindow")
		if q.Encode() != query.Encode() {
			t.Errorf("query = %s; want %s", q.Encode(), query.Encode())
		}
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	c := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	c.TimeOffset = 5000
	return c
}

func TestHKOrderPreview(t *testing.T) {
	client := estimateFixture(t, "preview", url.Values{
		"symbol": {"00700"}, "quoteAsset": {"USDC"}, "side": {"BUY"}, "orderType": {"LIMIT"}, "price": {"320.40"}, "quantity": {"100"}, "timeInForce": {"DAY"}, "tradingSession": {"HK_CTS"},
	}, http.StatusOK, `{
		"currency":"HKD","turnover":"32040.00","commission":"16.02","tradingCommissionFiat":"9.61","platformFeeFiat":"6.41",
		"spreadFiat":"0.00","statutoryFee":"41.00","statutoryFeeAuthoritative":true,"totalFeeFiat":"57.02",
		"totalCost":"32097.02","netReceiveFiat":null,"quoteAsset":"USDC","commissionQuote":"2.05","tradingCommissionQuote":"1.23",
		"platformFeeQuote":"0.82","spreadQuote":"0.00","totalFeeQuote":"7.29","requiredPaymentQuote":"4104.8300000000000001",
		"netReceiveQuote":null,"fxRate":"7.7250","feeItems":[{"type":"STAMP_DUTY","typeDesc":"印花税","amount":"33.00","currency":"HKD"}],
		"tokenize":{"eligible":true,"tokenizedAsset":"HK00700B","feeRate":"0.00100000","fee":"0.10000000","totalDebited":"100.00000000","netAmount":"99.90000000"}
	}`)
	got, err := OrderPreview(context.Background(), client, OrderPreviewParams{
		Symbol: "00700", QuoteAsset: "USDC", Side: "BUY", OrderType: "LIMIT", Price: "320.40", Quantity: "100", TimeInForce: "DAY", TradingSession: "HK_CTS",
	})
	if err != nil || got == nil {
		t.Fatalf("preview got %+v, %v", got, err)
	}
	if got.Currency != "HKD" || got.QuoteAsset != "USDC" || got.RequiredPaymentQuote != "4104.8300000000000001" ||
		got.TotalCost == nil || *got.TotalCost != "32097.02" || got.NetReceiveFiat != nil || got.NetReceiveQuote != nil ||
		!got.StatutoryFeeAuthoritative || got.FXRate != "7.7250" || len(got.FeeItems) != 1 ||
		got.FeeItems[0] != (PreviewFeeItem{Type: "STAMP_DUTY", TypeDesc: "印花税", Amount: "33.00", Currency: "HKD"}) ||
		got.Tokenize == nil || !got.Tokenize.Eligible || got.Tokenize.TokenizedAsset == nil || *got.Tokenize.TokenizedAsset != "HK00700B" ||
		got.Tokenize.FeeRate == nil || *got.Tokenize.FeeRate != "0.00100000" || got.Tokenize.NetAmount != "99.90000000" {
		t.Fatalf("preview lost precision, currency or nullability: %+v", got)
	}
	client = estimateFixture(t, "preview", url.Values{
		"symbol": {"00700"}, "side": {"SELL"}, "orderType": {"STOP_LOSS_LIMIT"}, "price": {"318.10"}, "stopPrice": {"320.10"}, "quantity": {"100"},
	}, http.StatusOK, `{"totalCost":null,"netReceiveFiat":"31809.0000","netReceiveQuote":"4100.00000000","statutoryFeeAuthoritative":false,"feeItems":[],"tokenize":{"eligible":false,"tokenizedAsset":null,"feeRate":null}}`)
	got, err = OrderPreview(context.Background(), client, OrderPreviewParams{Symbol: "00700", Side: "SELL", OrderType: "STOP_LOSS_LIMIT", Price: "318.10", StopPrice: "320.10", Quantity: "100"})
	if err != nil || got == nil || got.TotalCost != nil || got.NetReceiveFiat == nil || *got.NetReceiveFiat != "31809.0000" ||
		got.NetReceiveQuote == nil || *got.NetReceiveQuote != "4100.00000000" || got.StatutoryFeeAuthoritative || got.Tokenize == nil ||
		got.Tokenize.Eligible || got.Tokenize.TokenizedAsset != nil || got.Tokenize.FeeRate != nil {
		t.Fatalf("sell preview got %+v, %v", got, err)
	}
}

func TestHKMaxBuyQuantity(t *testing.T) {
	for _, tc := range []struct{ balance, quantity string }{{"0", "0"}, {"10000.000000000001", "200"}} {
		client := estimateFixture(t, "max-quantity", url.Values{"symbol": {"00700"}, "orderType": {"LIMIT"}, "price": {"320.40"}, "balance": {tc.balance}}, http.StatusOK,
			fmt.Sprintf(`{"symbol":"00700","quoteAsset":"USDC","orderType":"LIMIT","price":"320.40","balance":%q,"quantity":%q,"lotSize":"100"}`, tc.balance, tc.quantity))
		got, err := MaxBuyQuantity(context.Background(), client, MaxBuyQuantityParams{Symbol: "00700", OrderType: "LIMIT", Price: "320.40", Balance: tc.balance})
		want := MaxBuyQuantityResponse{Symbol: "00700", QuoteAsset: "USDC", OrderType: "LIMIT", Price: "320.40", Balance: tc.balance, Quantity: tc.quantity, LotSize: "100"}
		if err != nil || got == nil || *got != want {
			t.Fatalf("max quantity = %+v, %v; want %+v", got, err, want)
		}
	}
	client := estimateFixture(t, "max-quantity", url.Values{"symbol": {"00700"}, "orderType": {"LIMIT"}, "price": {"320.40"}, "balance": {"0"}, "quoteAsset": {"USDC"}}, http.StatusForbidden, `{"code":-2015,"msg":"fixture rejected"}`)
	if _, err := MaxBuyQuantity(context.Background(), client, MaxBuyQuantityParams{Symbol: "00700", OrderType: "LIMIT", Price: "320.40", Balance: "0", QuoteAsset: "USDC"}); err == nil {
		t.Fatal("expected API rejection")
	}
}

func TestHKOrderEstimateRejectsInvalidInputBeforeTransport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid input reached transport")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()
	client := binance.NewClient("fixture-key", "fixture-secret", server.URL)
	for _, p := range []OrderPreviewParams{
		{}, {Symbol: "00700", Side: "BUY", OrderType: "MARKET", Quantity: "100"},
		{Symbol: "00700", Side: "BUY", OrderType: "LIMIT", Price: "320.40", Quantity: "100.5"},
		{Symbol: "00700", Side: "BUY", OrderType: "LIMIT", Price: "320.40", StopPrice: "319.40", Quantity: "100"},
		{Symbol: "00700", Side: "BUY", OrderType: "STOP_LOSS_LIMIT", Price: "320.40", Quantity: "100"},
		{Symbol: "00700", Side: "BUY", OrderType: "STOP_LOSS_LIMIT", Price: "320.40", StopPrice: "319.40", Quantity: "100", TradingSession: "HK_CTS"},
	} {
		if _, err := OrderPreview(context.Background(), client, p); err == nil {
			t.Fatalf("accepted invalid preview: %+v", p)
		}
	}
	for _, p := range []MaxBuyQuantityParams{
		{}, {Symbol: "00700", OrderType: "MARKET", Price: "320.40", Balance: "1"}, {Symbol: "00700", OrderType: "LIMIT", Price: "320.400", Balance: "1"},
		{Symbol: "00700", OrderType: "LIMIT", Price: "320.40", Balance: "-1"}, {Symbol: "00700", OrderType: "LIMIT", Price: "320.40", Balance: ""},
	} {
		if _, err := MaxBuyQuantity(context.Background(), client, p); err == nil {
			t.Fatalf("accepted invalid max quantity: %+v", p)
		}
	}
}
