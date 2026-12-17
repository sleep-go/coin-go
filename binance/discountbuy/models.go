package discountbuy

type Product struct {
	ID              string `json:"id"`
	InvestAsset     string `json:"investAsset"`
	TargetAsset     string `json:"targetAsset"`
	StrikePrice     string `json:"strikePrice"`
	KnockoutPrice   string `json:"knockoutPrice"`
	Duration        int64  `json:"duration"`
	SettleDate      int64  `json:"settleDate"`
	PurchaseDecimal int64  `json:"purchaseDecimal"`
	PurchaseEndTime int64  `json:"purchaseEndTime"`
	CanPurchase     bool   `json:"canPurchase"`
	KnockoutAPR     string `json:"knockOutApr"`
	OrderID         int64  `json:"orderId"`
	MinAmount       string `json:"minAmount"`
	MaxAmount       string `json:"maxAmount"`
	CreateTimestamp int64  `json:"createTimestamp"`
}

type Holdings struct {
	TotalAmountInBTC  string `json:"totalAmountInBTC"`
	TotalAmountInUSDT string `json:"totalAmountInUSDT"`
}

type Position struct {
	ID             string `json:"id"`
	InvestAsset    string `json:"investAsset"`
	TargetAsset    string `json:"targetAsset"`
	DepositAmount  string `json:"depositAmount"`
	StrikePrice    string `json:"strikePrice"`
	KnockoutPrice  string `json:"knockoutPrice"`
	Duration       int64  `json:"duration"`
	SettleDate     int64  `json:"settleDate"`
	PurchaseStatus string `json:"purchaseStatus"`
	KnockoutAPR    string `json:"knockoutApr"`
	OrderID        int64  `json:"orderId"`
}

type Subscription struct {
	PositionID     int64  `json:"positionId"`
	InvestAsset    string `json:"investAsset"`
	TargetAsset    string `json:"targetAsset"`
	DepositAmount  string `json:"depositAmount"`
	Duration       int64  `json:"duration"`
	StrikePrice    string `json:"strikePrice"`
	KnockoutPrice  string `json:"knockOutPrice"`
	SettleDate     int64  `json:"settleDate"`
	PurchaseStatus string `json:"purchaseStatus"`
	KnockoutAPR    string `json:"knockOutApr"`
	OrderID        int64  `json:"orderId"`
}
