// Package stocks adapts the official Binance Stocks client.
package stocks

import (
	restapi "github.com/binance/binance-connector-go/clients/stocks/src/restapi"
	websocketstreams "github.com/binance/binance-connector-go/clients/stocks/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official Stocks REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.StocksRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}

// NewStreams configures the official Stocks Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.StocksWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
