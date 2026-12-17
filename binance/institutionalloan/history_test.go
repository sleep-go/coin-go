package institutionalloan_test

import (
	"context"
	"github.com/sleep-go/coin-go/binance"
	loan "github.com/sleep-go/coin-go/binance/institutionalloan"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHistoryReads(t *testing.T) {
	ctx := context.Background()
	o := loan.HistoryOptions{Page: loan.Page{Current: 2, Size: 50}, StartTime: 100, EndTime: 200}
	h := loan.AssetHistoryOptions{HistoryOptions: o, GroupID: 7, Asset: "USDT"}
	c := fixture(t, "/sapi/v1/margin/loan-group/borrow-repay", "asset=USDT&current=2&endTime=200&groupId=7&size=50&startTime=100&type=REPAY", `{"total":5,"rows":[{"tranId":9007199254740993,"amount":9007199254740993.1000,"principal":100,"interest":0.01,"type":"REPAY","timestamp":123}]}`)
	payments, err := loan.BorrowRepayRecords(ctx, c, loan.Repay, h)
	if err != nil || payments.Total != 5 || len(payments.Rows) != 1 || payments.Rows[0].TranID != 9007199254740993 || payments.Rows[0].Amount.String() != "9007199254740993.1000" {
		t.Fatalf("repay: %+v %v", payments, err)
	}
	c = fixture(t, "/sapi/v1/margin/loan-group/borrow-repay", "type=BORROW", `{"total":0,"rows":[]}`)
	if _, err := loan.BorrowRepayRecords(ctx, c, loan.Borrow, loan.AssetHistoryOptions{}); err != nil {
		t.Fatal(err)
	}
	c = fixture(t, "/sapi/v1/margin/loan-group/interest-history", "asset=USDT&current=2&endTime=200&groupId=7&size=50&startTime=100", `{"total":1,"rows":[{"groupId":7,"interestRate":0.0000083300,"interest":7.09447643,"interestTimestamp":1746442800000}]}`)
	history, err := loan.InterestHistory(ctx, c, h)
	if err != nil || len(history.Rows) != 1 || history.Rows[0].InterestRate.String() != "0.0000083300" || history.Rows[0].InterestTimestamp != 1746442800000 {
		t.Fatalf("interest: %+v %v", history, err)
	}
	c = fixture(t, "/sapi/v1/margin/loan-group/interest-rebate-balance", "", `{"asset":"USDT","balance":"91.64958606","totalGranted":"150.00000000","totalConsumed":"58.35041394"}`)
	rebate, err := loan.InterestRebateBalance(ctx, c)
	if err != nil || rebate.TotalGranted != "150.00000000" || rebate.Balance != "91.64958606" {
		t.Fatalf("balance: %+v %v", rebate, err)
	}
	add := loan.RebateAdd
	c = fixture(t, "/sapi/v1/margin/loan-group/interest-rebate-balance/records", "current=2&endTime=200&size=50&startTime=100&type=0", `{"total":1,"rows":[{"type":"ADD","groupId":10005,"delta":"5000.00000000","exchangeRate":"0.00001000"}]}`)
	records, err := loan.InterestRebateRecords(ctx, c, &add, o)
	if err != nil || len(records.Rows) != 1 || records.Rows[0].Type != "ADD" || records.Rows[0].Delta != "5000.00000000" {
		t.Fatalf("records: %+v %v", records, err)
	}
	c = fixture(t, "/sapi/v1/margin/loan-group/interest-rebate-balance/records", "", `{"total":0,"rows":[]}`)
	if _, err := loan.InterestRebateRecords(ctx, c, nil, loan.HistoryOptions{}); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidHistoryFilters(t *testing.T) {
	ctx := context.Background()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected request") }))
	defer s.Close()
	c := binance.NewClient("fixture-key", "fixture-secret", s.URL)
	if _, err := loan.BorrowRepayRecords(ctx, c, "INVALID", loan.AssetHistoryOptions{}); err == nil {
		t.Error("invalid type")
	}
	if _, err := loan.InterestHistory(ctx, c, loan.AssetHistoryOptions{HistoryOptions: loan.HistoryOptions{StartTime: 2, EndTime: 1}}); err == nil {
		t.Error("inverted range")
	}
	invalid := loan.RebateType(3)
	if _, err := loan.InterestRebateRecords(ctx, c, &invalid, loan.HistoryOptions{}); err == nil {
		t.Error("invalid rebate type")
	}
}
