package oms

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"github.com/sleep-go/coin-go/binance"
)

// CustomerFilter selects at most one lookup key. The zero value requests
// an unfiltered list of customers linked to the partner.
type CustomerFilter struct {
	CustomerID string
	Email      string
}

// PartnerCustomer is the partner-visible mapping between an ID and an email.
type PartnerCustomer struct {
	CustomerID string `json:"customerId"`
	Email      string `json:"email"`
}

// SpotPartnerCustomers looks up customer mappings with a Spot partner key.
func SpotPartnerCustomers(ctx context.Context, c *binance.Client, f CustomerFilter) ([]PartnerCustomer, error) {
	return partnerCustomers(ctx, c, spotRequest("customization"), f)
}

// FuturesPartnerCustomers looks up customer mappings with a Futures partner
// key and an fapi client. Zero page or limit uses the respective server default
// (page 1, limit 100). The maximum limit is 1000.
func FuturesPartnerCustomers(ctx context.Context, c *binance.Client, f CustomerFilter, page, limit int) ([]PartnerCustomer, error) {
	if page < 0 || limit < 0 || limit > 1000 {
		return nil, fmt.Errorf("binance oms: invalid customer page or limit")
	}
	req := (&binance.Request{Method: http.MethodGet, Path: "/fapi/v1/apiReferral/customization"}).SetNeedSign(true).
		SetOptionalParam("page", page).SetOptionalParam("limit", limit)
	return partnerCustomers(ctx, c, req, f)
}

func partnerCustomers(ctx context.Context, c *binance.Client, req *binance.Request, f CustomerFilter) ([]PartnerCustomer, error) {
	if f.CustomerID != "" && f.Email != "" {
		return nil, fmt.Errorf("binance oms: customer ID and email are mutually exclusive")
	}
	if strings.ContainsFunc(f.CustomerID, unicode.IsSpace) || strings.ContainsFunc(f.Email, unicode.IsSpace) {
		return nil, fmt.Errorf("binance oms: unexpected whitespace in customer filter")
	}
	req.SetOptionalParam("customerId", f.CustomerID).SetOptionalParam("email", f.Email)
	return signedRead[[]PartnerCustomer](ctx, c, req)
}
