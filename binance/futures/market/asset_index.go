package market

import (
	"context"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/consts"
	"github.com/sleep-go/coin-go/binance/internal/derivrest"
)

type AssetIndex interface {
	Call(ctx context.Context, symbol string) (body *assetIndexResponse, err error)
	CallAll(ctx context.Context) (body []*assetIndexResponse, err error)
}

type assetIndexRequest struct {
	*binance.Client
}

// NewAssetIndex retrieves the public futures asset index, including COIN-M
// settlement assets. It does not send the client's API key.
func NewAssetIndex(client *binance.Client) AssetIndex {
	return &assetIndexRequest{
		Client: client,
	}
}

type assetIndexResponse struct {
	Symbol                string `json:"symbol"`
	Time                  int64  `json:"time"`
	Index                 string `json:"index"`
	BidBuffer             string `json:"bidBuffer"`
	AskBuffer             string `json:"askBuffer"`
	BidRate               string `json:"bidRate"`
	AskRate               string `json:"askRate"`
	AutoExchangeBidBuffer string `json:"autoExchangeBidBuffer"`
	AutoExchangeAskBuffer string `json:"autoExchangeAskBuffer"`
	AutoExchangeBidRate   string `json:"autoExchangeBidRate"`
	AutoExchangeAskRate   string `json:"autoExchangeAskRate"`
}

func (t *assetIndexRequest) Call(ctx context.Context, symbol string) (body *assetIndexResponse, err error) {
	req := &binance.Request{
		Method: http.MethodGet,
		Path:   consts.FApiMarketAssetIndex,
	}
	req.SetParam("symbol", symbol)
	return derivrest.Call[*assetIndexResponse](ctx, t.Client, req, derivrest.Public)
}
func (t *assetIndexRequest) CallAll(ctx context.Context) (body []*assetIndexResponse, err error) {
	req := &binance.Request{
		Method: http.MethodGet,
		Path:   consts.FApiMarketAssetIndex,
	}
	return derivrest.Call[[]*assetIndexResponse](ctx, t.Client, req, derivrest.Public)
}

// ****************************** Websocket 行情推送 *******************************

// ****************************** Websocket Api *******************************
