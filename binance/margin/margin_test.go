package margin_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func mockClient(t *testing.T, path, query, auth, fixture string) *binance.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != path || r.Header.Get("X-MBX-APIKEY") != "test" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		if (q.Get("timestamp") != "") != (auth != "key") || (q.Get("signature") != "") != (auth == "signed") {
			t.Errorf("wrong signing mode for %s", path)
		}
		q.Del("signature")
		q.Del("timestamp")
		want, err := url.ParseQuery(query)
		if err != nil || q.Encode() != want.Encode() {
			t.Errorf("got %s want %s", q.Encode(), want.Encode())
		}
		fmt.Fprint(w, fixture)
	}))
	t.Cleanup(s.Close)
	return binance.NewClient("test", "fixture", s.URL)
}

func TestMarginQueries(t *testing.T) {
	ctx := context.Background()
	zero := int64(0)
	t.Run("CrossAccount", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/account", "", "signed", `{"accountType":"MARGIN_1","userAssets":[{"asset":"BTC","borrowed":"0.000000001"}]}`)
		v, err := margin.GetCrossAccount(ctx, c)
		if err != nil || len(v.UserAssets) != 1 || v.UserAssets[0].Borrowed != "0.000000001" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("IsolatedAccount", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/isolated/account", "symbols=BTCUSDT,ETHUSDT", "signed", `{"assets":[{"baseAsset":{"asset":"BTC"},"symbol":"BTCUSDT"}]}`)
		v, err := margin.GetIsolatedAccount(ctx, c, "BTCUSDT", "ETHUSDT")
		if err != nil || len(v.Assets) != 1 || v.Assets[0].BaseAsset.Asset != "BTC" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("IsolatedLimit", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/isolated/accountLimit", "", "signed", `{"enabledAccount":2,"maxAccount":8}`)
		v, err := margin.GetIsolatedLimit(ctx, c)
		if err != nil || v.MaxAccount != 8 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("BNBBurn", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/bnbBurn", "", "signed", `{"spotBNBBurn":true}`)
		v, err := margin.GetBNBBurn(ctx, c)
		if err != nil || !v.SpotBNBBurn {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("TradeCoefficients", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/tradeCoeff", "", "signed", `{"normalBar":"1.5","marginCallBar":"1.3"}`)
		v, err := margin.GetTradeCoefficients(ctx, c)
		if err != nil || v.MarginCallBar != "1.3" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("CrossFees", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/crossMarginData", "coin=BTC&vipLevel=0", "signed", `[{"coin":"BTC","dailyInterest":"0.000001"}]`)
		v, err := margin.GetCrossFees(ctx, c, "BTC", &zero)
		if err != nil || len(v) != 1 || v[0].DailyInterest != "0.000001" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("IsolatedFees", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/isolatedMarginData", "symbol=BTCUSDT&vipLevel=0", "signed", `[{"symbol":"BTCUSDT","data":[{"coin":"BTC","borrowLimit":"270"}]}]`)
		v, err := margin.GetIsolatedFees(ctx, c, "BTCUSDT", &zero)
		if err != nil || len(v) != 1 || len(v[0].Data) != 1 || v[0].Data[0].BorrowLimit != "270" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("CapitalFlow", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/capital-flow", "symbol=BTCUSDT&fromId=0", "signed", `[{"id":108000000000000001,"tranId":291,"amount":"3.2"}]`)
		v, err := margin.GetCapitalFlow(ctx, c, margin.CapitalFlowFilter{Symbol: "BTCUSDT", FromID: &zero})
		if err != nil || len(v) != 1 || v[0].ID != 108000000000000001 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("CapitalFlowV2", func(t *testing.T) {
		c := mockClient(t, "/sapi/v2/margin/capital-flow", "type=BUY_INCOME&limit=25", "signed", `{"rows":[{"id":4}],"nextFromId":3}`)
		v, err := margin.GetCapitalFlowV2(ctx, c, margin.CapitalFlowFilter{Type: "BUY_INCOME", Limit: 25})
		if err != nil || v.NextFromID == nil || *v.NextFromID != 3 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("CrossPairs", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/allPairs", "symbol=BTCUSDT", "key", `[{"symbol":"BTCUSDT","id":351637150141315840}]`)
		v, err := margin.GetCrossPairs(ctx, c, "BTCUSDT")
		if err != nil || len(v) != 1 || v[0].ID != 351637150141315840 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("IsolatedPairs", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/isolated/allPairs", "symbol=ETHUSDT", "timed", `[{"symbol":"ETHUSDT"}]`)
		v, err := margin.GetIsolatedPairs(ctx, c, "ETHUSDT")
		if err != nil || len(v) != 1 || v[0].Symbol != "ETHUSDT" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("Assets", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/allAssets", "asset=BTC", "key", `[{"assetName":"BTC","userMinBorrow":"0.01"}]`)
		v, err := margin.GetAssets(ctx, c, "BTC")
		if err != nil || len(v) != 1 || v[0].UserMinBorrow != "0.01" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("PriceIndex", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/priceIndex", "symbol=BTCUSDT", "key", `{"symbol":"BTCUSDT","price":"0.000002"}`)
		v, err := margin.GetPriceIndex(ctx, c, "BTCUSDT")
		if err != nil || v.Price != "0.000002" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("ListSchedule", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/list-schedule", "", "timed", `[{"listTime":42}]`)
		v, err := margin.GetListSchedule(ctx, c)
		if err != nil || len(v) != 1 || v[0].ListTime != 42 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("DelistSchedule", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/delist-schedule", "", "timed", `[{"delistTime":111}]`)
		v, err := margin.GetDelistSchedule(ctx, c)
		if err != nil || len(v) != 1 || v[0].DelistTime != 111 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("CollateralRatios", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/crossMarginCollateralRatio", "", "key", `[{"assetNames":["BTC"],"collaterals":[{"discountRate":"0.75"}]}]`)
		v, err := margin.GetCollateralRatios(ctx, c)
		if err != nil || len(v) != 1 || len(v[0].Collaterals) != 1 || v[0].Collaterals[0].DiscountRate != "0.75" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("LimitPricePairs", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/limit-price-pairs", "", "key", `{"crossMarginSymbols":["BTCUSDT"]}`)
		v, err := margin.GetLimitPricePairs(ctx, c)
		if err != nil || len(v.CrossMarginSymbols) != 1 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("LiquidationRatios", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/risk-based-liquidation-ratio", "", "key", `[{"asset":"BTC","riskBasedLiquidationRatio":"0.02"}]`)
		v, err := margin.GetLiquidationRatios(ctx, c)
		if err != nil || len(v) != 1 || v[0].RiskBasedLiquidationRatio != "0.02" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("RestrictedAssets", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/restricted-asset", "", "key", `{"openLongRestrictedAsset":["BTC"]}`)
		v, err := margin.GetRestrictedAssets(ctx, c)
		if err != nil || len(v.OpenLongRestrictedAsset) != 1 {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("IsolatedTiers", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/isolatedMarginTier", "symbol=BTCUSDT&tier=1", "signed", `[{"tier":1,"effectiveMultiple":"10"}]`)
		v, err := margin.GetIsolatedTiers(ctx, c, "BTCUSDT", 1)
		if err != nil || len(v) != 1 || v[0].EffectiveMultiple != "10" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("LeverageBrackets", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/leverageBracket", "", "key", `[{"rank":1,"brackets":[{"maxDebt":10000,"maintenanceMarginRate":0.02}]}]`)
		v, err := margin.GetLeverageBrackets(ctx, c)
		if err != nil || len(v) != 1 || len(v[0].Brackets) != 1 || v[0].Brackets[0].MaintenanceMarginRate.String() != "0.02" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
	t.Run("AvailableInventory", func(t *testing.T) {
		c := mockClient(t, "/sapi/v1/margin/available-inventory", "type=MARGIN", "signed", `{"assets":{"BTC":"0.23"},"updateTime":100}`)
		v, err := margin.GetAvailableInventory(ctx, c, "MARGIN")
		if err != nil || v.Assets["BTC"] != "0.23" {
			t.Fatalf("response %+v, error %v", v, err)
		}
	})
}
func TestMarginErrors(t *testing.T) {
	ctx := context.Background()
	if _, err := margin.GetIsolatedAccount(ctx, nil, "a", "b", "c", "d", "e", "f"); err == nil {
		t.Fatal("expected isolated symbol limit error")
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":-1021,"msg":"invalid timestamp"}`)
	}))
	defer s.Close()
	c := binance.NewClient("test", "fixture", s.URL)
	_, err := margin.GetCrossAccount(ctx, c)
	var apiErr *apierrors.Error
	if !errors.As(err, &apiErr) || apiErr.Code != -1021 {
		t.Fatalf("API error %v", err)
	}
}
