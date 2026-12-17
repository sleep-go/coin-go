package vipservice

import "encoding/json"

type IPWhitelist struct {
	Endpoint             string           `json:"endpoint"`
	TotalConnectionQuota int64            `json:"totalConnectionQuota"`
	ConnectionCount      int64            `json:"connectionCount"`
	IPLimit              int64            `json:"ipLimit"`
	AddIPCount           int64            `json:"addIpCount"`
	IPConnections        map[string]int64 `json:"ipConnections"`
}

type ComplianceNotice struct {
	ErrorCode *int64  `json:"errorCode"`
	ErrorMsg  *string `json:"errorMsg"`
}

type IPRateLimit struct {
	IPAddress string `json:"ipAddress"`
	Limit     int64  `json:"limit"`
}

type OrderRateLimit struct {
	UserID    int64  `json:"userId"`
	UserEmail string `json:"userEmail"`
	Limit     int64  `json:"limit"`
}

type LiquidityProgramOverview struct {
	UserID            int64  `json:"userId"`
	SpotMakerTier     int64  `json:"spotMakerTier"`
	SpotMakerRebate   string `json:"spotMakerRebate"`
	UMMakerTier       int64  `json:"umMakerTier"`
	UMMakerRebate     string `json:"umMakerRebate"`
	UMTakerTier       int64  `json:"umTakerTier"`
	UMTakerRebate     string `json:"umTakerRebate"`
	CMMakerTier       int64  `json:"cmMakerTier"`
	CMMakerRebate     string `json:"cmMakerRebate"`
	OptionMakerTier   int64  `json:"optionMakerTier"`
	OptionMakerRebate string `json:"optionMakerRebate"`
	OptionTakerTier   int64  `json:"optionTakerTier"`
	OptionTakerRebate string `json:"optionTakerRebate"`
	FiatMakerTier     int64  `json:"fiatMakerTier"`
	FiatMakerRebate   string `json:"fiatMakerRebate"`
}

type PerformanceSpotMakerDailyStats struct {
	MakerVol24h    string `json:"makerVol24h"`
	MakerVol24hPCT string `json:"makerVol24hPct"`
}

type PerformanceSpotMakerWeeklyStats struct {
	WeeklyMakerVol    string `json:"weeklyMakerVol"`
	WeeklyMakerVolPCT string `json:"weeklyMakerVolPct"`
}

type PerformanceSpotMaker struct {
	Date        int64                            `json:"date"`
	DailyStats  *PerformanceSpotMakerDailyStats  `json:"dailyStats"`
	WeeklyStats *PerformanceSpotMakerWeeklyStats `json:"weeklyStats"`
}

type PerformanceUMMakerDailyStats struct {
	MakerVol24h           string `json:"makerVol24h"`
	MakerVol24hExclBTC    string `json:"makerVol24hExclBTC"`
	MakerVol24hPCT        string `json:"makerVol24hPct"`
	MakerVol24hPCTExclBTC string `json:"makerVol24hPctExclBTC"`
	MakerVol24hPCTUSDC    string `json:"makerVol24hPctUSDC"`
}

type PerformanceUMMakerWeeklyStats struct {
	WeeklyMakerVol           string `json:"weeklyMakerVol"`
	WeeklyMakerVolExclBTC    string `json:"weeklyMakerVolExclBTC"`
	WeeklyMakerVolPCT        string `json:"weeklyMakerVolPct"`
	WeeklyMakerVolPCTExclBTC string `json:"weeklyMakerVolPctExclBTC"`
	WeeklyMakerVolPCTUSDC    string `json:"weeklyMakerVolPctUSDC"`
}

type PerformanceUMMaker struct {
	Date        int64                          `json:"date"`
	DailyStats  *PerformanceUMMakerDailyStats  `json:"dailyStats"`
	WeeklyStats *PerformanceUMMakerWeeklyStats `json:"weeklyStats"`
}

type PerformanceCMMakerDailyStats struct {
	MakerVol24h           string `json:"makerVol24h"`
	MakerVol24hExclBTC    string `json:"makerVol24hExclBTC"`
	MakerVol24hPCT        string `json:"makerVol24hPct"`
	MakerVol24hPCTExclBTC string `json:"makerVol24hPctExclBTC"`
}

type PerformanceCMMakerWeeklyStats struct {
	WeeklyMakerVol           string `json:"weeklyMakerVol"`
	WeeklyMakerVolExclBTC    string `json:"weeklyMakerVolExclBTC"`
	WeeklyMakerVolPCT        string `json:"weeklyMakerVolPct"`
	WeeklyMakerVolPCTExclBTC string `json:"weeklyMakerVolPctExclBTC"`
}

type PerformanceCMMaker struct {
	Date        int64                          `json:"date"`
	DailyStats  *PerformanceCMMakerDailyStats  `json:"dailyStats"`
	WeeklyStats *PerformanceCMMakerWeeklyStats `json:"weeklyStats"`
}

