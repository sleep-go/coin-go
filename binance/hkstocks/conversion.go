package hkstocks

import (
	"context"
	"errors"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// ConvertType identifies which kind of existing conversion to query.
type ConvertType string

const (
	Mint   ConvertType = "MINT"
	Redeem ConvertType = "REDEEM"
)

// ConvertStatusParams requires exactly one of ClientOrderID and TranID.
type ConvertStatusParams struct {
	ClientOrderID string
	TranID        int64
	ConvertType   ConvertType
}

// ConversionStatus is the latest state of an existing transaction. Status is
// P (processing), S (succeeded), or F (failed); values are returned unchanged.
// TotalAmount is nil when omitted or null, as with MINT.
type ConversionStatus struct {
	TranID                int64       `json:"tranId"`
	ClientOrderID         string      `json:"clientOrderId"`
	ConvertType           ConvertType `json:"convertType"`
	Status                string      `json:"status"`
	UnderlyingSymbol      string      `json:"underlyingSymbol"`
	TokenizedAsset        string      `json:"tokenizedAsset"`
	UnderlyingAssetAmount string      `json:"underlyingAssetAmount"`
	TokenizedAssetAmount  string      `json:"tokenizedAssetAmount"`
	Fee                   string      `json:"fee"`
	NetAmount             string      `json:"netAmount"`
	TotalAmount           *string     `json:"totalAmount"`
}

// ConvertHistoryParams requests one page of existing conversions. Zero values
// use server defaults; FromID is the preceding page's NextLastID, and the
// optional Symbol may be an HK ticker or a tokenized asset code.
type ConvertHistoryParams struct {
	StartTime int64
	EndTime   int64
	FromID    int64
	Limit     int
	Symbol    string
}

// ConversionRecord is a historical conversion; history may lag live status.
type ConversionRecord struct {
	ID                    int64       `json:"id"`
	TranID                int64       `json:"tranId"`
	UnderlyingSymbol      string      `json:"underlyingSymbol"`
	UnderlyingAssetAmount string      `json:"underlyingAssetAmount"`
	TokenizedAsset        string      `json:"tokenizedAsset"`
	TokenizedAssetAmount  string      `json:"tokenizedAssetAmount"`
	Fee                   string      `json:"fee"`
	NetAmount             string      `json:"netAmount"`
	ExternalID            string      `json:"externalId"`
	ConvertType           ConvertType `json:"convertType"`
	Status                string      `json:"status"`
	CreatedAt             int64       `json:"createdAt"`
	UpdatedAt             int64       `json:"updatedAt"`
}

// ConversionPage contains records in descending ID order. NextLastID is nil
// when omitted or null. Use it as FromID when HasMore is true.
type ConversionPage struct {
	Rows       []ConversionRecord `json:"rows"`
	HasMore    bool               `json:"hasMore"`
	NextLastID *int64             `json:"nextLastId"`
}

// ConvertStatus queries one existing HK asset conversion without modifying it.
func ConvertStatus(ctx context.Context, c *binance.Client, p ConvertStatusParams) (*ConversionStatus, error) {
	if p.ConvertType != Mint && p.ConvertType != Redeem {
		return nil, errors.New("binance hkstocks: convertType must be MINT or REDEEM")
	}
	hasClientID, hasTranID := p.ClientOrderID != "", p.TranID > 0
	if p.TranID < 0 || hasClientID == hasTranID {
		return nil, errors.New("binance hkstocks: specify exactly one of clientOrderId and a positive tranId")
	}
	req := conversionRequest("convert-status")
	req.SetParam("convertType", p.ConvertType).SetOptionalParam("tranId", p.TranID).SetOptionalParam("clientOrderId", p.ClientOrderID)
	return conversionGet[ConversionStatus](ctx, c, req)
}

// ConvertHistory reads one page of HK tokenized asset conversions. Timestamps
// are Unix milliseconds. The server truncates windows longer than 180 days.
func ConvertHistory(ctx context.Context, c *binance.Client, p ConvertHistoryParams) (*ConversionPage, error) {
	if p.StartTime < 0 || p.EndTime < 0 || p.EndTime != 0 && p.StartTime > p.EndTime {
		return nil, errors.New("binance hkstocks: invalid history time range")
	}
	if p.FromID < 0 || p.Limit < 0 || p.Limit > 100 {
		return nil, errors.New("binance hkstocks: invalid cursor or history limit")
	}
	req := conversionRequest("history")
	req.SetOptionalParam("startTime", p.StartTime).SetOptionalParam("endTime", p.EndTime).
		SetOptionalParam("fromId", p.FromID).SetOptionalParam("limit", p.Limit).SetOptionalParam("symbol", p.Symbol)
	return conversionGet[ConversionPage](ctx, c, req)
}

func conversionRequest(path string) *binance.Request {
	return (&binance.Request{Method: http.MethodGet, Path: marketPrefix + "tokenized/" + path}).SetNeedSign(true)
}

func conversionGet[T any](ctx context.Context, c *binance.Client, req *binance.Request) (*T, error) {
	if c == nil || c.APIKey == "" {
		return nil, errors.New("binance hkstocks: API key is required")
	}
	resp, err := c.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	v, err := utils.ParseHttpResponse[T](resp)
	if err != nil {
		return nil, err
	}
	return &v, nil
}
