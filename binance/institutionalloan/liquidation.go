package institutionalloan

import (
	"context"
	"errors"

	"github.com/sleep-go/coin-go/binance"
)

type LiquidationRecord struct {
	GroupID                int64               `json:"groupId"`
	StartLTV               int64               `json:"startLtv"`
	EndLTV                 int64               `json:"endLtv"`
	LiquidationStartTime   int64               `json:"liquidationStartTime"`
	LiquidationEndTime     int64               `json:"liquidationEndTime"`
	TotalNetEquity         string              `json:"totalNetEquity"`
	TotalMaintenanceMargin string              `json:"totalMaintenanceMargin"`
	TotalLiability         string              `json:"totalLiability"`
	LiquidationSnapshot    LiquidationSnapshot `json:"liquidationSnapshot"`
}

type LiquidationSnapshot struct {
	Snapshots   []MemberSnapshot `json:"snapshots"`
	Liabilities []Liability      `json:"liabilities"`
}

type MemberSnapshot struct {
	SubEmail       string `json:"subEmail"`
	MemberType     string `json:"memberType"`
	WalletType     string `json:"walletType"`
	NetEquity      string `json:"netEquity"`
	MaintainMargin string `json:"maintainMargin"`
}

type TransferRecord struct {
	LiquidationID int64      `json:"liquidationId"`
	Transfers     []Transfer `json:"liquidationTransferRecord"`
}

type Transfer struct {
	TransferTime    int64           `json:"transferTime"`
	FromUID         string          `json:"fromUid"`
	FromAccountType string          `json:"fromAccountType"`
	ToUID           string          `json:"toUid"`
	ToAccountType   string          `json:"toAccountType"`
	Status          string          `json:"status"`
	Assets          []TransferAsset `json:"assets"`
}

type TransferAsset struct {
	AssetName string `json:"assetName"`
	Amount    string `json:"amount"`
}

// ForceLiquidationRecords only queries historical liquidations. A zero groupID
// leaves the optional group filter unset.
func ForceLiquidationRecords(ctx context.Context, c *binance.Client, groupID int64, h HistoryOptions) (*Records[LiquidationRecord], error) {
	if groupID < 0 {
		return nil, errors.New("institutionalloan: negative group ID")
	}
	r := query("loan-group/force-liquidation").SetOptionalParam("groupId", groupID)
	if err := h.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[LiquidationRecord]](ctx, c, r)
}

// LiquidationTransferRecords reads past transfers and does not move any assets.
func LiquidationTransferRecords(ctx context.Context, c *binance.Client, h HistoryOptions) (*Records[TransferRecord], error) {
	r := query("loan-group/liquidation-transfer-record")
	if err := h.apply(r); err != nil {
		return nil, err
	}
	return get[*Records[TransferRecord]](ctx, c, r)
}
