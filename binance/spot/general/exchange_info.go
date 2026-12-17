package general

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/consts"
	"github.com/sleep-go/coin-go/pkg/utils"
)

type ExchangeInfo interface {
	Call(ctx context.Context) (body *exchangeInfoResponse, err error)
}
type exchangeInfoRequest struct {
	*binance.Client
	symbols, permissions []string
}

func NewExchangeInfo(client *binance.Client, symbols, permissions []string) ExchangeInfo {
	return &exchangeInfoRequest{
		Client:      client,
		symbols:     symbols,
		permissions: permissions,
	}
}

// exchangeInfoResponse 解释响应中的 permissionSets：
// [["A","B"]] - 有权限"A"或权限"B"的账户可以下订单。
// [["A"],["B"]] - 有权限"A"和权限"B"的账户可以下订单。
// [["A"],["B","C"]] - 有权限"A"和权限"B"或权限"C"的账户可以下订单。（此处应用的是包含或，而不是排除或，因此账户可以同时拥有权限"B"和权限"C"。）
// 数据源: 缓存
type exchangeInfoResponse struct {
	Timezone   string `json:"timezone"`
	ServerTime int64  `json:"serverTime"`
	RateLimits []struct {
		RateLimitType string `json:"rateLimitType"`
		Interval      string `json:"interval"`
		IntervalNum   int    `json:"intervalNum"`
		Limit         int    `json:"limit"`
	} `json:"rateLimits"`
	ExchangeFilters []interface{} `json:"exchangeFilters"`
	Symbols         []struct {
		Symbol                          string   `json:"symbol"`
		Status                          string   `json:"status"`
		BaseAsset                       string   `json:"baseAsset"`
		BaseAssetPrecision              int      `json:"baseAssetPrecision"`
		QuoteAsset                      string   `json:"quoteAsset"`
		QuotePrecision                  int      `json:"quotePrecision"`
		QuoteAssetPrecision             int      `json:"quoteAssetPrecision"`
		BaseCommissionPrecision         int      `json:"baseCommissionPrecision"`
		QuoteCommissionPrecision        int      `json:"quoteCommissionPrecision"`
		OrderTypes                      []string `json:"orderTypes"`
		IcebergAllowed                  bool     `json:"icebergAllowed"`
		OcoAllowed                      bool     `json:"ocoAllowed"`
		OtoAllowed                      bool     `json:"otoAllowed"`
		OpoAllowed                      bool     `json:"opoAllowed"`
		AmendAllowed                    bool     `json:"amendAllowed"`
		PegInstructionsAllowed          bool     `json:"pegInstructionsAllowed"`
		MarketQuoteNotionalLimitAllowed bool     `json:"marketQuoteNotionalLimitAllowed"`
		LimitQuoteNotionalLimitAllowed  bool     `json:"limitQuoteNotionalLimitAllowed"`
		QuoteOrderQtyMarketAllowed      bool     `json:"quoteOrderQtyMarketAllowed"`
		AllowTrailingStop               bool     `json:"allowTrailingStop"`
		CancelReplaceAllowed            bool     `json:"cancelReplaceAllowed"`
		IsSpotTradingAllowed            bool     `json:"isSpotTradingAllowed"`
		IsMarginTradingAllowed          bool     `json:"isMarginTradingAllowed"`
		Filters                         []struct {
			FilterType            string `json:"filterType"`
			MinPrice              string `json:"minPrice,omitempty"`
			MaxPrice              string `json:"maxPrice,omitempty"`
			TickSize              string `json:"tickSize,omitempty"`
			MinQty                string `json:"minQty,omitempty"`
			MaxQty                string `json:"maxQty,omitempty"`
			StepSize              string `json:"stepSize,omitempty"`
			Limit                 int    `json:"limit,omitempty"`
			MinTrailingAboveDelta int    `json:"minTrailingAboveDelta,omitempty"`
			MaxTrailingAboveDelta int    `json:"maxTrailingAboveDelta,omitempty"`
			MinTrailingBelowDelta int    `json:"minTrailingBelowDelta,omitempty"`
			MaxTrailingBelowDelta int    `json:"maxTrailingBelowDelta,omitempty"`
			BidMultiplierUp       string `json:"bidMultiplierUp,omitempty"`
			BidMultiplierDown     string `json:"bidMultiplierDown,omitempty"`
			AskMultiplierUp       string `json:"askMultiplierUp,omitempty"`
			AskMultiplierDown     string `json:"askMultiplierDown,omitempty"`
			AvgPriceMins          int    `json:"avgPriceMins,omitempty"`
			MinNotional           string `json:"minNotional,omitempty"`
			ApplyMinToMarket      bool   `json:"applyMinToMarket,omitempty"`
			MaxNotional           string `json:"maxNotional,omitempty"`
			ApplyMaxToMarket      bool   `json:"applyMaxToMarket,omitempty"`
			MaxNumOrders          int    `json:"maxNumOrders,omitempty"`
			MaxNumAlgoOrders      int    `json:"maxNumAlgoOrders,omitempty"`
		} `json:"filters"`
		Permissions                     []interface{} `json:"permissions"`
		PermissionSets                  [][]string    `json:"permissionSets"`
		DefaultSelfTradePreventionMode  string        `json:"defaultSelfTradePreventionMode"`
		AllowedSelfTradePreventionModes []string      `json:"allowedSelfTradePreventionModes"`
	} `json:"symbols"`
}

