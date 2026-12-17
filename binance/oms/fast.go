package oms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const fastStatusEndpoint = "https://www.binanceapis.com/oauth-api/v1/api-key/user-status"

var (
	fastClient         = &http.Client{Timeout: 15 * time.Second}
	bearerTokenPattern = regexp.MustCompile(`^[A-Za-z0-9._~+/-]+=*$`)
)

// FastStatus reports whether the OAuth-authorized user has a Futures account.
type FastStatus struct {
	HasFuturesAccount bool
}

// FastUserStatus queries OMS Fast API using an access token obtained by the
// caller. Pass the token alone, without a "Bearer " prefix. It does not accept
// Binance API keys, sign the request, follow redirects or perform OAuth login.
func FastUserStatus(ctx context.Context, accessToken string) (*FastStatus, error) {
	return fastUserStatus(ctx, fastClient, fastStatusEndpoint, accessToken)
}

func fastUserStatus(ctx context.Context, client *http.Client, endpoint, accessToken string) (*FastStatus, error) {
	if !bearerTokenPattern.MatchString(accessToken) {
		return nil, errors.New("binance oms: invalid Fast API access token")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, errors.New("binance oms: could not build Fast API request")
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := noRedirect.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		// Transport failures can include unchecked strings; never expose them.
		return nil, errors.New("binance oms: Fast API request failed")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("binance oms: Fast API HTTP status %d", res.StatusCode)
	}

	// Never include upstream messages or parser errors: they may echo the token.
	const maxResponse = 64 * 1024
	body, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("binance oms: could not read Fast API response")
	}
	if len(body) > maxResponse {
		return nil, errors.New("binance oms: Fast API response too large")
	}
	var envelope struct {
		Code    string `json:"code"`
		Success bool   `json:"success"`
		Data    *struct {
			HasFuturesAccount *bool `json:"isExistFutureAccount"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return nil, errors.New("binance oms: invalid Fast API response")
	}
	if !envelope.Success || envelope.Code != "000000" {
		return nil, errors.New("binance oms: Fast API rejected request")
	}
	if envelope.Data == nil || envelope.Data.HasFuturesAccount == nil {
		return nil, errors.New("binance oms: Fast API response missing account status")
	}
	return &FastStatus{HasFuturesAccount: *envelope.Data.HasFuturesAccount}, nil
}
