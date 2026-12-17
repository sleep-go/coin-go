// Package alpha adapts the official Binance Alpha client.
package alpha

import (
	restapi "github.com/binance/binance-connector-go/clients/alpha/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/alpha/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official Alpha REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.AlphaRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official Alpha Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.AlphaWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
