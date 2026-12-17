package institutionalloan_test

import (
	"context"
	loan "github.com/sleep-go/coin-go/binance/institutionalloan"
	"testing"
)

func TestLiquidationReads(t *testing.T) {
	ctx := context.Background()
	h := loan.HistoryOptions{Page: loan.Page{Current: 3, Size: 20}, StartTime: 100, EndTime: 200}
	c := fixture(t, "/sapi/v1/margin/loan-group/force-liquidation", "current=3&endTime=200&groupId=7&size=20&startTime=100", `{"total":1,"rows":[{"groupId":7,"startLtv":1,"endLtv":0,"liquidationSnapshot":{"snapshots":[{"maintainMargin":"0E-8"}],"liabilities":[{"principal":"11667.92600000"}]}}]}`)
	result, err := loan.ForceLiquidationRecords(ctx, c, 7, h)
	if err != nil || len(result.Rows) != 1 || result.Rows[0].StartLTV != 1 {
		t.Fatalf("liquidations: %+v %v", result, err)
	}
	snapshot := result.Rows[0].LiquidationSnapshot
	if len(snapshot.Snapshots) != 1 || snapshot.Snapshots[0].MaintainMargin != "0E-8" || len(snapshot.Liabilities) != 1 || snapshot.Liabilities[0].Principal != "11667.92600000" {
		t.Fatalf("snapshot: %+v", snapshot)
	}
	c = fixture(t, "/sapi/v1/margin/loan-group/liquidation-transfer-record", "current=3&endTime=200&size=20&startTime=100", `{"total":1,"rows":[{"liquidationId":9007199254740993,"liquidationTransferRecord":[{"fromUid":"000123","assets":[{"assetName":"USDT","amount":"17750.631600"}]}]}]}`)
	transfers, err := loan.LiquidationTransferRecords(ctx, c, h)
	if err != nil || len(transfers.Rows) != 1 || transfers.Rows[0].LiquidationID != 9007199254740993 {
		t.Fatalf("transfers: %+v %v", transfers, err)
	}
	items := transfers.Rows[0].Transfers
	if len(items) != 1 || items[0].FromUID != "000123" || len(items[0].Assets) != 1 || items[0].Assets[0].Amount != "17750.631600" {
		t.Fatalf("items: %+v", items)
	}
}
