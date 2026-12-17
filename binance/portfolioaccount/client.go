// Package portfolioaccount implements Binance's Portfolio Account REST APIs.
// It does not cover Portfolio Margin or Portfolio Margin Pro.
package portfolioaccount

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const (
	teamBase     = "/sapi/v2/portfolio-account/trading-team"
	investorBase = "/sapi/v1/portfolio-account/investor"
)

type Client struct{ rest *binance.Client }

// NewClient uses the supplied Binance Spot REST client's signed transport.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

func call[T any](ctx context.Context, c *Client, method, path string, params url.Values) (T, error) {
	var zero T
	if c == nil || c.rest == nil {
		return zero, errors.New("binance portfolio account: REST client is required")
	}
	req := (&binance.Request{Method: method, Path: path}).SetNeedSign(true)
	for k := range params {
		req.SetParam(k, params.Get(k))
	}
	r, e := c.rest.Do(ctx, req)
	if e != nil {
		return zero, e
	}
	return utils.ParseHttpResponse[T](r)
}

// Days is an optional interval of UTC calendar dates in yyyyMMdd format.
type Days struct{ Begin, End string }

func (d Days) query(query url.Values, beginKey, endKey string) error {
	const day = "20060102"
	for _, boundary := range []struct{ key, value string }{{beginKey, d.Begin}, {endKey, d.End}} {
		if boundary.value == "" {
			continue
		}
		if _, err := time.Parse(day, boundary.value); err != nil {
			return errors.New("binance portfolio account: dates must use yyyyMMdd")
		}
		query.Set(boundary.key, boundary.value)
	}
	if d.Begin != "" && d.End != "" && d.Begin > d.End {
		return errors.New("binance portfolio account: begin day must not exceed end day")
	}
	return nil
}

// TradingTeamPortfolios returns basic information for the team; id=0 omits the optional filter.
func (c *Client) TradingTeamPortfolios(ctx context.Context, id int64) ([]TradingTeamPortfolio, error) {
	query := url.Values{}
	if id < 0 {
		return nil, errors.New("binance portfolio account: portfolio account ID must not be negative")
	}
	if id != 0 {
		query.Set("portfolioAccountId", strconv.FormatInt(id, 10))
	}
	return call[[]TradingTeamPortfolio](ctx, c, http.MethodGet, teamBase+"/portfolio-basic-info", query)
}

func teamID(id int64) (url.Values, error) {
	if id <= 0 {
		return nil, errors.New("binance portfolio account: positive portfolio account ID is required")
	}
	return url.Values{"portfolioAccountId": {strconv.FormatInt(id, 10)}}, nil
}

func (c *Client) TradingTeamNAV(ctx context.Context, id int64, days Days) (*TradingTeamNAVHistory, error) {
	query, e := teamID(id)
	if e != nil {
		return nil, e
	}
	if e = days.query(query, "beginNavDay", "endNavDay"); e != nil {
		return nil, e
	}
	return call[*TradingTeamNAVHistory](ctx, c, http.MethodGet, teamBase+"/portfolio-nav-info", query)
}

func (c *Client) TradingTeamInvestorHistory(ctx context.Context, id, investorID int64) (*TradingTeamInvestorHistory, error) {
	query, e := teamID(id)
	if e != nil {
		return nil, e
	}
	if investorID <= 0 {
		return nil, errors.New("binance portfolio account: positive investor ID is required")
	}
	query.Set("investorId", strconv.FormatInt(investorID, 10))
	return call[*TradingTeamInvestorHistory](ctx, c, http.MethodGet, teamBase+"/investor-portfolio-his-info", query)
}

func (c *Client) RedemptionCalendar(ctx context.Context) (*RedemptionCalendar, error) {
	return call[*RedemptionCalendar](ctx, c, http.MethodGet, "/sapi/v2/capital-connect/trading-team/redemption/calendar", nil)
}

func textID(key, id string) (url.Values, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("binance portfolio account: " + key + " is required")
	}
	return url.Values{key: {id}}, nil
}

func (c *Client) APISharingStatus(ctx context.Context, id string) (*APISharingState, error) {
	query, e := textID("portfolioAccountId", id)
	if e != nil {
		return nil, e
	}
	return call[*APISharingState](ctx, c, http.MethodGet, teamBase+"/api-sharing-status", query)
}

// ChangeAPISharing updates investor API data sharing immediately on Binance.
func (c *Client) ChangeAPISharing(ctx context.Context, id string, enabled bool) (*APISharingState, error) {
	query, e := textID("portfolioAccountId", id)
	if e != nil {
		return nil, e
	}
	query.Set("enabled", strconv.FormatBool(enabled))
	return call[*APISharingState](ctx, c, http.MethodPost, teamBase+"/change-api-sharing-switch", query)
}

func (c *Client) InvestorNAV(ctx context.Context, id string, days Days) (*InvestorNAVHistory, error) {
	query, e := textID("portfolioId", id)
	if e != nil {
		return nil, e
	}
	if e = days.query(query, "beginNavDay", "endNavDay"); e != nil {
		return nil, e
	}
	return call[*InvestorNAVHistory](ctx, c, http.MethodGet, investorBase+"/portfolio-nav-info", query)
}

func (c *Client) InvestorHistory(ctx context.Context, id string, days Days) (*InvestorHistory, error) {
	query, e := textID("portfolioId", id)
	if e != nil {
		return nil, e
	}
	if e = days.query(query, "beginDay", "endDay"); e != nil {
		return nil, e
	}
	return call[*InvestorHistory](ctx, c, http.MethodGet, investorBase+"/portfolio-history-info", query)
}

func (c *Client) InvestorAssetValue(ctx context.Context, id string) (*InvestorAssetValue, error) {
	query, e := textID("portfolioId", id)
	if e != nil {
		return nil, e
	}
	return call[*InvestorAssetValue](ctx, c, http.MethodGet, investorBase+"/portfolio-realtime-asset-value", query)
}
