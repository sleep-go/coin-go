// Package cms adapts the official Binance Cms client.
package cms

import (
	websocketstreams "github.com/binance/binance-connector-go/clients/cms/src/websocketstreams"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewStreams configures the official Cms Streams client without making a network request.
func NewStreams(opts ...common.ConfigurationWebsocketStreamsOption) (*websocketstreams.WebsocketStreamsClient, error) {
	cfg, err := config.Streams(common.CmsWebsocketStreamsProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return websocketstreams.NewWebsocketStreamsClient(cfg), nil
}
