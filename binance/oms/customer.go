// Package oms provides Binance OMS Toolkit customer and partner operations.
// Attribution and reporting endpoints use signed requests. The separate
// Fast API status lookup accepts a caller-supplied OAuth access token.
package oms

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// FuturesProduct selects an OMS account endpoint family. Use an end user's API
// credentials and explicitly configure the matching Futures (fapi) or Portfolio
// Margin (papi) base URL on the provided client.
type FuturesProduct string

const (
	Futures         FuturesProduct = "/fapi/v1"
	PortfolioMargin FuturesProduct = "/papi/v1"
)

// MarketType selects a futures market for queries that offer a market filter.
type MarketType int

const (
	// DefaultMarket leaves the selection to the server (USD-M).
	DefaultMarket MarketType = 0
	USDM          MarketType = 1
	COINM         MarketType = 2
)

// Customer identifies one OMS customer by its partner-assigned label.
type Customer struct {
	BrokerID   string `json:"brokerId"`
	CustomerID string `json:"customerId"`
}

// UserStatus reports whether the referred account is new and earns rebates.
type UserStatus struct {
	BrokerID      string `json:"brokerId"`
	IfNewUser     bool   `json:"ifNewUser"`
	RebateWorking bool   `json:"rebateWorking"`
}

// CustomerID queries the end user's customer ID in Futures or Portfolio Margin.
func CustomerID(ctx context.Context, c *binance.Client, product FuturesProduct, brokerID string) (*Customer, error) {
	return query[Customer](ctx, c, product, "userCustomization", brokerID, DefaultMarket)
}

// NewUserStatus queries the end user's qualification for the selected market.
func NewUserStatus(ctx context.Context, c *binance.Client, product FuturesProduct, brokerID string, market MarketType) (*UserStatus, error) {
	switch market {
	case DefaultMarket, USDM, COINM:
	default:
		return nil, fmt.Errorf("binance oms: invalid futures market type")
	}
	return query[UserStatus](ctx, c, product, "ifNewUser", brokerID, market)
}

func query[T any](ctx context.Context, c *binance.Client, product FuturesProduct, operation, brokerID string, market MarketType) (*T, error) {
	if product != Futures && product != PortfolioMargin {
		return nil, fmt.Errorf("binance oms: invalid futures product")
	}
	if brokerID == "" || strings.ContainsFunc(brokerID, unicode.IsSpace) {
		return nil, fmt.Errorf("binance oms: expected a broker ID without spaces")
	}
	if c == nil || c.APIKey == "" {
		return nil, fmt.Errorf("binance oms: API key required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: string(product) + "/apiReferral/" + operation}).SetNeedSign(true).SetParam("brokerId", brokerID)
	if market != DefaultMarket {
		req.SetParam("type", market)
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[*T](resp)
}