// ExchangeInfoResponse contains Spot exchange and symbol trading rules.
// Existing callers of NewExchangeInfo use the same response type.
type ExchangeInfoResponse = exchangeInfoResponse

// ExchangeInfoFilter selects the rules to query. An individual symbol or a
// symbol list cannot be combined with permissions or status. Nil
// ShowPermissionSets preserves the exchange's default.
type ExchangeInfoFilter struct {
	Symbol             string
	Symbols            []string
	Permissions        []string
	ShowPermissionSets *bool
	SymbolStatus       string
}

func (f ExchangeInfoFilter) apply(r *binance.Request) error {
	hasSymbol := f.Symbol != "" || len(f.Symbols) != 0
	if f.Symbol != "" && len(f.Symbols) != 0 || hasSymbol && (len(f.Permissions) != 0 || f.SymbolStatus != "") {
		return fmt.Errorf("binance: exchange info symbol filters cannot be combined with other symbol, permission or status filters")
	}
	r.SetOptionalParam("symbol", f.Symbol).SetOptionalParam("symbolStatus", f.SymbolStatus)
	for _, filter := range []struct {
		name   string
		values []string
	}{{"symbols", f.Symbols}, {"permissions", f.Permissions}} {
		if len(filter.values) == 0 {
			continue
		}
		b, err := json.Marshal(filter.values)
		if err != nil {
			return fmt.Errorf("binance: encode exchange info filter %s: %w", filter.name, err)
		}
		r.SetParam(filter.name, string(b))
	}
	if f.ShowPermissionSets != nil {
		r.SetParam("showPermissionSets", *f.ShowPermissionSets)
	}
	return nil
}

// GetExchangeInfo queries the public Spot trading rules.
func GetExchangeInfo(ctx context.Context, client *binance.Client, f ExchangeInfoFilter) (*ExchangeInfoResponse, error) {
	r := &binance.Request{Method: http.MethodGet, Path: consts.ApiExchangeInfo}
	if err := f.apply(r); err != nil {
		return nil, err
	}
	resp, err := client.Do(ctx, r)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*ExchangeInfoResponse](resp)
}

// Call queries the Spot rules using the legacy symbol-list and permission inputs.
func (ex *exchangeInfoRequest) Call(ctx context.Context) (*exchangeInfoResponse, error) {
	return GetExchangeInfo(ctx, ex.Client, ExchangeInfoFilter{Symbols: ex.symbols, Permissions: ex.permissions})
}
