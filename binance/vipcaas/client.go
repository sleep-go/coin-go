// Package vipcaas implements Binance VIP CAAS Commission Markup REST APIs.
package vipcaas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

const (
	basePath = "/sapi/v1/vip/caas/commission"
	groups   = "/fee-groups"
	members  = groups + "/members"
)

type Client struct{ rest *binance.Client }

// NewClient uses a Binance Spot REST client authenticated as the CAAS master account.
func NewClient(rest *binance.Client) *Client { return &Client{rest: rest} }

type envelope[T any] struct {
	Status string `json:"status"`
	Code   string `json:"code"`
	Data   *T     `json:"data"`
}

func call[T any](ctx context.Context, c *Client, method, path string, query, form url.Values, payload any, needsData bool) (*T, error) {
	if c == nil || c.rest == nil {
		return nil, errors.New("binance VIP CAAS: REST client is required")
	}
	req := (&binance.Request{Method: method, Path: basePath + path}).SetNeedSign(true)
	for key := range query {
		req.SetParam(key, query.Get(key))
	}
	if len(form) != 0 {
		req.SetNeedFormSign()
		for key := range form {
			req.SetFormParam(key, form.Get(key))
		}
	}
	if payload != nil {
		if err := req.SetJSONBody(payload); err != nil {
			return nil, err
		}
	}
	resp, err := c.rest.Do(ctx, req)
	if err != nil {
		return nil, err
	}
	result, err := utils.ParseHttpResponse[envelope[T]](resp)
	if err != nil {
		return nil, err
	}
	if result.Code != "000000000" {
		return nil, fmt.Errorf("binance VIP CAAS: unexpected response code %q (status %q)", result.Code, result.Status)
	}
	if needsData && result.Data == nil {
		return nil, errors.New("binance VIP CAAS: response data is missing")
	}
	return result.Data, nil
}

type PageParams struct{ PageIndex, PageSize int }

type Page[T any] struct {
	Total int64 `json:"total"`
	Rows  []T   `json:"rows"`
}

func (p PageParams) query() (url.Values, error) {
	if p.PageIndex < 1 || p.PageSize < 1 || p.PageSize > 100 {
		return nil, errors.New("binance VIP CAAS: pageIndex must be positive; pageSize must be in 1..100")
	}
	return url.Values{"pageIndex": {strconv.Itoa(p.PageIndex)}, "pageSize": {strconv.Itoa(p.PageSize)}}, nil
}

type FeeGroup struct {
	GroupCode       string `json:"groupCode"`
	GroupName       string `json:"groupName"`
	MakerMarkup     string `json:"makerMarkup"`
	TakerMarkup     string `json:"takerMarkup"`
	SubAccountCount int64  `json:"subAccountCount"`
	CreatedTime     int64  `json:"createdTime"`
	UpdatedTime     int64  `json:"updatedTime"`
}

type Member struct {
	SubUserID   int64  `json:"subUserId"`
	GroupCode   string `json:"groupCode"`
	GroupName   string `json:"groupName"`
	MakerMarkup string `json:"makerMarkup"`
	TakerMarkup string `json:"takerMarkup"`
}

type MemberFailure struct {
	SubUserID    int64  `json:"subUserId"`
	ErrorMessage string `json:"errorMessage"`
}

// MemberChanges may contain individual failures even when the call succeeds.
type MemberChanges struct {
	SuccessCount int64           `json:"successCount"`
	FailedList   []MemberFailure `json:"failedList"`
}

// MarkupRates uses unquoted decimal numbers on the JSON wire. Use 0 explicitly
// for a zero rate; a missing value is rejected.
type MarkupRates struct {
	MakerMarkup json.Number `json:"makerMarkup"`
	TakerMarkup json.Number `json:"takerMarkup"`
}

var markupDecimal = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)

