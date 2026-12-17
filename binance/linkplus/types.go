package linkplus

type Summary struct {
	VIPLevel         int64  `json:"vipLevel"`
	BNBHold          string `json:"bnbHold"`
	TotalGroups      int64  `json:"totalGroups"`
	GroupLimit       int64  `json:"groupLimit"`
	TotalAssets      string `json:"totalAssets"`
	SpotVolume30d    string `json:"30dSpotVol"`
	FuturesVolume30d string `json:"30dFutVol"`
}

type Group struct {
	GroupID         int64        `json:"groupId"`
	GroupName       string       `json:"groupName"`
	AccountLimit    int64        `json:"accountLimit"`
	TradeLevel      int64        `json:"tradeLevel"`
	FeeTier         int64        `json:"feeTier"`
	GroupAssets     string       `json:"groupAssets"`
	Group30dSpotVol string       `json:"group30dSpotVol"`
	Group30dFutVol  string       `json:"group30dFutVol"`
	SubAccounts     []SubAccount `json:"subAccounts"`
}

type SubAccount struct {
	AccountID           int64  `json:"accountId"`
	AccountEmail        string `json:"accountEmail"`
	AccountAsset        string `json:"accountAsset"`
	AccountDailySpotVol string `json:"accountDailySpotVol"`
	AccountDailyFutVol  string `json:"accountDailyFutVol"`
	Account30dSpotVol   string `json:"account30dSpotVol"`
	Account30dFutVol    string `json:"account30dFutVol"`
}

type TierReport struct {
	UserID          int64  `json:"userId"`
	GroupID         int64  `json:"groupId"`
	SpotMakerTier   int64  `json:"spotMakerTier"`
	SpotMakerRebate string `json:"spotMakerRebate"`
	UMMakerTier     int64  `json:"umMakerTier"`
	UMMakerRebate   string `json:"umMakerRebate"`
	UMTakerTier     int64  `json:"umTakerTier"`
	UMTakerRebate   string `json:"umTakerRebate"`
	CMMakerTier     int64  `json:"cmMakerTier"`
	CMMakerRebate   string `json:"cmMakerRebate"`
}

type PerformanceReport struct {
	UserID           int64               `json:"userId"`
	GroupID          int64               `json:"groupId"`
	GroupName        string              `json:"groupName"`
	SpotMakerProgram *PerformanceProgram `json:"spotMakerProgram"`
	UMMakerProgram   *PerformanceProgram `json:"umMakerProgram"`
	CMMakerProgram   *PerformanceProgram `json:"cmMakerProgram"`
	UMTakerProgram   *PerformanceProgram `json:"umTakerProgram"`
}

type WeeklyReport struct {
	UserID           int64          `json:"userId"`
	GroupID          int64          `json:"groupId"`
	GroupName        string         `json:"groupName"`
	SpotMakerProgram *WeeklyProgram `json:"spotMakerProgram"`
	UMMakerProgram   *WeeklyProgram `json:"umMakerProgram"`
	CMMakerProgram   *WeeklyProgram `json:"cmMakerProgram"`
	UMTakerProgram   *WeeklyProgram `json:"umTakerProgram"`
}

type PerformanceProgram struct {
	Date        int64       `json:"date"`
	DailyStats  DailyStats  `json:"dailyStats"`
	WeeklyStats WeeklyStats `json:"weeklyStats"`
}

type WeeklyProgram struct {
	WeekStart         int64       `json:"weekStart"`
	FinalRebate       string      `json:"finalRebate"`
	FinalRebateUSDT   string      `json:"finalRebateUsdt"`
	FinalUSDTDiscount string      `json:"finalUsdtDiscount"`
	FinalUSDCDiscount string      `json:"finalUsdcDiscount"`
	WeeklyStats       WeeklyStats `json:"weeklyStats"`
}

type DailyStats struct {
	MakerVol24h           string `json:"makerVol24h"`
	MakerVol24hExclBTC    string `json:"makerVol24hExclBTC"`
	MakerVol24hPct        string `json:"makerVol24hPct"`
	MakerVol24hPctExclBTC string `json:"makerVol24hPctExclBTC"`
	MakerVol24hPctUSDC    string `json:"makerVol24hPctUSDC"`
	TakerVol24hBTC        string `json:"takerVol24hBTC"`
	TakerVol24hAlt        string `json:"takerVol24hAlt"`
	TakerVol24hTotal      string `json:"takerVol24hTotal"`
	TakerVol24hPctBTC     string `json:"takerVol24hPctBTC"`
	TakerVol24hPctAlt     string `json:"takerVol24hPctAlt"`
}

type WeeklyStats struct {
	WeeklyMakerVol           string `json:"weeklyMakerVol"`
	WeeklyMakerVolExclBTC    string `json:"weeklyMakerVolExclBTC"`
	WeeklyMakerVolPct        string `json:"weeklyMakerVolPct"`
	WeeklyMakerVolPctExclBTC string `json:"weeklyMakerVolPctExclBTC"`
	WeeklyMakerVolPctUSDC    string `json:"weeklyMakerVolPctUSDC"`
	WeeklyTakerVolBTC        string `json:"weeklyTakerVolBTC"`
	WeeklyTakerVolAlt        string `json:"weeklyTakerVolAlt"`
	WeeklyTakerVolTotal      string `json:"weeklyTakerVolTotal"`
	WeeklyTakerVolPctBTC     string `json:"weeklyTakerVolPctBTC"`
	WeeklyTakerVolPctAlt     string `json:"weeklyTakerVolPctAlt"`
}
