package wallet_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/wallet"
)

func TestTravelRuleDiscovery(t *testing.T) {
	for _, tt := range []struct {
		path, query, body string
		call              func(*testing.T, *binance.Client)
	}{
		{"/sapi/v1/localentity/questionnaire-requirements", "", `{"questionnaireCountryCode":"NIL"}`, func(t *testing.T, c *binance.Client) {
			got, err := wallet.GetTravelRuleRequirements(context.Background(), c)
			if err != nil || got.QuestionnaireCountryCode != "NIL" {
				t.Fatalf("unexpected requirements: %+v, %v", got, err)
			}
		}},
		{"/sapi/v1/localentity/vasp", "", `[{"vaspName":"Fixture Exchange","vaspCode":"fixture","identifier":"test-id"}]`, func(t *testing.T, c *binance.Client) {
			got, err := wallet.ListTravelRuleVASPs(context.Background(), c)
			if err != nil || len(got) != 1 || got[0].Identifier != "test-id" {
				t.Fatalf("unexpected VASPs: %+v, %v", got, err)
			}
		}},
		{"/sapi/v1/localentity/country/list", "", `{"countries":[{"countryCode":"fr","blockType":"limited","withdrawalAllowed":false}],"lastUpdated":1700000000000}`, func(t *testing.T, c *binance.Client) {
			got, err := wallet.ListTravelRuleCountries(context.Background(), c)
			if err != nil || len(got.Countries) != 1 || got.Countries[0].WithdrawalAllowed == nil || *got.Countries[0].WithdrawalAllowed || got.Countries[0].DepositAllowed != nil {
				t.Fatalf("unexpected countries: %+v, %v", got, err)
			}
		}},
		{"/sapi/v1/localentity/region/list", "countryCode=fr", `{"countryCode":"fr","regions":[{"regionName":"Fixture Region","depositAllowed":true}]}`, func(t *testing.T, c *binance.Client) {
			got, err := wallet.ListTravelRuleRegions(context.Background(), c, "fr")
			if err != nil || got.CountryCode != "fr" || len(got.Regions) != 1 || got.Regions[0].RegionName != "Fixture Region" {
				t.Fatalf("unexpected regions: %+v, %v", got, err)
			}
		}},
		{"/sapi/v1/addressVerify/list", "", `[{"status":"VERIFIED","token":"BTC","network":"BTC","walletAddress":"mock-address","addressQuestionnaire":{"isAddressOwner":0}}]`, func(t *testing.T, c *binance.Client) {
			got, err := wallet.ListTravelRuleAddressVerifications(context.Background(), c)
			if err != nil || len(got) != 1 || got[0].AddressQuestionnaire == nil || got[0].AddressQuestionnaire.IsAddressOwner == nil || *got[0].AddressQuestionnaire.IsAddressOwner != 0 {
				t.Fatalf("unexpected verification: %+v, %v", got, err)
			}
		}},
	} {
		t.Run(tt.path, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if r.Method != http.MethodGet || r.URL.Path != tt.path || r.Header.Get("X-MBX-APIKEY") != "test-key" || q.Get("timestamp") == "" || q.Get("signature") == "" {
					t.Error("incorrect signed route")
				}
				q.Del("timestamp")
				q.Del("signature")
				if q.Encode() != tt.query {
					t.Errorf("query %q want %q", q.Encode(), tt.query)
				}
				fmt.Fprint(w, tt.body)
			}))
			defer s.Close()
			tt.call(t, binance.NewClient("test-key", "fixture-secret", s.URL))
		})
	}
}

func TestTravelRuleRejectsMissingRequiredRegionFilter(t *testing.T) {
	if _, err := wallet.ListTravelRuleRegions(context.Background(), nil, " "); err == nil {
		t.Fatal("accepted blank country code")
	}
}
