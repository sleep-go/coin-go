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

// SpotCustomer is the end user's label in Spot OMS.
type SpotCustomer struct {
	CustomerID string `json:"customerId"`
}

// SpotUserStatus describes Spot rebate attribution and the account's new-user status.
type SpotUserStatus struct {
	APIAgentCode  string `json:"apiAgentCode"`
	IfNewUser     bool   `json:"ifNewUser"`
	RebateWorking bool   `json:"rebateWorking"`
	ReferrerID    int64  `json:"referrerId"`
}

// SpotCustomerID queries the label of the user whose API key is configured in c.
func SpotCustomerID(ctx context.Context, c *binance.Client, agentCode string) (*SpotCustomer, error) {
	return spotForUser[*SpotCustomer](ctx, c, "userCustomization", agentCode)
}

// SpotNewUserStatus queries new-account status for Spot for the configured end-user key.
func SpotNewUserStatus(ctx context.Context, c *binance.Client, agentCode string) (*SpotUserStatus, error) {
	return spotForUser[*SpotUserStatus](ctx, c, "ifNewUser", agentCode)
}

func spotForUser[T any](ctx context.Context, c *binance.Client, op, agentCode string) (T, error) {
	if agentCode == "" || strings.ContainsFunc(agentCode, unicode.IsSpace) {
		var zero T
		return zero, fmt.Errorf("binance oms: expected a Spot API agent code without spaces")
	}
	return signedRead[T](ctx, c, spotRequest(op).SetParam("apiAgentCode", agentCode))
}

// SpotHistoryFilter uses Unix milliseconds. Kickback permits omitted fields;
// partner rebates require a start, an end within seven days, and a limit.
type SpotHistoryFilter struct {
	StartTime int64
	EndTime   int64
	Limit     int
}

// SpotKickbackRow is one rebate credited to the current user.
type SpotKickbackRow struct {
	Income string `json:"income"`
	Asset  string `json:"asset"`
	Symbol string `json:"symbol"`
	Time   int64  `json:"time"`
}

// SpotPartnerRebateRow is one partner rebate with associated trade metadata.
type SpotPartnerRebateRow struct {
	CustomerID      string `json:"customerId"`
	Email           string `json:"email"`
	Income          string `json:"income"`
	Asset           string `json:"asset"`
	Symbol          string `json:"symbol"`
	Time            int64  `json:"time"`
	OrderID         int64  `json:"orderId"`
	TradeID         int64  `json:"tradeId"`
	DistributedTime int64  `json:"distributeTime"`
	CommissionAsset string `json:"commissionAsset"`
	Commission      string `json:"commission"`
	ConversionPrice string `json:"convertPrice"`
}

// SpotKickback queries the current account's recent Spot rebates.
func SpotKickback(ctx context.Context, c *binance.Client, f SpotHistoryFilter) ([]SpotKickbackRow, error) {
	if f.StartTime < 0 || f.EndTime < 0 || f.StartTime > 0 && f.EndTime > 0 && f.EndTime < f.StartTime || f.Limit < 0 || f.Limit > 1000 {
		return nil, fmt.Errorf("binance oms: invalid kickback range or limit")
	}
	return signedRead[[]SpotKickbackRow](ctx, c, spotRequest("kickback/recentRecord").
		SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime).SetOptionalParam("limit", f.Limit))
}

// SpotPartnerRebate queries recent Spot partner rebates using the partner API
// key. Pass an empty customer ID to omit the filter.
func SpotPartnerRebate(ctx context.Context, c *binance.Client, f SpotHistoryFilter, customerID string) ([]SpotPartnerRebateRow, error) {
	const weekMS = 7 * 24 * 60 * 60 * 1000
	if f.StartTime <= 0 || f.EndTime < f.StartTime || f.EndTime-f.StartTime > weekMS || f.Limit < 1 || f.Limit > 500 {
		return nil, fmt.Errorf("binance oms: partner rebate needs start and end within 7 days and limit 1–500")
	}
	if strings.ContainsFunc(customerID, unicode.IsSpace) {
		return nil, fmt.Errorf("binance oms: expected a customer ID without spaces")
	}
	return signedRead[[]SpotPartnerRebateRow](ctx, c, spotRequest("rebate/recentRecord").
		SetParam("startTime", f.StartTime).SetParam("endTime", f.EndTime).SetParam("limit", f.Limit).SetOptionalParam("customerId", customerID))
}

func spotRequest(operation string) *binance.Request {
	return (&binance.Request{Method: http.MethodGet, Path: "/sapi/v1/apiReferral/" + operation}).SetNeedSign(true)
}

func signedRead[T any](ctx context.Context, c *binance.Client, req *binance.Request) (T, error) {
	var zero T
	if c == nil || c.APIKey == "" {
		return zero, fmt.Errorf("binance oms: API key required")
	}
	res, err := c.Do(ctx, req)
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](res)
}
