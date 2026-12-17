// Package portfolio adapts the official Binance DerivativesTradingPortfolioMargin client.
package portfolio

import (
	restapi "github.com/binance/binance-connector-go/clients/derivativestradingportfoliomargin/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/derivativestradingportfoliomargin/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official DerivativesTradingPortfolioMargin REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.DerivativesTradingPortfolioMarginRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official DerivativesTradingPortfolioMargin Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.DerivativesTradingPortfolioMarginWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
