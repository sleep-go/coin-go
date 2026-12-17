// Package usdm adapts the official Binance DerivativesTradingUsdsFutures client.
package usdm

import (
	restapi "github.com/binance/binance-connector-go/clients/derivativestradingusdsfutures/src/restapi"
	websocketapi "github.com/binance/binance-connector-go/clients/derivativestradingusdsfutures/src/websocketapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/derivativestradingusdsfutures/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official DerivativesTradingUsdsFutures REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.DerivativesTradingUsdsFuturesRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewWS configures the official DerivativesTradingUsdsFutures WS client without making a network request.
func NewWS(opts ...common.ConfigurationWebsocketApiOption) (*websocketapi.WebsocketAPIClient, error) {
	cfg, err := config.WS(common.DerivativesTradingUsdsFuturesWebsocketApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketapi.NewWebsocketAPIClient(cfg), nil
}

// NewStreams configures the official DerivativesTradingUsdsFutures Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.DerivativesTradingUsdsFuturesWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
