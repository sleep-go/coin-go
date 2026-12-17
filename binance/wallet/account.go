package wallet

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/sleep-go/coin-go/binance"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// GetAccountStatus returns Binance's current status for the account.
func GetAccountStatus(ctx context.Context, c *binance.Client) (*AccountStatus, error) {
	return signed[*AccountStatus](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/account/status"})
}

// GetAPITradingStatus reports API lock and trading thresholds for the account.
func GetAPITradingStatus(ctx context.Context, c *binance.Client) (*APITradingStatus, error) {
	return signed[*APITradingStatus](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/account/apiTradingStatus"})
}

// GetAPIKeyPermissions returns permissions of the requesting key, not its secret.
func GetAPIKeyPermissions(ctx context.Context, c *binance.Client) (*APIKeyPermissions, error) {
	return signed[*APIKeyPermissions](ctx, c, &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/account/apiRestrictions"})
}

// SnapshotType selects the wallet whose daily balances are requested.
type SnapshotType string

const (
	SnapshotSpot    SnapshotType = "SPOT"
	SnapshotMargin  SnapshotType = "MARGIN"
	SnapshotFutures SnapshotType = "FUTURES"
)

// SnapshotFilter selects a range of up to 30 days within the past month.
// Binance defaults to seven days. Limit, when set, must be between 7 and 30.
type SnapshotFilter struct {
	Type                      SnapshotType
	StartTime, EndTime, Limit int64
}

// GetAccountSnapshots returns the daily records for one supported wallet.
func GetAccountSnapshots(ctx context.Context, c *binance.Client, f SnapshotFilter) (*AccountSnapshots, error) {
	switch f.Type {
	case SnapshotSpot, SnapshotMargin, SnapshotFutures:
	default:
		return nil, fmt.Errorf("binance wallet: snapshot type must be SPOT, MARGIN, or FUTURES")
	}
	if f.Limit != 0 && (f.Limit < 7 || f.Limit > 30) {
		return nil, fmt.Errorf("binance wallet: snapshot limit must be 7 through 30")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/accountSnapshot"}
	req.SetParam("type", f.Type).SetOptionalParam("startTime", f.StartTime).SetOptionalParam("endTime", f.EndTime).SetOptionalParam("limit", f.Limit)
	out, err := signed[*AccountSnapshots](ctx, c, req)
	if err != nil {
		return nil, err
	}
	// Unlike most SAPI calls, the HTTP success payload includes its own code.
	if out.Code != http.StatusOK {
		return nil, apierrors.New(int(out.Code), out.Message, "account snapshot")
	}
	return out, nil
}

// SetFastWithdrawal explicitly enables or disables the fast-withdraw switch.
// With the switch on, internal transfers to Binance accounts bypass the
// blockchain. The requesting key needs trade permissions.
func SetFastWithdrawal(ctx context.Context, c *binance.Client, enabled bool) error {
	path := "/sapi/v1/account/disableFastWithdrawSwitch"
	if enabled {
		path = "/sapi/v1/account/enableFastWithdrawSwitch"
	}
	req := &binance.Request{Method: http.MethodPost, Path: path}
	resp, err := sendSigned(ctx, c, req)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, err = utils.ParseHttpResponse[struct{}](resp)
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// AccountStatus describes a Binance account status.
type AccountStatus struct {
	Data string `json:"data"`
}

// APITradingStatus describes a Binance apitrading status.
type APITradingStatus struct {
	Data TradingStatus `json:"data"`
}

// TradingStatus describes a Binance trading status.
type TradingStatus struct {
	IsLocked           bool              `json:"isLocked"`
	PlannedRecoverTime int64             `json:"plannedRecoverTime"`
	TriggerCondition   TradingThresholds `json:"triggerCondition"`
	UpdateTime         int64             `json:"updateTime"`
}

// TradingThresholds describes a Binance trading thresholds.
type TradingThresholds struct {
	GCR  int64 `json:"GCR"`
	IFER int64 `json:"IFER"`
	UFR  int64 `json:"UFR"`
}

// APIKeyPermissions describes a Binance apikey permissions.
type APIKeyPermissions struct {
	IPRestrict                   bool  `json:"ipRestrict"`
	CreateTime                   int64 `json:"createTime"`
	EnableReading                bool  `json:"enableReading"`
	EnableWithdrawals            bool  `json:"enableWithdrawals"`
	EnableInternalTransfer       bool  `json:"enableInternalTransfer"`
	EnableMargin                 bool  `json:"enableMargin"`
	EnableFutures                bool  `json:"enableFutures"`
	PermitsUniversalTransfer     bool  `json:"permitsUniversalTransfer"`
	EnableVanillaOptions         bool  `json:"enableVanillaOptions"`
	EnableFixAPITrade            bool  `json:"enableFixApiTrade"`
	EnableFixReadOnly            bool  `json:"enableFixReadOnly"`
	EnableSpotAndMarginTrading   bool  `json:"enableSpotAndMarginTrading"`
	EnablePortfolioMarginTrading bool  `json:"enablePortfolioMarginTrading"`
}

// AccountSnapshots describes a Binance account snapshots.
type AccountSnapshots struct {
	Code      int32           `json:"code"`
	Message   string          `json:"msg"`
	Snapshots []DailySnapshot `json:"snapshotVos"`
}

// DailySnapshot describes a Binance daily snapshot.
type DailySnapshot struct {
	Data       SnapshotData `json:"data"`
	Type       string       `json:"type"`
	UpdateTime int64        `json:"updateTime"`
}

// SnapshotData describes a Binance snapshot data.
type SnapshotData struct {
	Balances            []SnapshotBalance         `json:"balances"`
	TotalAssetOfBTC     string                    `json:"totalAssetOfBtc"`
	MarginLevel         string                    `json:"marginLevel"`
	TotalLiabilityOfBTC string                    `json:"totalLiabilityOfBtc"`
	TotalNetAssetOfBTC  string                    `json:"totalNetAssetOfBtc"`
	UserAssets          []SnapshotMarginAsset     `json:"userAssets"`
	Assets              []SnapshotFuturesAsset    `json:"assets"`
	Positions           []SnapshotFuturesPosition `json:"position"`
}

// SnapshotBalance describes a Binance snapshot balance.
type SnapshotBalance struct {
	Asset  string `json:"asset"`
	Free   string `json:"free"`
	Locked string `json:"locked"`
}

// SnapshotMarginAsset describes a Binance snapshot margin asset.
type SnapshotMarginAsset struct {
	Asset    string `json:"asset"`
	Borrowed string `json:"borrowed"`
	Free     string `json:"free"`
	Interest string `json:"interest"`
	Locked   string `json:"locked"`
	NetAsset string `json:"netAsset"`
}

// SnapshotFuturesAsset describes a Binance snapshot futures asset.
type SnapshotFuturesAsset struct {
	Asset         string `json:"asset"`
	MarginBalance string `json:"marginBalance"`
	WalletBalance string `json:"walletBalance"`
}

// SnapshotFuturesPosition describes a Binance snapshot futures position.
type SnapshotFuturesPosition struct {
	EntryPrice       string `json:"entryPrice"`
	MarkPrice        string `json:"markPrice"`
	PositionAmount   string `json:"positionAmt"`
	Symbol           string `json:"symbol"`
	UnrealizedProfit string `json:"unRealizedProfit"`
}
