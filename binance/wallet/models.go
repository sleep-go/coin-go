package wallet

// AccountInfo describes a Binance account info.
type AccountInfo struct {
	VIPLevel                       int64 `json:"vipLevel"`
	IsMarginEnabled                bool  `json:"isMarginEnabled"`
	IsFutureEnabled                bool  `json:"isFutureEnabled"`
	IsOptionsEnabled               bool  `json:"isOptionsEnabled"`
	IsPortfolioMarginRetailEnabled bool  `json:"isPortfolioMarginRetailEnabled"`
}

// Asset describes a Binance asset.
type Asset struct {
	Asset        string `json:"asset"`
	AssetName    string `json:"assetName"`
	Free         string `json:"free"`
	Locked       string `json:"locked"`
	Freeze       string `json:"freeze"`
	Withdrawing  string `json:"withdrawing"`
	IPOAble      string `json:"ipoable"`
	BTCValuation string `json:"btcValuation"`
}

// Balance describes a Binance balance.
type Balance struct {
	Activate      bool    `json:"activate"`
	Balance       string  `json:"balance"`
	WalletName    string  `json:"walletName"`
	AssetBalances []Asset `json:"assetBalances"`
}

// TradeFee describes a Binance trade fee.
type TradeFee struct {
	Symbol          string `json:"symbol"`
	MakerCommission string `json:"makerCommission"`
	TakerCommission string `json:"takerCommission"`
}

// Coin describes a Binance coin.
type Coin struct {
	Coin              string    `json:"coin"`
	DepositAllEnable  bool      `json:"depositAllEnable"`
	WithdrawAllEnable bool      `json:"withdrawAllEnable"`
	Name              string    `json:"name"`
	Free              string    `json:"free"`
	Locked            string    `json:"locked"`
	Freeze            string    `json:"freeze"`
	Withdrawing       string    `json:"withdrawing"`
	IPOing            string    `json:"ipoing"`
	IPOAble           string    `json:"ipoable"`
	Storage           string    `json:"storage"`
	IsLegalMoney      bool      `json:"isLegalMoney"`
	Trading           bool      `json:"trading"`
	NetworkList       []Network `json:"networkList"`
}

// Network describes a Binance network.
type Network struct {
	Network                 string `json:"network"`
	Coin                    string `json:"coin"`
	WithdrawIntegerMultiple string `json:"withdrawIntegerMultiple"`
	IsDefault               bool   `json:"isDefault"`
	DepositEnable           bool   `json:"depositEnable"`
	WithdrawEnable          bool   `json:"withdrawEnable"`
	DepositDesc             string `json:"depositDesc"`
	WithdrawDesc            string `json:"withdrawDesc"`
	SpecialTips             string `json:"specialTips"`
	SpecialWithdrawTips     string `json:"specialWithdrawTips"`
	Name                    string `json:"name"`
	ResetAddressStatus      bool   `json:"resetAddressStatus"`
	AddressRegex            string `json:"addressRegex"`
	MemoRegex               string `json:"memoRegex"`
	WithdrawFee             string `json:"withdrawFee"`
	WithdrawMin             string `json:"withdrawMin"`
	WithdrawMax             string `json:"withdrawMax"`
	WithdrawInternalMin     string `json:"withdrawInternalMin"`
	DepositDust             string `json:"depositDust"`
	MinConfirm              int64  `json:"minConfirm"`
	UnlockConfirm           int64  `json:"unLockConfirm"`
	SameAddress             bool   `json:"sameAddress"`
	WithdrawTag             bool   `json:"withdrawTag"`
	EstimatedArrivalTime    int64  `json:"estimatedArrivalTime"`
	Busy                    bool   `json:"busy"`
	ContractAddressURL      string `json:"contractAddressUrl"`
	ContractAddress         string `json:"contractAddress"`
	Denomination            int64  `json:"denomination"`
}

// DepositAddress describes a Binance deposit address.
type DepositAddress struct {
	Address string `json:"address"`
	Coin    string `json:"coin"`
	Tag     string `json:"tag"`
	URL     string `json:"url"`
}

// Deposit describes a Binance deposit.
type Deposit struct {
	ID               string `json:"id"`
	Amount           string `json:"amount"`
	Coin             string `json:"coin"`
	Network          string `json:"network"`
	Status           int64  `json:"status"`
	Address          string `json:"address"`
	AddressTag       string `json:"addressTag"`
	TxID             string `json:"txId"`
	InsertTime       int64  `json:"insertTime"`
	CompleteTime     int64  `json:"completeTime"`
	TransferType     int64  `json:"transferType"`
	ConfirmTimes     string `json:"confirmTimes"`
	UnlockConfirm    int64  `json:"unlockConfirm"`
	WalletType       int64  `json:"walletType"`
	TravelRuleStatus int64  `json:"travelRuleStatus"`
	SourceAddress    string `json:"sourceAddress"`
}

// Withdrawal describes a Binance withdrawal.
type Withdrawal struct {
	ID              string `json:"id"`
	Amount          string `json:"amount"`
	TransactionFee  string `json:"transactionFee"`
	Coin            string `json:"coin"`
	Status          int64  `json:"status"`
	Address         string `json:"address"`
	TxID            string `json:"txId"`
	ApplyTime       string `json:"applyTime"`
	Network         string `json:"network"`
	TransferType    int64  `json:"transferType"`
	WithdrawOrderID string `json:"withdrawOrderId"`
	Info            string `json:"info"`
	ConfirmNo       int64  `json:"confirmNo"`
	WalletType      int64  `json:"walletType"`
	TxKey           string `json:"txKey"`
	CompleteTime    string `json:"completeTime"`
}

// WithdrawalQuota describes a Binance withdrawal quota.
type WithdrawalQuota struct {
	WDQuota     string `json:"wdQuota"`
	UsedWDQuota string `json:"usedWdQuota"`
}
