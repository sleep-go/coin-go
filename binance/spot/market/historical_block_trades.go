package market

import (
	"context"
	"errors"
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
	"net/http"
)

// BlockTrade represents a completed Spot block trade.
type BlockTrade struct {
	ID           int64  `json:"id"`
	Price        string `json:"price"`
	Qty          string `json:"qty"`
	QuoteQty     string `json:"quoteQty"`
	Time         int64  `json:"time"`
	IsBuyerMaker bool   `json:"isBuyerMaker"`
}

// GetHistoricalBlockTrades queries Spot block trades starting at fromID.
// A limit of zero uses the server default; the maximum is 1000.
func GetHistoricalBlockTrades(ctx context.Context, client *binance.Client, symbol string, fromID int64, limit int) ([]BlockTrade, error) {
	if symbol == "" || fromID < 0 || limit < 0 || limit > 1000 {
		return nil, errors.New("binance: invalid historical block trade query")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/api/v3/historicalBlockTrades"}
	req.SetParam("symbol", symbol).SetParam("fromId", fromID).SetOptionalParam("limit", limit)
	resp, err := client.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	return utils.ParseHttpResponse[[]BlockTrade](resp)
}
