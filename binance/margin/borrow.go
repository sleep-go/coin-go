package margin

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// BorrowRepayType selects a margin loan or a repayment.
type BorrowRepayType string

const (
	Borrow BorrowRepayType = "BORROW"
	Repay  BorrowRepayType = "REPAY"
)

func (t BorrowRepayType) valid() bool { return t == Borrow || t == Repay }
func isolatedFlag(isolated bool) string {
	if isolated {
		return "TRUE"
	}
	return "FALSE"
}

// LoanOptions selects a cross (blank symbol) or isolated margin loan/repayment.
// Amount is a positive plain decimal, and no automatic retries are made.
type LoanOptions struct {
	Asset, IsolatedSymbol, Amount string
	Type                          BorrowRepayType
}

var decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)

// SubmitBorrowRepay submits a margin borrow or repay request. Binance
// serializes these operations per account. On an ambiguous response, check
// account liabilities and history before submitting again.
func SubmitBorrowRepay(ctx context.Context, c *binance.Client, o LoanOptions) (*LoanResult, error) {
	if !o.Type.valid() {
		return nil, fmt.Errorf("binance margin: operation must be BORROW or REPAY")
	}
	if strings.TrimSpace(o.Asset) == "" || !decimalPattern.MatchString(o.Amount) || strings.Trim(o.Amount, "0.") == "" {
		return nil, fmt.Errorf("binance margin: asset and positive decimal amount are required")
	}
	if o.IsolatedSymbol != "" && strings.TrimSpace(o.IsolatedSymbol) == "" {
		return nil, fmt.Errorf("binance margin: isolated symbol must not be whitespace")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/borrow-repay"}
	req.SetParam("asset", o.Asset).SetParam("type", o.Type).SetParam("amount", o.Amount).SetParam("isIsolated", isolatedFlag(o.IsolatedSymbol != "")).SetOptionalParam("symbol", o.IsolatedSymbol)
	return query[*LoanResult](ctx, c, req.SetNeedSign(true))
}

// InterestHistoryFilter selects a margin interest history page. Times use Unix
// milliseconds; Binance limits the query interval to 30 days.
type InterestHistoryFilter struct {
	Asset, IsolatedSymbol             string
	StartTime, EndTime, Current, Size int64
}

func (f InterestHistoryFilter) apply(req *binance.Request) {
	req.SetOptionalParam("asset", f.Asset).SetOptionalParam("isolatedSymbol", f.IsolatedSymbol)
	req.SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime)
	req.SetOptionalParam("current", f.Current).SetOptionalParam("size", f.Size)
}

// GetInterestHistory returns one page of incurred margin interest.
func GetInterestHistory(ctx context.Context, c *binance.Client, f InterestHistoryFilter) (*InterestHistory, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/interestHistory"}
	f.apply(req)
	return query[*InterestHistory](ctx, c, req.SetNeedSign(true))
}

// BorrowRepayHistoryFilter selects one type of borrow/repay record. When both
// TxID and a time range are sent, Binance gives TxID precedence.
type BorrowRepayHistoryFilter struct {
	Type                                    BorrowRepayType
	Asset, IsolatedSymbol                   string
	TxID, StartTime, EndTime, Current, Size int64
}