type PerformanceUMTakerDailyStats struct {
	TakerVol24hBTC    string `json:"takerVol24hBTC"`
	TakerVol24hAlt    string `json:"takerVol24hAlt"`
	TakerVol24hTotal  string `json:"takerVol24hTotal"`
	TakerVol24hPCTBTC string `json:"takerVol24hPctBTC"`
	TakerVol24hPCTAlt string `json:"takerVol24hPctAlt"`
}

type PerformanceUMTakerWeeklyStats struct {
	WeeklyTakerVolBTC    string `json:"weeklyTakerVolBTC"`
	WeeklyTakerVolAlt    string `json:"weeklyTakerVolAlt"`
	WeeklyTakerVolTotal  string `json:"weeklyTakerVolTotal"`
	WeeklyTakerVolPCTBTC string `json:"weeklyTakerVolPctBTC"`
	WeeklyTakerVolPCTAlt string `json:"weeklyTakerVolPctAlt"`
}

type PerformanceUMTaker struct {
	Date        int64                          `json:"date"`
	DailyStats  *PerformanceUMTakerDailyStats  `json:"dailyStats"`
	WeeklyStats *PerformanceUMTakerWeeklyStats `json:"weeklyStats"`
}

type LiquidityProgramPerformance struct {
	UserID           int64                 `json:"userId"`
	SpotMakerProgram *PerformanceSpotMaker `json:"spotMakerProgram"`
	UMMakerProgram   *PerformanceUMMaker   `json:"umMakerProgram"`
	CMMakerProgram   *PerformanceCMMaker   `json:"cmMakerProgram"`
	UMTakerProgram   *PerformanceUMTaker   `json:"umTakerProgram"`
}

type WeeklySpotMakerWeeklyStats struct {
	WeeklyMakerVol    string `json:"weeklyMakerVol"`
	WeeklyMakerVolPCT string `json:"weeklyMakerVolPct"`
}

type WeeklySpotMaker struct {
	WeekStart   int64                       `json:"weekStart"`
	FinalRebate string                      `json:"finalRebate"`
	WeeklyStats *WeeklySpotMakerWeeklyStats `json:"weeklyStats"`
}

type WeeklyUMMakerWeeklyStats struct {
	WeeklyMakerVol           string `json:"weeklyMakerVol"`
	WeeklyMakerVolExclBTC    string `json:"weeklyMakerVolExclBTC"`
	WeeklyMakerVolPCT        string `json:"weeklyMakerVolPct"`
	WeeklyMakerVolPCTExclBTC string `json:"weeklyMakerVolPctExclBTC"`
	WeeklyMakerVolPCTUSDC    string `json:"weeklyMakerVolPctUSDC"`
}

type WeeklyUMMaker struct {
	WeekStart       int64                     `json:"weekStart"`
	FinalRebateUSDT json.Number               `json:"finalRebateUsdt"`
	WeeklyStats     *WeeklyUMMakerWeeklyStats `json:"weeklyStats"`
}

type WeeklyCMMakerWeeklyStats struct {
	WeeklyMakerVol           string `json:"weeklyMakerVol"`
	WeeklyMakerVolExclBTC    string `json:"weeklyMakerVolExclBTC"`
	WeeklyMakerVolPCT        string `json:"weeklyMakerVolPct"`
	WeeklyMakerVolPCTExclBTC string `json:"weeklyMakerVolPctExclBTC"`
}

type WeeklyCMMaker struct {
	WeekStart   int64                     `json:"weekStart"`
	FinalRebate string                    `json:"finalRebate"`
	WeeklyStats *WeeklyCMMakerWeeklyStats `json:"weeklyStats"`
}

type WeeklyUMTakerWeeklyStats struct {
	WeeklyTakerVolBTC    string `json:"weeklyTakerVolBTC"`
	WeeklyTakerVolAlt    string `json:"weeklyTakerVolAlt"`
	WeeklyTakerVolTotal  string `json:"weeklyTakerVolTotal"`
	WeeklyTakerVolPCTBTC string `json:"weeklyTakerVolPctBTC"`
	WeeklyTakerVolPCTAlt string `json:"weeklyTakerVolPctAlt"`
}

type WeeklyUMTaker struct {
	WeekStart         int64                     `json:"weekStart"`
	FinalUSDTDiscount string                    `json:"finalUsdtDiscount"`
	FinalUSDCDiscount string                    `json:"finalUsdcDiscount"`
	WeeklyStats       *WeeklyUMTakerWeeklyStats `json:"weeklyStats"`
}

type LiquidityProgramWeeklyResult struct {
	UserID           int64            `json:"userId"`
	SpotMakerProgram *WeeklySpotMaker `json:"spotMakerProgram"`
	UMMakerProgram   *WeeklyUMMaker   `json:"umMakerProgram"`
	CMMakerProgram   *WeeklyCMMaker   `json:"cmMakerProgram"`
	UMTakerProgram   *WeeklyUMTaker   `json:"umTakerProgram"`
}

type Commission struct {
	UserID          int64  `json:"userId"`
	Symbol          string `json:"symbol"`
	MakerCommission string `json:"makerCommission"`
	TakerCommission string `json:"takerCommission"`
}
