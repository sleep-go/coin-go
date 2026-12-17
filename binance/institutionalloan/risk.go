// Package institutionalloan exposes signed, read-only Binance Institutional
// Loan queries. It never borrows, repays, transfers or changes a risk unit.
package institutionalloan

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// Page uses one-based pagination. Zero values select server defaults.
type Page struct{ Current, Size int64 }

// Records contains a page of records and the total count reported by Binance.
type Records[T any] struct {
	Total int64 `json:"total"`
	Rows  []T   `json:"rows"`
}

func (p Page) apply(r *binance.Request) error {
	if p.Current < 0 || p.Size < 0 || p.Size > 100 {
		return errors.New("institutionalloan: invalid page or size (maximum 100)")
	}
	r.SetOptionalParam("current", p.Current).SetOptionalParam("size", p.Size)
	return nil
}

func get[T any](ctx context.Context, c *binance.Client, r *binance.Request) (T, error) {
	var zero T
	if c == nil || strings.TrimSpace(c.APIKey) == "" {
		return zero, errors.New("institutionalloan: API key required")
	}
	res, err := c.Do(ctx, r.SetNeedSign(true))
	if err != nil {
		return zero, err
	}
	return utils.ParseHttpResponse[T](res)
}

func query(path string) *binance.Request {
	return &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/" + path}
}

type Liability struct {
	AssetName string `json:"assetName"`
	Principal string `json:"principal"`
	Interest  string `json:"interest"`
}

type Wallet struct {
	AccountType    string `json:"accountType"`
	NetEquity      string `json:"netEquity"`
	MaintainMargin string `json:"maintainMargin"`
}

type AccountInfo struct {
	Email string `json:"email"`
	Wallet
}

type RiskSummary struct {
	GroupID                int64       `json:"groupId"`
	ParentEmail            string      `json:"parentEmail"`
	CreditEmail            string      `json:"creditEmail"`
	UpdateTime             int64       `json:"updateTime"`
	LTV                    string      `json:"ltv"`
	TotalNetEquity         string      `json:"totalNetEquity"`
	TotalMaintenanceMargin string      `json:"totalMaintenanceMargin"`
	TotalLiability         string      `json:"totalLiability"`
	Liabilities            []Liability `json:"liabilities"`
}

type RiskUnit struct {
	RiskSummary
	AccountInfos []AccountInfo `json:"accountInfos"`
}

type Member struct {
	Email        string `json:"email"`
	Type         string `json:"type"`
	EnableMargin bool   `json:"enableMargin"`
	EnableSpot   bool   `json:"enableSpot"`
}

type ActiveRiskUnit struct {
	GroupID    int64    `json:"groupId"`
	Members    []Member `json:"members"`
	CreateTime int64    `json:"createTime"`
}

type ClosedRiskUnit struct {
	GroupID     int64  `json:"groupId"`
	ParentEmail string `json:"parentEmail"`
	CreditEmail string `json:"creditEmail"`
	Enabled     bool   `json:"enabled"`
	CreateTime  int64  `json:"createTime"`
	CloseTime   int64  `json:"closeTime"`
}

type CollateralAccount struct {
	Email   string   `json:"email"`
	Type    string   `json:"type"`
	Wallets []Wallet `json:"wallets"`
}

type LTVDetail struct {
	RiskSummary
	LeverageTier              string              `json:"leverageTier"`
	InitialLTV                string              `json:"initialLtv"`
	MarginCallLTV             string              `json:"marginCallLtv"`
	LiquidationLTV            string              `json:"liquidationLtv"`
	LiquidationExitLTV        string              `json:"liquidationExitLtv"`
	MaxTransferOutLTV         string              `json:"maxTransferOutLtv"`
	TransferOutLTV            string              `json:"transferOutLtv"`
	ParentAccountFrozenAmount string              `json:"parentAccountFrozenAmount"`
	MaxTransferOutAmount      string              `json:"maxTransferOutAmount"`
	MaxAllowedBorrowLimit     string              `json:"maxAllowedBorrowLimit"`
	CollateralAccounts        []CollateralAccount `json:"collateralAccounts"`
}

type BorrowLimit struct {
	// Nil or empty means no matching risk unit; distinct from a numeric zero.
	MaxBorrowableAmount *string `json:"maxBorrowableAmount"`
}

// GetRiskUnit returns the credit account's own risk unit.
func GetRiskUnit(ctx context.Context, c *binance.Client) (*RiskUnit, error) {
	return get[*RiskUnit](ctx, c, query("loan-group"))
}

// ActiveRiskUnits lists risk units visible to a parent account.
func ActiveRiskUnits(ctx context.Context, c *binance.Client) ([]ActiveRiskUnit, error) {
	return get[[]ActiveRiskUnit](ctx, c, query("loan-groups/activated"))
}

// ClosedRiskUnits lists closed units for a credit account.
func ClosedRiskUnits(ctx context.Context, c *binance.Client, p Page) (*Records[ClosedRiskUnit], error) {
	r := query("loan-groups/closed")
	if err := p.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[ClosedRiskUnit]](ctx, c, r)
}

// LTVDetails returns loan-to-value thresholds. Use zero for all visible units.
func LTVDetails(ctx context.Context, c *binance.Client, groupID int64) ([]LTVDetail, error) {
	if groupID < 0 {
		return nil, errors.New("institutionalloan: negative group ID")
	}
	return get[[]LTVDetail](ctx, c, query("loan-group/ltv-details").SetOptionalParam("groupId", groupID))
}

// MaxBorrowable queries a limit without taking a loan. A parent account must
// supply groupID; a credit account may use zero to omit it.
func MaxBorrowable(ctx context.Context, c *binance.Client, assetName string, groupID int64) (*BorrowLimit, error) {
	if groupID < 0 || strings.TrimSpace(assetName) == "" {
		return nil, errors.New("institutionalloan: asset required and group ID must not be negative")
	}
	return get[*BorrowLimit](ctx, c, query("loan-group/max-borrowable").SetParam("assetName", assetName).SetOptionalParam("groupId", groupID))
}
