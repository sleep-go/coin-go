package wallet

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// TravelRuleQuestionnaire contains the caller's regional form answers. Use the
// official questionnaire for the code returned by GetTravelRuleRequirements;
// the SDK validates only that it is one nonempty JSON object. Do not pre-encode.
type TravelRuleQuestionnaire struct{ body string }

func (TravelRuleQuestionnaire) String() string     { return "wallet.TravelRuleQuestionnaire{redacted}" }
func (q TravelRuleQuestionnaire) GoString() string { return q.String() }

// NewTravelRuleQuestionnaire accepts a whole, unescaped JSON object. Answers
// are sent as a single URL-encoded form field and are not placed in the URL.
func NewTravelRuleQuestionnaire(raw []byte) (TravelRuleQuestionnaire, error) {
	if _, err := travelJSONObject(raw); err != nil {
		return TravelRuleQuestionnaire{}, fmt.Errorf("binance wallet: travel rule questionnaire must be a nonempty JSON object")
	}
	return TravelRuleQuestionnaire{body: string(raw)}, nil
}

// TravelRulePII contains the broker-supplied originator or beneficiary
// information. Do not log or persist it unnecessarily.
type TravelRulePII struct{ body string }

func (TravelRulePII) String() string     { return "wallet.TravelRulePII{redacted}" }
func (p TravelRulePII) GoString() string { return p.String() }

// NewTravelRulePII validates the required fields of either the natural-person
// (piiType 0) or legal-person (piiType 1) broker PII object. The caller supplies
// actual verified details; the SDK never derives identity or residency.
func NewTravelRulePII(raw []byte) (TravelRulePII, error) {
	obj, err := travelJSONObject(raw)
	if err != nil {
		return TravelRulePII{}, fmt.Errorf("binance wallet: travel rule broker PII must be a nonempty JSON object")
	}
	var t *int
	if err := json.Unmarshal(obj["piiType"], &t); err != nil || t == nil {
		return TravelRulePII{}, fmt.Errorf("binance wallet: broker PII type must be 0 or 1")
	}
	switch *t {
	case 0:
		var names []struct {
			FirstName string `json:"firstName"`
		}
		if !nonemptyJSONString(obj["residenceCountry"]) || json.Unmarshal(obj["latinNames"], &names) != nil || len(names) == 0 {
			return TravelRulePII{}, fmt.Errorf("binance wallet: broker natural person PII needs residenceCountry and latinNames")
		}
		for _, n := range names {
			if strings.TrimSpace(n.FirstName) == "" {
				return TravelRulePII{}, fmt.Errorf("binance wallet: broker natural person name needs firstName")
			}
		}
	case 1:
		if !nonemptyJSONString(obj["registrationCountry"]) || !nonemptyJSONString(obj["latinName"]) {
			return TravelRulePII{}, fmt.Errorf("binance wallet: broker legal person PII needs registrationCountry and latinName")
		}
	default:
		return TravelRulePII{}, fmt.Errorf("binance wallet: broker PII type must be 0 or 1")
	}
	return TravelRulePII{body: string(raw)}, nil
}

func nonemptyJSONString(raw json.RawMessage) bool {
	var s string
	return json.Unmarshal(raw, &s) == nil && strings.TrimSpace(s) != ""
}

func travelJSONObject(raw []byte) (map[string]json.RawMessage, error) {
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil || len(out) == 0 {
		return nil, fmt.Errorf("expected nonempty JSON object")
	}
	return out, nil
}

// TravelRuleSubmission reports acceptance, not settlement or final processing.
// Info is provider-supplied; do not log it indiscriminately.
type TravelRuleSubmission struct {
	TravelRuleID int64  `json:"trId"`
	Accepted     bool   `json:"accepted"`
	Info         string `json:"info"`
}

