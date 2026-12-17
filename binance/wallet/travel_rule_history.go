package wallet

import (
	"context"

	"github.com/sleep-go/coin-go/binance"
)

// TravelRuleHistoryPage sets common query filters; times are Unix milliseconds.
// A non-nil offset or limit is sent even when its value is zero.
type TravelRuleHistoryPage struct {
	Coin, Network      string
	StartTime, EndTime int64
	Offset, Limit      *int64
}

func (p TravelRuleHistoryPage) apply(r *binance.Request) {
	r.SetOptionalParam("coin", p.Coin).SetOptionalParam("network", p.Network).
		SetOptionalParam("startTime", p.StartTime).SetOptionalParam("endTime", p.EndTime)
	travelInt(r, "offset", p.Offset)
	travelInt(r, "limit", p.Limit)
}

func travelInt(r *binance.Request, key string, value *int64) {
	if value != nil {
		r.SetParam(key, *value)
	}
}

func travelBool(r *binance.Request, key string, value *bool) {
	if value != nil {
		r.SetParam(key, *value)
	}
}

type TravelRuleDepositFilterV1 struct {
	// TravelRuleIDs and TransactionIDs are comma-separated record identifiers.
	TravelRuleIDs, TransactionIDs, WalletTransferIDs string
	TravelRuleStatus                                 *int64
	PendingQuestionnaire                             *bool
	Page                                             TravelRuleHistoryPage
}

type TravelRuleDepositFilterV2 struct {
	DepositID             int64
	TransactionID         string
	RetrieveQuestionnaire *bool
	Page                  TravelRuleHistoryPage
}

type TravelRuleDeposit struct {
	Amount               string `json:"amount"`
	Coin                 string `json:"coin"`
	Network              string `json:"network"`
	DepositStatus        *int64 `json:"depositStatus"`
	Address              string `json:"address"`
	AddressTag           string `json:"addressTag"`
	TransactionID        string `json:"txId"`
	InsertTime           int64  `json:"insertTime"`
	TransferType         *int64 `json:"transferType"`
	ConfirmTimes         string `json:"confirmTimes"`
	RequireQuestionnaire *bool  `json:"requireQuestionnaire"`
}

// TravelRuleDepositV1 may contain personal questionnaire data. Do not log it.
type TravelRuleDepositV1 struct {
	TravelRuleDeposit
	TravelRuleID       int64  `json:"trId"`
	WalletTransferID   int64  `json:"tranId"`
	TravelRuleStatus   *int64 `json:"travelRuleStatus"`
	TravelRuleStatusV2 string `json:"travelRuleStatusV2"`
	CompleteTime       int64  `json:"completeTime"`
	Questionnaire      string `json:"questionnaire"`
}

type TravelRuleDepositQuestionnaire struct {
	VASPName          string `json:"vaspName"`
	DepositOriginator *int64 `json:"depositOriginator"`
}

// TravelRuleDepositV2 preserves the version-specific status and questionnaire shape.
type TravelRuleDepositV2 struct {
	TravelRuleDeposit
	DepositID               string                          `json:"depositId"`
	TravelRuleRequestStatus *int64                          `json:"travelRuleReqStatus"`
	Questionnaire           *TravelRuleDepositQuestionnaire `json:"questionnaire"`
}

// GetTravelRuleDepositHistoryV1 reads account deposits via the V1 Travel Rule API.
func GetTravelRuleDepositHistoryV1(ctx context.Context, c *binance.Client, f TravelRuleDepositFilterV1) ([]TravelRuleDepositV1, error) {
	r := travelRuleRequest("/sapi/v1/localentity/deposit/history")
	f.Page.apply(r)
	r.SetOptionalParam("trId", f.TravelRuleIDs).SetOptionalParam("txId", f.TransactionIDs).SetOptionalParam("tranId", f.WalletTransferIDs)
	travelInt(r, "travelRuleStatus", f.TravelRuleStatus)
	travelBool(r, "pendingQuestionnaire", f.PendingQuestionnaire)
	return signed[[]TravelRuleDepositV1](ctx, c, r)
}

// GetTravelRuleDepositHistoryV2 reads account deposits via the V2 Travel Rule API.
func GetTravelRuleDepositHistoryV2(ctx context.Context, c *binance.Client, f TravelRuleDepositFilterV2) ([]TravelRuleDepositV2, error) {
	r := travelRuleRequest("/sapi/v2/localentity/deposit/history")
	f.Page.apply(r)
	r.SetOptionalParam("depositId", f.DepositID).SetOptionalParam("txId", f.TransactionID)
	travelBool(r, "retrieveQuestionnaire", f.RetrieveQuestionnaire)
	return signed[[]TravelRuleDepositV2](ctx, c, r)
}

type TravelRuleWithdrawalFilter struct {
	TravelRuleIDs, TransactionID, WithdrawOrderID string
	TravelRuleStatus                              *int64
	Page                                          TravelRuleHistoryPage
}

// TravelRuleWithdrawal is used by both withdrawal-history versions. It may
// contain personal questionnaire data; do not log it.
type TravelRuleWithdrawal struct {
	ID               string `json:"id"`
	TravelRuleID     int64  `json:"trId"`
	Amount           string `json:"amount"`
	TransactionFee   string `json:"transactionFee"`
	Coin             string `json:"coin"`
	WithdrawalStatus *int64 `json:"withdrawalStatus"`
	TravelRuleStatus *int64 `json:"travelRuleStatus"`
	Address          string `json:"address"`
	TransactionID    string `json:"txId"`
	ApplyTime        string `json:"applyTime"`
	Network          string `json:"network"`
	TransferType     *int64 `json:"transferType"`
	WithdrawOrderID  string `json:"withdrawOrderId"`
	Info             string `json:"info"`
	ConfirmNo        *int64 `json:"confirmNo"`
	WalletType       *int64 `json:"walletType"`
	TransactionKey   string `json:"txKey"`
	Questionnaire    string `json:"questionnaire"`
	CompleteTime     string `json:"completeTime"`
}

// GetTravelRuleWithdrawalHistoryV1 reads withdrawals without initiating them.
func GetTravelRuleWithdrawalHistoryV1(ctx context.Context, c *binance.Client, f TravelRuleWithdrawalFilter) ([]TravelRuleWithdrawal, error) {
	return travelRuleWithdrawalHistory(ctx, c, "/sapi/v1/localentity/withdraw/history", f)
}

// GetTravelRuleWithdrawalHistoryV2 reads withdrawals without initiating them.
func GetTravelRuleWithdrawalHistoryV2(ctx context.Context, c *binance.Client, f TravelRuleWithdrawalFilter) ([]TravelRuleWithdrawal, error) {
	return travelRuleWithdrawalHistory(ctx, c, "/sapi/v2/localentity/withdraw/history", f)
}

func travelRuleWithdrawalHistory(ctx context.Context, c *binance.Client, path string, f TravelRuleWithdrawalFilter) ([]TravelRuleWithdrawal, error) {
	r := travelRuleRequest(path)
	f.Page.apply(r)
	r.SetOptionalParam("trId", f.TravelRuleIDs).SetOptionalParam("txId", f.TransactionID).SetOptionalParam("withdrawOrderId", f.WithdrawOrderID)
	travelInt(r, "travelRuleStatus", f.TravelRuleStatus)
	return signed[[]TravelRuleWithdrawal](ctx, c, r)
}
