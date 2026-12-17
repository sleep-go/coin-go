package margin

import "encoding/json"

// CrossAccount describes a Binance cross account.
type CrossAccount struct {
	Created                    bool           `json:"created"`
	BorrowEnabled              bool           `json:"borrowEnabled"`
	MarginLevel                string         `json:"marginLevel"`
	CollateralMarginLevel      string         `json:"collateralMarginLevel"`
	TotalAssetOfBTC            string         `json:"totalAssetOfBtc"`
	TotalLiabilityOfBTC        string         `json:"totalLiabilityOfBtc"`
	TotalNetAssetOfBTC         string         `json:"totalNetAssetOfBtc"`
	TotalCollateralValueInUSDT string         `json:"TotalCollateralValueInUSDT"`
	TradeEnabled               bool           `json:"tradeEnabled"`
	TransferInEnabled          bool           `json:"transferInEnabled"`
	TransferOutEnabled         bool           `json:"transferOutEnabled"`
	AccountType                string         `json:"accountType"`
	UserAssets                 []AccountAsset `json:"userAssets"`
}

// AccountAsset describes a Binance account asset.
type AccountAsset struct {
	Asset         string `json:"asset"`
	Borrowed      string `json:"borrowed"`
	Free          string `json:"free"`
	Interest      string `json:"interest"`
	Locked        string `json:"locked"`
	NetAsset      string `json:"netAsset"`
	BorrowEnabled bool   `json:"borrowEnabled"`
	RepayEnabled  bool   `json:"repayEnabled"`
	TotalAsset    string `json:"totalAsset"`
	NetAssetOfBTC string `json:"netAssetOfBtc"`
}

// IsolatedAccount describes a Binance isolated account.
type IsolatedAccount struct {
	Assets              []IsolatedPosition `json:"assets"`
	TotalAssetOfBTC     string             `json:"totalAssetOfBtc"`
	TotalLiabilityOfBTC string             `json:"totalLiabilityOfBtc"`
	TotalNetAssetOfBTC  string             `json:"totalNetAssetOfBtc"`
}

// IsolatedPosition describes a Binance isolated position.
type IsolatedPosition struct {
	BaseAsset         AccountAsset `json:"baseAsset"`
	QuoteAsset        AccountAsset `json:"quoteAsset"`
	Symbol            string       `json:"symbol"`
	IsolatedCreated   bool         `json:"isolatedCreated"`
	Enabled           bool         `json:"enabled"`
	MarginLevel       string       `json:"marginLevel"`
	MarginLevelStatus string       `json:"marginLevelStatus"`
	MarginRatio       string       `json:"marginRatio"`
	IndexPrice        string       `json:"indexPrice"`
	LiquidatePrice    string       `json:"liquidatePrice"`
	LiquidateRate     string       `json:"liquidateRate"`
	TradeEnabled      bool         `json:"tradeEnabled"`
}

// IsolatedLimit describes a Binance isolated limit.
type IsolatedLimit struct {
	EnabledAccount int64 `json:"enabledAccount"`
	MaxAccount     int64 `json:"maxAccount"`
}

// BNBBurn describes a Binance BNB burn setting.
type BNBBurn struct {
	SpotBNBBurn     bool `json:"spotBNBBurn"`
	InterestBNBBurn bool `json:"interestBNBBurn"`
}

// TradeCoefficients describes a Binance trade coefficients.
type TradeCoefficients struct {
	NormalBar           string `json:"normalBar"`
	MarginCallBar       string `json:"marginCallBar"`
	ForceLiquidationBar string `json:"forceLiquidationBar"`
}

// CrossFee describes a Binance cross fee.
type CrossFee struct {
	VIPLevel        int64    `json:"vipLevel"`
	Coin            string   `json:"coin"`
	TransferIn      bool     `json:"transferIn"`
	Borrowable      bool     `json:"borrowable"`
	DailyInterest   string   `json:"dailyInterest"`
	YearlyInterest  string   `json:"yearlyInterest"`
	BorrowLimit     string   `json:"borrowLimit"`
	MarginablePairs []string `json:"marginablePairs"`
}

// IsolatedFee describes a Binance isolated fee.
type IsolatedFee struct {
	VIPLevel int64              `json:"vipLevel"`
	Symbol   string             `json:"symbol"`
	Leverage string             `json:"leverage"`
	Data     []IsolatedFeeAsset `json:"data"`
}

// IsolatedFeeAsset describes a Binance isolated fee asset.
type IsolatedFeeAsset struct {
	Coin          string `json:"coin"`
	DailyInterest string `json:"dailyInterest"`
	BorrowLimit   string `json:"borrowLimit"`
}

