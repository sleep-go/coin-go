// Package pay adapts the official Binance Pay client.
package pay

import (
	restapi "github.com/binance/binance-connector-go/clients/pay/src/restapi"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official Pay REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.PayRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}
