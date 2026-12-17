// Package w3wprediction adapts the official Binance W3wPrediction client.
package w3wprediction

import (
	restapi "github.com/binance/binance-connector-go/clients/w3wprediction/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/w3wprediction/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official W3wPrediction REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.W3wPredictionRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official W3wPrediction Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.W3wPredictionWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
