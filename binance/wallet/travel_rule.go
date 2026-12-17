package wallet

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// TravelRuleRequirements is the exchange's current questionnaire policy.
// Interpret the returned code according to Binance's current rules, not a
// client-side guess based on the user's citizenship or location.
type TravelRuleRequirements struct {
	QuestionnaireCountryCode string `json:"questionnaireCountryCode"`
}

// GetTravelRuleRequirements queries policy for the authenticated account.
func GetTravelRuleRequirements(ctx context.Context, c *binance.Client) (*TravelRuleRequirements, error) {
	return travelRuleGet[*TravelRuleRequirements](ctx, c, "/sapi/v1/localentity/questionnaire-requirements")
}

// TravelRuleVASP identifies a virtual asset service provider from Binance's list.
type TravelRuleVASP struct {
	Name       string `json:"vaspName"`
	Code       string `json:"vaspCode"`
	Identifier string `json:"identifier"`
}

// ListTravelRuleVASPs fetches the available providers for this account.
func ListTravelRuleVASPs(ctx context.Context, c *binance.Client) ([]TravelRuleVASP, error) {
	return travelRuleGet[[]TravelRuleVASP](ctx, c, "/sapi/v1/localentity/vasp")
}

type TravelRuleRestrictions struct {
	BlockType         string `json:"blockType"`
	DepositAllowed    *bool  `json:"depositAllowed"`
	WithdrawalAllowed *bool  `json:"withdrawalAllowed"`
}

type TravelRuleCountry struct {
	TravelRuleRestrictions
	CountryCode           string `json:"countryCode"`
	CountryName           string `json:"countryName"`
	HasRegionRestrictions *bool  `json:"hasRegionRestrictions"`
}

type TravelRuleCountries struct {
	Countries   []TravelRuleCountry `json:"countries"`
	LastUpdated int64               `json:"lastUpdated"`
}

// ListTravelRuleCountries returns the current countries and account restrictions.
func ListTravelRuleCountries(ctx context.Context, c *binance.Client) (*TravelRuleCountries, error) {
	return travelRuleGet[*TravelRuleCountries](ctx, c, "/sapi/v1/localentity/country/list")
}

type TravelRuleRegion struct {
	TravelRuleRestrictions
	RegionName string `json:"regionName"`
}

type TravelRuleRegions struct {
	CountryCode string             `json:"countryCode"`
	Regions     []TravelRuleRegion `json:"regions"`
	LastUpdated int64              `json:"lastUpdated"`
}

// ListTravelRuleRegions accepts a country code returned by ListTravelRuleCountries.
func ListTravelRuleRegions(ctx context.Context, c *binance.Client, countryCode string) (*TravelRuleRegions, error) {
	if strings.TrimSpace(countryCode) == "" {
		return nil, fmt.Errorf("binance wallet: country code is required")
	}
	req := travelRuleRequest("/sapi/v1/localentity/region/list")
	return signed[*TravelRuleRegions](ctx, c, req.SetParam("countryCode", countryCode))
}

type AddressVerificationQuestionnaire struct {
	SendTo         *int64 `json:"sendTo"`
	SatoshiToken   string `json:"satoshiToken"`
	IsAddressOwner *int64 `json:"isAddressOwner"`
	VerifyMethod   *int64 `json:"verifyMethod"`
}

// TravelRuleAddressVerification may expose private wallet details. Do not log it.
type TravelRuleAddressVerification struct {
	Status               string                            `json:"status"`
	Token                string                            `json:"token"`
	Network              string                            `json:"network"`
	WalletAddress        string                            `json:"walletAddress"`
	AddressQuestionnaire *AddressVerificationQuestionnaire `json:"addressQuestionnaire"`
}

// ListTravelRuleAddressVerifications lists existing address verification records.
// It does not register addresses or submit verification information.
func ListTravelRuleAddressVerifications(ctx context.Context, c *binance.Client) ([]TravelRuleAddressVerification, error) {
	return travelRuleGet[[]TravelRuleAddressVerification](ctx, c, "/sapi/v1/addressVerify/list")
}

func travelRuleRequest(path string) *binance.Request {
	return &binance.Request{Method: http.MethodGet, Path: path}
}

func travelRuleGet[T any](ctx context.Context, c *binance.Client, path string) (T, error) {
	return signed[T](ctx, c, travelRuleRequest(path))
}
