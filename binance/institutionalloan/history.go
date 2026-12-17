package institutionalloan

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/sleep-go/coin-go/binance"
)

// HistoryOptions selects a page and an optional time interval in milliseconds.
// Zero-valued fields are omitted.
type HistoryOptions struct {
	Page
	StartTime, EndTime int64
}

func (h HistoryOptions) apply(r *binance.Request) error {
	if h.StartTime < 0 || h.EndTime < 0 || (h.EndTime != 0 && h.StartTime > h.EndTime) {
		return errors.New("institutionalloan: invalid history time range")
	}
	r.SetOptionalParam("startTime", h.StartTime).SetOptionalParam("endTime", h.EndTime)
	return h.Page.apply(r)
}

// AssetHistoryOptions filters credit-account records by risk unit and asset.
type AssetHistoryOptions struct {
	HistoryOptions
	GroupID int64
	Asset   string
}

func (h AssetHistoryOptions) apply(r *binance.Request) error {
	if h.GroupID < 0 {
		return errors.New("institutionalloan: negative group ID")
	}
	r.SetOptionalParam("asset", h.Asset).SetOptionalParam("groupId", h.GroupID)
	return h.HistoryOptions.apply(r)
}

type RecordType string

const (
	Borrow RecordType = "BORROW"
	Repay  RecordType = "REPAY"
)

type BorrowRepayRecord struct {
	TranID    int64       `json:"tranId"`
	AssetName string      `json:"assetName"`
	Amount    json.Number `json:"amount"`
	Principal json.Number `json:"principal"`
	Interest  json.Number `json:"interest"`
	Status    string      `json:"status"`
	Type      RecordType  `json:"type"`
	Timestamp int64       `json:"timestamp"`
}

type InterestRecord struct {
	GroupID           int64       `json:"groupId"`
	AssetName         string      `json:"assetName"`
	Principal         json.Number `json:"principal"`
	InterestRate      json.Number `json:"interestRate"`
	Interest          json.Number `json:"interest"`
	InterestTimestamp int64       `json:"interestTimestamp"`
}

// BorrowRepayRecords reads past transactions; it does not place a loan or repayment.
func BorrowRepayRecords(ctx context.Context, c *binance.Client, kind RecordType, h AssetHistoryOptions) (*Records[BorrowRepayRecord], error) {
	if kind != Borrow && kind != Repay {
		return nil, errors.New("institutionalloan: expected BORROW or REPAY")
	}
	r := query("loan-group/borrow-repay").SetParam("type", string(kind))
	if err := h.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[BorrowRepayRecord]](ctx, c, r)
}

// InterestHistory returns interest accrued by the credit account.
func InterestHistory(ctx context.Context, c *binance.Client, h AssetHistoryOptions) (*Records[InterestRecord], error) {
	r := query("loan-group/interest-history")
	if err := h.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[InterestRecord]](ctx, c, r)
}

type RebateBalance struct {
	Asset         string `json:"asset"`
	Balance       string `json:"balance"`
	TotalGranted  string `json:"totalGranted"`
	TotalConsumed string `json:"totalConsumed"`
}

// RebateType is the numeric request filter, not the response's string label.
type RebateType int

const (
	RebateAdd            RebateType = 0
	RebateDeduct         RebateType = 1
	RebateInterestOffset RebateType = 2
)

type RebateRecord struct {
	Type             string `json:"type"`
	GroupID          int64  `json:"groupId"`
	RebateAsset      string `json:"rebateAsset"`
	Delta            string `json:"delta"`
	LiabilityAsset   string `json:"liabilityAsset"`
	DeductedInterest string `json:"deductedInterest"`
	ExchangeRate     string `json:"exchangeRate"`
	CreateTime       int64  `json:"createTime"`
}

// InterestRebateBalance reads a parent account's USDT rebate balance.
func InterestRebateBalance(ctx context.Context, c *binance.Client) (*RebateBalance, error) {
	return get[*RebateBalance](ctx, c, query("loan-group/interest-rebate-balance"))
}

// InterestRebateRecords returns all rebate types when kind is nil.
func InterestRebateRecords(ctx context.Context, c *binance.Client, kind *RebateType, h HistoryOptions) (*Records[RebateRecord], error) {
	r := query("loan-group/interest-rebate-balance/records")
	if kind != nil {
		if *kind < RebateAdd || *kind > RebateInterestOffset {
			return nil, errors.New("institutionalloan: invalid rebate type")
		}
		r.SetParam("type", int(*kind))
	}
	if err := h.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[RebateRecord]](ctx, c, r)
}
