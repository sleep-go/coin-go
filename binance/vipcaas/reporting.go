package vipcaas

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
)

type ReportParams struct {
	PageParams
	StartTime, EndTime int64 // Unix milliseconds.
	GroupCode          string
	SubUserID          int64 // Optional spot UID; zero omits the filter.
}

type TradeDetailParams struct {
	ReportParams
	Symbol string // Optional.
}

type TradeAggregation struct {
	Date              int64  `json:"date"`
	SubUserID         int64  `json:"subUserId"`
	GroupCode         string `json:"groupCode"`
	GroupName         string `json:"groupName"`
	TotalVolumeUSDT   string `json:"totalVolumeUsdt"`
	MarkupAsset       string `json:"markupAsset"`
	MarkupMakerIncome string `json:"markupMakerIncome"`
	MarkupTakerIncome string `json:"markupTakerIncome"`
}

type TradeDetail struct {
	OrderID           int64  `json:"orderId"`
	SubUserID         int64  `json:"subUserId"`
	GroupCode         string `json:"groupCode"`
	GroupName         string `json:"groupName"`
	Product           string `json:"product"`
	Symbol            string `json:"symbol"`
	TradeSide         string `json:"tradeSide"`
	TradeType         string `json:"tradeType"`
	Price             string `json:"price"`
	Qty               string `json:"qty"`
	BaseAsset         string `json:"baseAsset"`
	QuoteAsset        string `json:"quoteAsset"`
	QuoteQty          string `json:"quoteQty"`
	BaseRate          string `json:"baseRate"`
	MarkupRate        string `json:"markupRate"`
	TotalFeeRate      string `json:"totalFeeRate"`
	FeeAsset          string `json:"feeAsset"`
	TransactionTime   int64  `json:"transactionTime"`
	MarkupAsset       string `json:"markupAsset"`
	MarkupAmount      string `json:"markupAmount"`
	MarkupAmountUSDT  string `json:"markupAmountUsdt"`
	MarkupConvertRate string `json:"markupConvertRate"`
	MarkupConvertTime int64  `json:"markupConvertTime"`
}

func (p ReportParams) query() (url.Values, error) {
	query, err := p.PageParams.query()
	if err != nil {
		return nil, err
	}
	if p.StartTime <= 0 || p.EndTime < p.StartTime || p.SubUserID < 0 {
		return nil, errors.New("binance VIP CAAS: invalid report time range or spot UID")
	}
	query.Set("startTime", strconv.FormatInt(p.StartTime, 10))
	query.Set("endTime", strconv.FormatInt(p.EndTime, 10))
	if p.GroupCode != "" {
		query.Set("groupCode", p.GroupCode)
	}
	if p.SubUserID != 0 {
		query.Set("subUserId", strconv.FormatInt(p.SubUserID, 10))
	}
	return query, nil
}

func (c *Client) TradeAggregations(ctx context.Context, p ReportParams) (*Page[TradeAggregation], error) {
	query, err := p.query()
	if err != nil {
		return nil, err
	}
	return call[Page[TradeAggregation]](ctx, c, http.MethodGet, "/markup-trade-aggregations", query, nil, nil, true)
}

func (c *Client) TradeDetails(ctx context.Context, p TradeDetailParams) (*Page[TradeDetail], error) {
	query, err := p.ReportParams.query()
	if err != nil {
		return nil, err
	}
	if p.Symbol != "" {
		query.Set("symbol", p.Symbol)
	}
	return call[Page[TradeDetail]](ctx, c, http.MethodGet, "/markup-trade-details", query, nil, nil, true)
}
