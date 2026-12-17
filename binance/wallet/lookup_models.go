package wallet

import "encoding/json"

// ListedDepositAddress describes a Binance listed deposit address.
type ListedDepositAddress struct {
	Coin      string `json:"coin"`
	Address   string `json:"address"`
	Tag       string `json:"tag"`
	IsDefault int64  `json:"isDefault"`
}

// WithdrawalAddress describes a Binance withdrawal address.
type WithdrawalAddress struct {
	Address     string `json:"address"`
	AddressTag  string `json:"addressTag"`
	Coin        string `json:"coin"`
	Name        string `json:"name"`
	Network     string `json:"network"`
	Origin      string `json:"origin"`
	OriginType  string `json:"originType"`
	WhiteStatus bool   `json:"whiteStatus"`
}

// AssetDetail describes a Binance asset detail.
type AssetDetail struct {
	MinWithdrawAmount string      `json:"minWithdrawAmount"`
	DepositStatus     bool        `json:"depositStatus"`
	WithdrawFee       json.Number `json:"withdrawFee"`
	WithdrawStatus    bool        `json:"withdrawStatus"`
	DepositTip        string      `json:"depositTip"`
}

// DividendHistory describes a Binance dividend history.
type DividendHistory struct {
	Rows  []Dividend `json:"rows"`
	Total int64      `json:"total"`
}

// Dividend describes a Binance dividend.
type Dividend struct {
	ID        int64  `json:"id"`
	Amount    string `json:"amount"`
	Asset     string `json:"asset"`
	DivTime   int64  `json:"divTime"`
	EnInfo    string `json:"enInfo"`
	TranID    int64  `json:"tranId"`
	Direction int64  `json:"direction"`
}

// TransferHistory describes a Binance transfer history.
type TransferHistory struct {
	Total int64      `json:"total"`
	Rows  []Transfer `json:"rows"`
}

// Transfer describes a Binance transfer.
type Transfer struct {
	Asset     string `json:"asset"`
	Amount    string `json:"amount"`
	Type      string `json:"type"`
	Status    string `json:"status"`
	TranID    int64  `json:"tranId"`
	Timestamp int64  `json:"timestamp"`
}

// DustHistory describes a Binance dust history.
type DustHistory struct {
	Total              int64            `json:"total"`
	UserAssetDribblets []DustConversion `json:"userAssetDribblets"`
}

// DustConversion describes a Binance dust conversion.
type DustConversion struct {
	OperateTime              int64                  `json:"operateTime"`
	TotalTransferredAmount   string                 `json:"totalTransferedAmount"`
	TotalServiceChargeAmount string                 `json:"totalServiceChargeAmount"`
	TransID                  int64                  `json:"transId"`
	UserAssetDribbletDetails []DustConversionDetail `json:"userAssetDribbletDetails"`
}

// DustConversionDetail describes a Binance dust conversion detail.
type DustConversionDetail struct {
	TransID             int64  `json:"transId"`
	ServiceChargeAmount string `json:"serviceChargeAmount"`
	Amount              string `json:"amount"`
	OperateTime         int64  `json:"operateTime"`
	TransferredAmount   string `json:"transferedAmount"`
	FromAsset           string `json:"fromAsset"`
	TargetAsset         string `json:"targetAsset"`
}

// DustQuote describes a Binance dust quote.
type DustQuote struct {
	DribbletPercentage             string            `json:"dribbletPercentage"`
	TotalTransferQuotaAssetAmount  string            `json:"totalTransferQuotaAssetAmount"`
	TotalTransferTargetAssetAmount string            `json:"totalTransferTargetAssetAmount"`
	DribbletBase                   string            `json:"dribbletBase"`
	Details                        []DustQuoteDetail `json:"details"`
}

// DustQuoteDetail describes a Binance dust quote detail.
type DustQuoteDetail struct {
	Asset                    string `json:"asset"`
	AssetFullName            string `json:"assetFullName"`
	AmountFree               string `json:"amountFree"`
	Exchange                 string `json:"exchange"`
	ToQuotaAssetAmount       string `json:"toQuotaAssetAmount"`
	ToTargetAssetAmount      string `json:"toTargetAssetAmount"`
	ToTargetAssetOffExchange string `json:"toTargetAssetOffExchange"`
}

// MiningPaymentHistory describes a Binance mining payment history.
type MiningPaymentHistory struct {
	Total int64           `json:"total"`
	Rows  []MiningPayment `json:"rows"`
}

// MiningPayment describes a Binance mining payment.
type MiningPayment struct {
	CreateTime int64  `json:"createTime"`
	TranID     int64  `json:"tranId"`
	Type       int64  `json:"type"`
	Asset      string `json:"asset"`
	Amount     string `json:"amount"`
	Status     string `json:"status"`
}

// DelegationHistory describes a Binance delegation history.
type DelegationHistory struct {
	Total int64        `json:"total"`
	Rows  []Delegation `json:"rows"`
}

// Delegation describes a Binance delegation.
type Delegation struct {
	ClientTranID string `json:"clientTranId"`
	TransferType string `json:"transferType"`
	Asset        string `json:"asset"`
	Amount       string `json:"amount"`
	Time         int64  `json:"time"`
}
