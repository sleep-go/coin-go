package hkstocks

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// OrderPreviewParams describes a hypothetical order, not a submission.
// Quantity is whole shares; both prices are in HKD. QuoteAsset, TimeInForce
// and TradingSession can be left empty to use server defaults.
type OrderPreviewParams struct {
	Symbol         string
	QuoteAsset     string
	Side           string
	OrderType      string
	Price          string
	StopPrice      string
	Quantity       string
	TimeInForce    string
	TradingSession string
}

// PreviewFeeItem is a single fee returned by Binance, without aggregation.
type PreviewFeeItem struct {
	Type     string `json:"type"`
	TypeDesc string `json:"typeDesc"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

// PreviewTokenization is an estimate for buys, not a mint or a guarantee.
type PreviewTokenization struct {
	Eligible       bool    `json:"eligible"`
	TokenizedAsset *string `json:"tokenizedAsset"`
	FeeRate        *string `json:"feeRate"`
	Fee            string  `json:"fee"`
	TotalDebited   string  `json:"totalDebited"`
	NetAmount      string  `json:"netAmount"`
}

// OrderPreviewResponse keeps fiat (HKD) and quote amounts separate and does
// not round decimal strings. A false StatutoryFeeAuthoritative means the fee
// is estimated; RequiredPaymentQuote describes the prospective debit.
type OrderPreviewResponse struct {
	Currency                  string               `json:"currency"`
	Turnover                  string               `json:"turnover"`
	Commission                string               `json:"commission"`
	TradingCommissionFiat     string               `json:"tradingCommissionFiat"`
	PlatformFeeFiat           string               `json:"platformFeeFiat"`
	SpreadFiat                string               `json:"spreadFiat"`
	StatutoryFee              string               `json:"statutoryFee"`
	StatutoryFeeAuthoritative bool                 `json:"statutoryFeeAuthoritative"`
	TotalFeeFiat              string               `json:"totalFeeFiat"`
	TotalCost                 *string              `json:"totalCost"`
	NetReceiveFiat            *string              `json:"netReceiveFiat"`
	QuoteAsset                string               `json:"quoteAsset"`
	CommissionQuote           string               `json:"commissionQuote"`
	TradingCommissionQuote    string               `json:"tradingCommissionQuote"`
	PlatformFeeQuote          string               `json:"platformFeeQuote"`
	SpreadQuote               string               `json:"spreadQuote"`
	TotalFeeQuote             string               `json:"totalFeeQuote"`
	RequiredPaymentQuote      string               `json:"requiredPaymentQuote"`
	NetReceiveQuote           *string              `json:"netReceiveQuote"`
	FXRate                    string               `json:"fxRate"`
	FeeItems                  []PreviewFeeItem     `json:"feeItems"`
	Tokenize                  *PreviewTokenization `json:"tokenize"`
}

// MaxBuyQuantityParams uses the caller's Balance in QuoteAsset, not the
// wallet balance. Zero balance is supplied as "0"; Price is in HKD.
type MaxBuyQuantityParams struct {
	Symbol     string
	QuoteAsset string
	OrderType  string
	Price      string
	Balance    string
}

// MaxBuyQuantityResponse returns the server's whole-lot calculation without
// rounding or decimal conversion by the SDK.
type MaxBuyQuantityResponse struct {
	Symbol     string `json:"symbol"`
	QuoteAsset string `json:"quoteAsset"`
	OrderType  string `json:"orderType"`
	Price      string `json:"price"`
	Balance    string `json:"balance"`
	Quantity   string `json:"quantity"`
	LotSize    string `json:"lotSize"`
}

// OrderPreview queries the signed, read-only USER_DATA fee and proceeds
// estimate. It does not place an order. Binance omits some placement checks,
// such as tick alignment, during preview.
// See https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#order-preview.
func OrderPreview(ctx context.Context, c *binance.Client, p OrderPreviewParams) (*OrderPreviewResponse, error) {
	if err := validateOrderEstimate(p.Symbol, p.OrderType, p.Price); err != nil {
		return nil, err
	}
	if p.Side != "BUY" && p.Side != "SELL" {
		return nil, errors.New("binance hkstocks: preview side must be BUY or SELL")
	}
	if p.QuoteAsset != "" && p.QuoteAsset != "USDC" {
		return nil, errors.New("binance hkstocks: preview quoteAsset must be USDC")
	}
	if !estimateDecimal(p.Quantity, 0, false) {
		return nil, errors.New("binance hkstocks: preview quantity must be positive whole shares")
	}
	if p.TimeInForce != "" && p.TimeInForce != "DAY" && p.TimeInForce != "GTC" {
		return nil, errors.New("binance hkstocks: preview timeInForce must be DAY or GTC")
	}
	if p.OrderType == "LIMIT" {
		if p.StopPrice != "" {
			return nil, errors.New("binance hkstocks: preview stopPrice is forbidden for LIMIT")
		}
		if p.TradingSession != "" && p.TradingSession != "HK_AUC_CTS" && p.TradingSession != "HK_CTS" {
			return nil, errors.New("binance hkstocks: invalid preview tradingSession")
		}
	} else {
		if !estimateDecimal(p.StopPrice, 2, false) {
			return nil, errors.New("binance hkstocks: preview requires a positive stopPrice with at most two decimal places")
		}
		if p.TradingSession != "" {
			return nil, errors.New("binance hkstocks: preview tradingSession is allowed only for LIMIT")
		}
	}
	q := signedEstimateRequest("preview").SetParam("symbol", p.Symbol).SetParam("side", p.Side).
		SetParam("orderType", p.OrderType).SetParam("price", p.Price).SetParam("quantity", p.Quantity).
		SetOptionalParam("quoteAsset", p.QuoteAsset).SetOptionalParam("stopPrice", p.StopPrice).
		SetOptionalParam("timeInForce", p.TimeInForce).SetOptionalParam("tradingSession", p.TradingSession)
	return getOrderEstimate[OrderPreviewResponse](ctx, c, q)
}

// MaxBuyQuantity queries the signed USER_DATA calculation for a caller-given
// budget. It does not fetch a wallet balance or place an order.
// See https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#max-buy-quantity.
func MaxBuyQuantity(ctx context.Context, c *binance.Client, p MaxBuyQuantityParams) (*MaxBuyQuantityResponse, error) {
	if err := validateOrderEstimate(p.Symbol, p.OrderType, p.Price); err != nil {
		return nil, err
	}
	if !estimateDecimal(p.Balance, -1, true) {
		return nil, errors.New("binance hkstocks: balance must be a nonnegative decimal string")
	}
	q := signedEstimateRequest("max-quantity").SetParam("symbol", p.Symbol).SetParam("orderType", p.OrderType).
		SetParam("price", p.Price).SetParam("balance", p.Balance).SetOptionalParam("quoteAsset", p.QuoteAsset)
	return getOrderEstimate[MaxBuyQuantityResponse](ctx, c, q)
}

func validateOrderEstimate(symbol, orderType, price string) error {
	if !validSymbol(symbol) {
		return errors.New("binance hkstocks: expected a five-digit HKEX ticker")
	}
	switch orderType {
	case "LIMIT", "STOP_LOSS_LIMIT", "TAKE_PROFIT_LIMIT":
	default:
		return errors.New("binance hkstocks: order estimates require a supported limit order type")
	}
	if !estimateDecimal(price, 2, false) {
		return errors.New("binance hkstocks: price must be positive with at most two decimal places")
	}
	return nil
}

// estimateDecimal checks plain decimal notation without parsing into a
// machine number. A negative scale means there is no documented precision cap.
func estimateDecimal(value string, scale int, allowZero bool) bool {
	whole, fraction, point := strings.Cut(value, ".")
	if whole == "" || point && (fraction == "" || scale >= 0 && len(fraction) > scale) {
		return false
	}
	nonzero := false
	for _, part := range [...]string{whole, fraction} {
		for i := range len(part) {
			b := part[i]
			if b < '0' || b > '9' {
				return false
			}
			nonzero = nonzero || b != '0'
		}
	}
	return allowZero || nonzero
}

func signedEstimateRequest(path string) *binance.Request {
	return (&binance.Request{Method: http.MethodGet, Path: marketPrefix + "order/" + path}).SetNeedSign(true)
}

func getOrderEstimate[T any](ctx context.Context, c *binance.Client, req *binance.Request) (*T, error) {
	if c == nil || c.APIKey == "" {
		return nil, errors.New("binance hkstocks: API key is required")
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	v, err := utils.ParseHttpResponse[T](resp)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