// GetBorrowRepayHistory returns a page of margin loan or repayment records.
func GetBorrowRepayHistory(ctx context.Context, c *binance.Client, f BorrowRepayHistoryFilter) (*LoanHistory, error) {
	if !f.Type.valid() {
		return nil, fmt.Errorf("binance margin: record type must be BORROW or REPAY")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/borrow-repay"}
	(InterestHistoryFilter{Asset: f.Asset, IsolatedSymbol: f.IsolatedSymbol, StartTime: f.StartTime, EndTime: f.EndTime, Current: f.Current, Size: f.Size}).apply(req)
	req.SetParam("type", f.Type).SetOptionalParam("txId", f.TxID)
	return query[*LoanHistory](ctx, c, req.SetNeedSign(true))
}

// GetNextHourlyRates returns projected interest rates for up to 20 assets.
func GetNextHourlyRates(ctx context.Context, c *binance.Client, assets []string, isolated bool) ([]HourlyRate, error) {
	if len(assets) < 1 || len(assets) > 20 {
		return nil, fmt.Errorf("binance margin: one to twenty assets required")
	}
	for _, a := range assets {
		if strings.TrimSpace(a) == "" || strings.Contains(a, ",") {
			return nil, fmt.Errorf("binance margin: invalid asset")
		}
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/next-hourly-interest-rate"}
	req.SetParam("assets", strings.Join(assets, ",")).SetParam("isIsolated", isolatedFlag(isolated))
	return query[[]HourlyRate](ctx, c, req.SetNeedSign(true))
}

// RateHistoryFilter selects the asset and optional daily rate history range.
// A pointer to zero explicitly selects standard VIP level 0.
type RateHistoryFilter struct {
	Asset              string
	StartTime, EndTime int64
	VIPLevel           *int64
}

// GetInterestRateHistory returns historical per-day margin borrowing rates.
func GetInterestRateHistory(ctx context.Context, c *binance.Client, f RateHistoryFilter) ([]DailyRate, error) {
	if strings.TrimSpace(f.Asset) == "" {
		return nil, fmt.Errorf("binance margin: asset is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/interestRateHistory"}
	req.SetParam("asset", f.Asset).SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime)
	if f.VIPLevel != nil {
		req.SetParam("vipLevel", *f.VIPLevel)
	}
	return query[[]DailyRate](ctx, c, req.SetNeedSign(true))
}

// GetMaxBorrowable returns the asset's available borrowing amount and limit.
// Pass an empty isolated symbol for cross margin.
func GetMaxBorrowable(ctx context.Context, c *binance.Client, asset, isolatedSymbol string) (*MaxBorrowable, error) {
	if strings.TrimSpace(asset) == "" {
		return nil, fmt.Errorf("binance margin: asset is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/maxBorrowable"}
	req.SetParam("asset", asset).SetOptionalParam("isolatedSymbol", isolatedSymbol)
	return query[*MaxBorrowable](ctx, c, req.SetNeedSign(true))
}

// LoanResult describes a Binance loan result.
type LoanResult struct {
	TranID int64 `json:"tranId"`
}

// InterestHistory describes a Binance interest history.
type InterestHistory struct {
	Rows  []Interest `json:"rows"`
	Total int64      `json:"total"`
}

// Interest describes a Binance interest.
type Interest struct {
	TxID                int64  `json:"txId"`
	InterestAccruedTime int64  `json:"interestAccuredTime"`
	Asset               string `json:"asset"`
	RawAsset            string `json:"rawAsset"`
	Principal           string `json:"principal"`
	Interest            string `json:"interest"`
	InterestRate        string `json:"interestRate"`
	Type                string `json:"type"`
	IsolatedSymbol      string `json:"isolatedSymbol"`
}

// LoanHistory describes a Binance loan history.
type LoanHistory struct {
	Rows  []LoanRecord `json:"rows"`
	Total int64        `json:"total"`
}

// LoanRecord describes a Binance loan record.
type LoanRecord struct {
	Type           string `json:"type"`
	IsolatedSymbol string `json:"isolatedSymbol"`
	Amount         string `json:"amount"`
	Asset          string `json:"asset"`
	Interest       string `json:"interest"`
	Principal      string `json:"principal"`
	Status         string `json:"status"`
	Timestamp      int64  `json:"timestamp"`
	TxID           int64  `json:"txId"`
}

// HourlyRate describes a Binance hourly rate.
type HourlyRate struct {
	Asset                  string `json:"asset"`
	NextHourlyInterestRate string `json:"nextHourlyInterestRate"`
}

// DailyRate describes a Binance daily rate.
type DailyRate struct {
	Asset             string `json:"asset"`
	DailyInterestRate string `json:"dailyInterestRate"`
	Timestamp         int64  `json:"timestamp"`
	VIPLevel          int64  `json:"vipLevel"`
}

// MaxBorrowable describes a Binance max borrowable.
type MaxBorrowable struct {
	Amount      string `json:"amount"`
	BorrowLimit string `json:"borrowLimit"`
}
