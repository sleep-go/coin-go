// Package staking adapts the official Binance Staking client.
package staking

import (
	restapi "github.com/binance/binance-connector-go/clients/staking/src/restapi"
	"github.com/binance/binance-connector-go/common/v2/common"
	"github.com/sleep-go/coin-go/binance/official/internal/config"
)

// NewREST configures the official Staking REST client without making a network request.
func NewREST(opts ...common.ConfigurationRestAPIOption) (*restapi.RestAPIClient, error) {
	cfg, err := config.REST(common.StakingRestApiProdUrl, opts...)
	if err != nil {
		return nil, err
	}
	return restapi.NewRestAPIClient(cfg), nil
}
