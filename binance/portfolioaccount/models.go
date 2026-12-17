package portfolioaccount

type InvestorInfo struct {
	InvestorID         int64  `json:"investorId"`
	InvestorAllocation string `json:"investorAllocation"`
}

type SubAccountInfo struct {
	SubAccountID      int64  `json:"subAccountId"`
	SubAccountBalance string `json:"subAccountBalance"`
}

type TradingTeamPortfolio struct {
	PortfolioID         string           `json:"portfolioId"`
	PortfolioAccountID  int64            `json:"portfolioAccountId"`
	PortfolioName       string           `json:"portfolioName"`
	PortfolioCurrency   string           `json:"portfolioCurrency"`
	TotalAllocation     string           `json:"totalAllocation"`
	EstNAVPerAllocation string           `json:"estNavPerAllocation"`
	InvestorInfos       []InvestorInfo   `json:"investorInfos"`
	SubAccountInfos     []SubAccountInfo `json:"subAccountInfos"`
}

type TradingTeamNAV struct {
	Date             string `json:"date"`
	NAV              string `json:"nav"`
	Allocation       string `json:"allocation"`
	NAVPerAllocation string `json:"navPerAllocation"`
}

type TradingTeamNAVHistory struct {
	PortfolioID        string           `json:"portfolioId"`
	PortfolioAccountID int64            `json:"portfolioAccountId"`
	PortfolioName      string           `json:"portfolioName"`
	PortfolioNAVs      []TradingTeamNAV `json:"portfolioNavs"`
}

type InvestorSubscription struct {
	Date            int64   `json:"date"`
	SubscriptionAmt string  `json:"subscriptionAmt"`
	Status          string  `json:"status"`
	Result          *string `json:"result"`
}

type InvestorRedemption struct {
	Date                 int64   `json:"date"`
	RedemptionAllocation string  `json:"redemptionAllocation"`
	RedemptionAmt        string  `json:"redemptionAmt"`
	Status               string  `json:"status"`
	Result               *string `json:"result"`
}

type TradingTeamInvestorHistory struct {
	PortfolioID           string                 `json:"portfolioId"`
	PortfolioAccountID    int64                  `json:"portfolioAccountId"`
	PortfolioName         string                 `json:"portfolioName"`
	InvestorSubscriptions []InvestorSubscription `json:"investorSubscriptions"`
	InvestorRedemptions   []InvestorRedemption   `json:"investorRedemptions"`
}

type CalendarRedemption struct {
	PortfolioID      string `json:"portfolioId"`
	PortfolioName    string `json:"portfolioName"`
	Currency         string `json:"currency"`
	Allocations      string `json:"allocations"`
	NAVPerAllocation string `json:"navPerAllocation"`
	EstimatedAmount  string `json:"estimatedAmount"`
}

type CalendarCurrencyTotal struct {
	Currency    string `json:"currency"`
	TotalAmount string `json:"totalAmount"`
}

type RedemptionDay struct {
	Date           string                  `json:"date"`
	Redemptions    []CalendarRedemption    `json:"redemptions"`
	CurrencyTotals []CalendarCurrencyTotal `json:"currencyTotals"`
}

type RedemptionCalendar struct {
	Items []RedemptionDay `json:"items"`
}

type APISharingState struct {
	PortfolioAccountID string `json:"portfolioAccountId"`
	APISharingEnabled  bool   `json:"apiSharingEnabled"`
	UpdatedAt          string `json:"updatedAt"`
}

type InvestorNAV struct {
	Date             string `json:"date"`
	NAVPerAllocation string `json:"navPerAllocation"`
}

type InvestorNAVHistory struct {
	PortfolioID   string        `json:"portfolioId"`
	PortfolioName string        `json:"portfolioName"`
	PortfolioNAVs []InvestorNAV `json:"portfolioNavs"`
}

type InvestorHistoryRecord struct {
	Type     string `json:"type"`
	Date     string `json:"date"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
}

type InvestorHistory struct {
	PortfolioID    string                  `json:"portfolioId"`
	PortfolioName  string                  `json:"portfolioName"`
	HistoryRecords []InvestorHistoryRecord `json:"historyRecords"`
}

type InvestorAssetValue struct {
	PortfolioID      string `json:"portfolioId"`
	PortfolioName    string `json:"portfolioName"`
	Timestamp        string `json:"timestamp"`
	NAVPerAllocation string `json:"navPerAllocation"`
	InvestorShares   string `json:"investorShares"`
	InvestorNAV      string `json:"investorNav"`
}