func (r MarkupRates) validate() error {
	if !markupDecimal.MatchString(string(r.MakerMarkup)) || !markupDecimal.MatchString(string(r.TakerMarkup)) {
		return errors.New("binance VIP CAAS: maker and taker rates must both be nonnegative decimals")
	}
	return nil
}

func groupQuery(code string) (url.Values, error) {
	if strings.TrimSpace(code) == "" {
		return nil, errors.New("binance VIP CAAS: group code is required")
	}
	return url.Values{"groupCode": {code}}, nil
}

func (c *Client) FeeGroups(ctx context.Context, p PageParams) (*Page[FeeGroup], error) {
	query, err := p.query()
	if err != nil {
		return nil, err
	}
	return call[Page[FeeGroup]](ctx, c, http.MethodGet, groups, query, nil, nil, true)
}

func (c *Client) CreateFeeGroup(ctx context.Context, name string, rates MarkupRates) (*FeeGroup, error) {
	if strings.TrimSpace(name) == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 32 {
		return nil, errors.New("binance VIP CAAS: name must contain 1 to 32 characters")
	}
	if err := rates.validate(); err != nil {
		return nil, err
	}
	return call[FeeGroup](ctx, c, http.MethodPost, groups, nil, url.Values{
		"groupName": {name}, "makerMarkup": {string(rates.MakerMarkup)}, "takerMarkup": {string(rates.TakerMarkup)},
	}, nil, true)
}

func (c *Client) DeleteFeeGroup(ctx context.Context, code string) error {
	query, err := groupQuery(code)
	if err != nil {
		return err
	}
	_, err = call[struct{}](ctx, c, http.MethodDelete, groups, query, nil, nil, false)
	return err
}

func (c *Client) UpdateFeeGroupCommission(ctx context.Context, code string, rates MarkupRates) error {
	query, err := groupQuery(code)
	if err != nil {
		return err
	}
	if err := rates.validate(); err != nil {
		return err
	}
	_, err = call[struct{}](ctx, c, http.MethodPut, groups+"/commission", query, nil, rates, false)
	return err
}

func (c *Client) FeeGroupMembers(ctx context.Context, code string, p PageParams) (*Page[Member], error) {
	query, err := p.query()
	if err != nil {
		return nil, err
	}
	group, err := groupQuery(code)
	if err != nil {
		return nil, err
	}
	query.Set("groupCode", group.Get("groupCode"))
	return call[Page[Member]](ctx, c, http.MethodGet, members, query, nil, nil, true)
}

func (c *Client) MemberFeeGroup(ctx context.Context, spotUID int64) (*Member, error) {
	if spotUID <= 0 {
		return nil, errors.New("binance VIP CAAS: positive spot UID is required")
	}
	return call[Member](ctx, c, http.MethodGet, "/member-fee-group", url.Values{"subUserId": {strconv.FormatInt(spotUID, 10)}}, nil, nil, true)
}

func (c *Client) AssignMembers(ctx context.Context, code string, spotUIDs []int64) (*MemberChanges, error) {
	return c.changeMembers(ctx, http.MethodPost, code, spotUIDs)
}

func (c *Client) UnassignMembers(ctx context.Context, code string, spotUIDs []int64) (*MemberChanges, error) {
	return c.changeMembers(ctx, http.MethodDelete, code, spotUIDs)
}

func (c *Client) changeMembers(ctx context.Context, method, code string, spotUIDs []int64) (*MemberChanges, error) {
	query, err := groupQuery(code)
	if err != nil {
		return nil, err
	}
	if len(spotUIDs) < 1 || len(spotUIDs) > 10 {
		return nil, errors.New("binance VIP CAAS: 1 to 10 spot UIDs are required")
	}
	for _, id := range spotUIDs {
		if id <= 0 {
			return nil, errors.New("binance VIP CAAS: each spot UID must be positive")
		}
	}
	payload := struct {
		SubUserIDs []int64 `json:"subUserIds"`
	}{spotUIDs}
	return call[MemberChanges](ctx, c, method, members, query, nil, payload, true)
}
