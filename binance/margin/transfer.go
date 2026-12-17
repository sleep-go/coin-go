package margin

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// TransferHistoryFilter selects a margin transfer page. Type filters ROLL_IN
// or ROLL_OUT. Request timestamps are Unix milliseconds.
type TransferHistoryFilter struct {
	Asset, Type, IsolatedSymbol       string
	StartTime, EndTime, Current, Size int64
}

// GetTransferHistory returns cross or isolated margin transfer records. Binance
// limits the requested interval to 30 days.
func GetTransferHistory(ctx context.Context, c *binance.Client, f TransferHistoryFilter) (*TransferHistory, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/transfer"}
	(InterestHistoryFilter{Asset: f.Asset, IsolatedSymbol: f.IsolatedSymbol, StartTime: f.StartTime, EndTime: f.EndTime, Current: f.Current, Size: f.Size}).apply(req)
	req.SetOptionalParam("type", f.Type)
	return query[*TransferHistory](ctx, c, req.SetNeedSign(true))
}

// GetMaxTransferable returns the maximum transferable amount for an asset.
// An empty isolated symbol selects cross margin.
func GetMaxTransferable(ctx context.Context, c *binance.Client, asset, isolatedSymbol string) (*TransferLimit, error) {
	if strings.TrimSpace(asset) == "" {
		return nil, fmt.Errorf("binance margin: asset is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/maxTransferable"}
	req.SetParam("asset", asset).SetOptionalParam("isolatedSymbol", isolatedSymbol)
	return query[*TransferLimit](ctx, c, req.SetNeedSign(true))
}

// TransferHistory describes a Binance transfer history.
type TransferHistory struct {
	Rows  []TransferRecord `json:"rows"`
	Total int64            `json:"total"`
}

// TransferRecord describes a Binance transfer record.
type TransferRecord struct {
	Amount     string `json:"amount"`
	Asset      string `json:"asset"`
	Status     string `json:"status"`
	Timestamp  int64  `json:"timestamp"`
	TxID       int64  `json:"txId"`
	Type       string `json:"type"`
	TransFrom  string `json:"transFrom"`
	TransTo    string `json:"transTo"`
	FromSymbol string `json:"fromSymbol"`
	ToSymbol   string `json:"toSymbol"`
}

// TransferLimit describes a Binance transfer limit.
type TransferLimit struct {
	Amount string `json:"amount"`
}
