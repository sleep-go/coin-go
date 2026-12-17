// Package spot adapts the official Binance Spot client.
package spot

import (
	restapi "github.com/binance/binance-connector-go/clients/spot/src/restapi"
	websocketapi "github.com/binance/binance-connector-go/clients/spot/src/websocketapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/spot/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official Spot REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.SpotRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewWS configures the official Spot WS client without making a network request.
func NewWS(opts ...common.ConfigurationWebsocketApiOption) (*websocketapi.WebsocketAPIClient, error) {
	cfg, err := config.WS(common.SpotWebsocketApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketapi.NewWebsocketAPIClient(cfg), nil
}

// NewStreams configures the official Spot Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.SpotWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
