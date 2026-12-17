// This external compile fixture intentionally uses positional literals. Run:
// go test -vet=off ./binance/spot/account/testdata/legacypositional
package legacypositional_test

import "github.com/sleep-go/coin-go/binance/spot/account"

var _ = account.WsExecutionReportEvent{
	"",    // Event
	0,     // Time
	"",    // Symbol
	"",    // ClientOrderId
	"",    // Side
	"",    // Type
	"",    // TimeInForce
	"",    // Volume
	"",    // Price
	"",    // StopPrice
	0,     // TrailingDelta
	"",    // IceBergVolume
	0,     // OrderListId
	"",    // OrigCustomOrderId
	"",    // ExecutionType
	"",    // Status
	"",    // RejectReason
	0,     // Id
	"",    // LatestVolume
	"",    // FilledVolume
	"",    // LatestPrice
	"",    // FeeAsset
	"",    // FeeCost
	0,     // TransactionTime
	0,     // TradeId
	false, // IsInOrderBook
	false, // IsMaker
	0,     // CreateTime
	"",    // FilledQuoteVolume
	"",    // LatestQuoteVolume
	"",    // QuoteVolume
	0,     // TrailingTime
	0,     // StrategyId
	0,     // StrategyType
	0,     // WorkingTime
	"",    // SelfTradePreventionMode
}

var _ = account.WsListStatusEvent{
	"",  // Event
	0,   // Time
	"",  // Symbol
	0,   // OrderListId
	"",  // ContingencyType
	"",  // ListStatusType
	"",  // ListOrderStatus
	"",  // RejectReason
	"",  // ClientOrderId
	nil, // Orders
}
