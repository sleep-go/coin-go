// Package portfoliopro adapts the official Binance DerivativesTradingPortfolioMarginPro client.
package portfoliopro

import (
	restapi "github.com/binance/binance-connector-go/clients/derivativestradingportfoliomarginpro/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/derivativestradingportfoliomarginpro/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official DerivativesTradingPortfolioMarginPro REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.DerivativesTradingPortfolioMarginProRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official DerivativesTradingPortfolioMarginPro Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.DerivativesTradingPortfolioMarginProWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