// CapitalFlow describes a Binance capital flow.
type CapitalFlow struct {
	ID        int64  `json:"id"`
	TranID    int64  `json:"tranId"`
	Timestamp int64  `json:"timestamp"`
	Asset     string `json:"asset"`
	Symbol    string `json:"symbol"`
	Type      string `json:"type"`
	Amount    string `json:"amount"`
	Note      string `json:"note"`
}

// CapitalFlowPage describes a Binance capital flow page.
type CapitalFlowPage struct {
	Rows       []CapitalFlow `json:"rows"`
	NextFromID *int64        `json:"nextFromId"`
}

// Pair describes a Binance pair.
type Pair struct {
	Base          string `json:"base"`
	ID            int64  `json:"id"`
	IsBuyAllowed  bool   `json:"isBuyAllowed"`
	IsMarginTrade bool   `json:"isMarginTrade"`
	IsSellAllowed bool   `json:"isSellAllowed"`
	Quote         string `json:"quote"`
	Symbol        string `json:"symbol"`
	DelistTime    int64  `json:"delistTime"`
}

// Asset describes a Binance asset.
type Asset struct {
	AssetFullName  string `json:"assetFullName"`
	AssetName      string `json:"assetName"`
	IsBorrowable   bool   `json:"isBorrowable"`
	IsMortgageable bool   `json:"isMortgageable"`
	UserMinBorrow  string `json:"userMinBorrow"`
	UserMinRepay   string `json:"userMinRepay"`
	DelistTime     int64  `json:"delistTime"`
}

// PriceIndex describes a Binance price index.
type PriceIndex struct {
	CalcTime int64  `json:"calcTime"`
	Price    string `json:"price"`
	Symbol   string `json:"symbol"`
}

// Schedule describes a Binance schedule.
type Schedule struct {
	ListTime              int64    `json:"listTime"`
	DelistTime            int64    `json:"delistTime"`
	CrossMarginAssets     []string `json:"crossMarginAssets"`
	IsolatedMarginSymbols []string `json:"isolatedMarginSymbols"`
}

// CollateralRatio describes a Binance collateral ratio.
type CollateralRatio struct {
	AssetNames  []string     `json:"assetNames"`
	Collaterals []Collateral `json:"collaterals"`
}

// Collateral describes a Binance collateral.
type Collateral struct {
	MinUSDValue  string `json:"minUsdValue"`
	MaxUSDValue  string `json:"maxUsdValue"`
	DiscountRate string `json:"discountRate"`
}

// LimitPricePairs describes a Binance limit price pairs.
type LimitPricePairs struct {
	CrossMarginSymbols []string `json:"crossMarginSymbols"`
}

// LiquidationRatio describes a Binance liquidation ratio.
type LiquidationRatio struct {
	Asset                     string `json:"asset"`
	RiskBasedLiquidationRatio string `json:"riskBasedLiquidationRatio"`
}

// RestrictedAssets describes a Binance restricted assets.
type RestrictedAssets struct {
	OpenLongRestrictedAsset    []string `json:"openLongRestrictedAsset"`
	MaxCollateralExceededAsset []string `json:"maxCollateralExceededAsset"`
}

// IsolatedTier describes a Binance isolated tier.
type IsolatedTier struct {
	Symbol                  string `json:"symbol"`
	Tier                    int64  `json:"tier"`
	EffectiveMultiple       string `json:"effectiveMultiple"`
	InitialRiskRatio        string `json:"initialRiskRatio"`
	LiquidationRiskRatio    string `json:"liquidationRiskRatio"`
	BaseAssetMaxBorrowable  string `json:"baseAssetMaxBorrowable"`
	QuoteAssetMaxBorrowable string `json:"quoteAssetMaxBorrowable"`
}

// LeverageBracket describes a Binance leverage bracket.
type LeverageBracket struct {
	AssetNames []string  `json:"assetNames"`
	Rank       int64     `json:"rank"`
	Brackets   []Bracket `json:"brackets"`
}

// Bracket describes a Binance bracket.
type Bracket struct {
	Leverage              int64       `json:"leverage"`
	MaxDebt               json.Number `json:"maxDebt"`
	MaintenanceMarginRate json.Number `json:"maintenanceMarginRate"`
	InitialMarginRate     json.Number `json:"initialMarginRate"`
	FastNum               json.Number `json:"fastNum"`
}

// Inventory describes a Binance inventory.
type Inventory struct {
	Assets     map[string]string `json:"assets"`
	UpdateTime int64             `json:"updateTime"`
}
