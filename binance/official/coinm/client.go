// Package coinm adapts the official Binance DerivativesTradingCoinFutures client.
package coinm

import (
	restapi "github.com/binance/binance-connector-go/clients/derivativestradingcoinfutures/src/restapi"
	websocketapi "github.com/binance/binance-connector-go/clients/derivativestradingcoinfutures/src/websocketapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/derivativestradingcoinfutures/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official DerivativesTradingCoinFutures REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.DerivativesTradingCoinFuturesRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewWS configures the official DerivativesTradingCoinFutures WS client without making a network request.
func NewWS(opts ...common.ConfigurationWebsocketApiOption) (*websocketapi.WebsocketAPIClient, error) {
	cfg, err := config.WS(common.DerivativesTradingCoinFuturesWebsocketApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketapi.NewWebsocketAPIClient(cfg), nil
}

// NewStreams configures the official DerivativesTradingCoinFutures Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.DerivativesTradingCoinFuturesWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