// The current Travel Rule REST catalog documents PUT for deposit
// provide-info and POST for withdrawal apply:
// https://developers.binance.com/en/docs/catalog/core-trading-wallet/api/rest-api/travel-rule
func signedTravelForm(method, path string, q TravelRuleQuestionnaire) (*binance.Request, error) {
	if q.body == "" {
		return nil, fmt.Errorf("binance wallet: travel rule questionnaire is required")
	}
	req := (&binance.Request{Method: method, Path: path}).SetNeedFormSign()
	return req.SetFormParam("questionnaire", q.body), nil
}

func travelFormOptional(req *binance.Request, key, value string) {
	if value != "" {
		req.SetFormParam(key, value)
	}
}

// SubmitDepositQuestionnaireV1 submits answers for the V1 wallet transfer ID
// (tranId). It does not initiate a deposit or move funds.
func SubmitDepositQuestionnaireV1(ctx context.Context, c *binance.Client, transferID int64, q TravelRuleQuestionnaire) (*TravelRuleSubmission, error) {
	return submitDepositQuestionnaire(ctx, c, "/sapi/v1/localentity/deposit/provide-info", "tranId", transferID, q)
}

// SubmitDepositQuestionnaireV2 submits answers for a V2 depositId. Use the
// ID from GetTravelRuleDepositHistoryV2, not a blockchain txId.
func SubmitDepositQuestionnaireV2(ctx context.Context, c *binance.Client, depositID int64, q TravelRuleQuestionnaire) (*TravelRuleSubmission, error) {
	return submitDepositQuestionnaire(ctx, c, "/sapi/v2/localentity/deposit/provide-info", "depositId", depositID, q)
}

func submitDepositQuestionnaire(ctx context.Context, c *binance.Client, path, key string, id int64, q TravelRuleQuestionnaire) (*TravelRuleSubmission, error) {
	if id <= 0 {
		return nil, fmt.Errorf("binance wallet: %s must be positive", key)
	}
	req, err := signedTravelForm(http.MethodPut, path, q)
	if err != nil {
		return nil, err
	}
	req.SetFormParam(key, strconv.FormatInt(id, 10))
	return signed[*TravelRuleSubmission](ctx, c, req)
}

// BrokerDepositQuestionnaire contains answers for a broker subaccount deposit;
// optional deposit details, when provided, describe the existing deposit.
type BrokerDepositQuestionnaire struct {
	SubAccountID                               string
	DepositID                                  int64
	Questionnaire                              TravelRuleQuestionnaire
	Beneficiary                                TravelRulePII
	Network, Coin, Amount, Address, AddressTag string
}

// SubmitBrokerDepositQuestionnaire submits answers and verified beneficiary
// information for an existing broker deposit. Amount is optional decimal text.
func SubmitBrokerDepositQuestionnaire(ctx context.Context, c *binance.Client, o BrokerDepositQuestionnaire) (*TravelRuleSubmission, error) {
	if o.DepositID <= 0 || strings.TrimSpace(o.SubAccountID) == "" || o.Beneficiary.body == "" {
		return nil, fmt.Errorf("binance wallet: broker deposit submission requires a positive deposit ID, subaccount ID and beneficiary PII")
	}
	if o.Amount != "" && !positiveDecimal(o.Amount) {
		return nil, fmt.Errorf("binance wallet: broker deposit amount must be positive decimal text")
	}
	req, err := signedTravelForm(http.MethodPut, "/sapi/v1/localentity/broker/deposit/provide-info", o.Questionnaire)
	if err != nil {
		return nil, err
	}
	req.SetFormParam("depositId", strconv.FormatInt(o.DepositID, 10)).SetFormParam("subAccountId", o.SubAccountID).SetFormParam("beneficiaryPii", o.Beneficiary.body)
	travelFormOptional(req, "network", o.Network)
	travelFormOptional(req, "coin", o.Coin)
	travelFormOptional(req, "amount", o.Amount)
	travelFormOptional(req, "address", o.Address)
	travelFormOptional(req, "addressTag", o.AddressTag)
	return signed[*TravelRuleSubmission](ctx, c, req)
}
