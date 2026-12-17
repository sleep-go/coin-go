package oms

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// HistoryFilter selects a partner-wide Futures report's market and time range.
// Times are Unix milliseconds. Zero-valued fields use the server's defaults.
type HistoryFilter struct {
	Market    MarketType
	StartTime int64
	EndTime   int64
	Limit     int
}

// PartnerOverview is the latest aggregate rebate and activity information.
type PartnerOverview struct {
	BrokerID                       string `json:"brokerId"`
	NewTraderRebateCommission      string `json:"newTraderRebateCommission"`
	ExistingTraderRebateCommission string `json:"oldTraderRebateCommission"`
	TotalTraderCount               int64  `json:"totalTradeUser"`
	Unit                           string `json:"unit"`
	TotalTradeVolume               string `json:"totalTradeVol"`
	TotalRebateVolume              string `json:"totalRebateVol"`
	Time                           int64  `json:"time"`
}

// TradeVolumeRow is one period of traded volume.
type TradeVolumeRow struct {
	Unit   string `json:"unit"`
	Volume string `json:"tradeVol"`
	Time   int64  `json:"time"`
}

// RebateVolumeRow is one period of rebate volume.
type RebateVolumeRow struct {
	Unit   string `json:"unit"`
	Volume string `json:"rebateVol"`
	Time   int64  `json:"time"`
}

// TraderCountRow uses the broker endpoint's string-encoded counts.
type TraderCountRow struct {
	NewTraders      string `json:"newTrader"`
	ExistingTraders string `json:"oldTrader"`
	Time            int64  `json:"time"`
}

// TraderSummaryRow is one period of activity attributed to a customer.
type TraderSummaryRow struct {
	CustomerID   string `json:"customerId"`
	Unit         string `json:"unit"`
	TradeVolume  string `json:"tradeVol"`
	RebateVolume string `json:"rebateVol"`
	Time         int64  `json:"time"`
}

// Overview queries the latest partner overview. Use a broker API key with
// OMS reporting permission and the fapi base URL for all report queries,
// including COIN-M report queries.
func Overview(ctx context.Context, c *binance.Client, market MarketType) (*PartnerOverview, error) {
	return report[*PartnerOverview](ctx, c, "overview", HistoryFilter{Market: market}, "")
}

// TradeVolume queries the reported trade volume for the partner.
func TradeVolume(ctx context.Context, c *binance.Client, f HistoryFilter) ([]TradeVolumeRow, error) {
	return report[[]TradeVolumeRow](ctx, c, "tradeVol", f, "")
}

// RebateVolume queries the reported rebate volume for the partner.
func RebateVolume(ctx context.Context, c *binance.Client, f HistoryFilter) ([]RebateVolumeRow, error) {
	return report[[]RebateVolumeRow](ctx, c, "rebateVol", f, "")
}

// TraderCounts queries new and existing trader counts for the partner.
func TraderCounts(ctx context.Context, c *binance.Client, f HistoryFilter) ([]TraderCountRow, error) {
	return report[[]TraderCountRow](ctx, c, "traderNum", f, "")
}

// TraderSummary optionally filters partner activity by the given customer ID.
func TraderSummary(ctx context.Context, c *binance.Client, f HistoryFilter, customerID string) ([]TraderSummaryRow, error) {
	return report[[]TraderSummaryRow](ctx, c, "traderSummary", f, customerID)
}

func report[T any](ctx context.Context, c *binance.Client, path string, f HistoryFilter, customerID string) (T, error) {
	var zero T
	switch f.Market {
	case DefaultMarket, USDM, COINM:
	default:
		return zero, fmt.Errorf("binance oms: invalid futures market type")
	}
	if f.StartTime < 0 || f.EndTime < 0 || f.StartTime > 0 && f.EndTime > 0 && f.EndTime < f.StartTime || f.Limit < 0 || f.Limit > 1000 {
		return zero, fmt.Errorf("binance oms: invalid report time range or limit")
	}
	if strings.ContainsFunc(customerID, unicode.IsSpace) {
		return zero, fmt.Errorf("binance oms: expected a customer ID without spaces")
	}
	if c == nil || c.APIKey == "" {
		return zero, fmt.Errorf("binance oms: API key required")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: string(Futures) + "/apiReferral/" + path}).SetNeedSign(true).
		SetOptionalParam("type", f.Market).
		SetOptionalParam("startTime", f.StartTime).
		SetOptionalParam("endTime", f.EndTime).
		SetOptionalParam("limit", f.Limit).
		SetOptionalParam("customerId", customerID)
	resp, err := c.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](resp)
}
