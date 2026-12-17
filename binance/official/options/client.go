// Package options adapts the official Binance DerivativesTradingOptions client.
package options

import (
	restapi "github.com/binance/binance-connector-go/clients/derivativestradingoptions/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/derivativestradingoptions/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official DerivativesTradingOptions REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.DerivativesTradingOptionsRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official DerivativesTradingOptions Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.DerivativesTradingOptionsWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
