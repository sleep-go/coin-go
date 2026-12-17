package wallet

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// TravelRuleWithdrawalOptions is for accounts that need to supply a local
// entity questionnaire. Use verified answers for the account's policy.
// Amount is a positive decimal string, not a binary floating-point value.
type TravelRuleWithdrawalOptions struct {
	Coin, Address, Amount                             string
	Network, AddressTag, AddressName, WithdrawOrderID string
	Wallet                                            *WithdrawalWallet
	FeeToDestination                                  *bool
	Questionnaire                                     TravelRuleQuestionnaire
}

func (TravelRuleWithdrawalOptions) String() string {
	return "wallet.TravelRuleWithdrawalOptions{redacted}"
}
func (o TravelRuleWithdrawalOptions) GoString() string { return o.String() }

// BrokerTravelRuleWithdrawalOptions adds a verified originator identity.
// WithdrawOrderID is mandatory on this route.
type BrokerTravelRuleWithdrawalOptions struct {
	TravelRuleWithdrawalOptions
	Originator TravelRulePII
}

// SubmitTravelRuleWithdrawal sends one local-entity withdrawal request with
// its questionnaire. Check GetTravelRuleRequirements and GetCoins first:
// the answers, network and memo depend on Binance's account policy. If the
// outcome is ambiguous, reconcile against Travel Rule withdrawal history
// before attempting another submission. The SDK does not retry or fall back.
func SubmitTravelRuleWithdrawal(ctx context.Context, c *binance.Client, o TravelRuleWithdrawalOptions) (*TravelRuleSubmission, error) {
	req, err := travelWithdrawalRequest("/sapi/v1/localentity/withdraw/apply", "name", o)
	if err != nil {
		return nil, err
	}
	return signed[*TravelRuleSubmission](ctx, c, req)
}

// SubmitBrokerTravelRuleWithdrawal submits one broker withdrawal. Broker
// identity information and a client withdrawal order ID are mandatory.
func SubmitBrokerTravelRuleWithdrawal(ctx context.Context, c *binance.Client, o BrokerTravelRuleWithdrawalOptions) (*TravelRuleSubmission, error) {
	if o.Originator.body == "" || strings.TrimSpace(o.WithdrawOrderID) == "" {
		return nil, fmt.Errorf("binance wallet: broker withdrawal requires originator PII and withdrawal order ID")
	}
	req, err := travelWithdrawalRequest("/sapi/v1/localentity/broker/withdraw/apply", "addressName", o.TravelRuleWithdrawalOptions)
	if err != nil {
		return nil, err
	}
	req.SetFormParam("originatorPii", o.Originator.body)
	return signed[*TravelRuleSubmission](ctx, c, req)
}

func travelWithdrawalRequest(path, nameField string, o TravelRuleWithdrawalOptions) (*binance.Request, error) {
	if strings.TrimSpace(o.Coin) == "" || strings.TrimSpace(o.Address) == "" || !positiveDecimal(o.Amount) {
		return nil, fmt.Errorf("binance wallet: coin, address and positive decimal amount are required")
	}
	req, err := signedTravelForm(http.MethodPost, path, o.Questionnaire)
	if err != nil {
		return nil, err
	}
	req.SetFormParam("coin", o.Coin).SetFormParam("address", o.Address).SetFormParam("amount", o.Amount)
	travelFormOptional(req, "network", o.Network)
	travelFormOptional(req, "addressTag", o.AddressTag)
	travelFormOptional(req, nameField, o.AddressName)
	travelFormOptional(req, "withdrawOrderId", o.WithdrawOrderID)
	if o.Wallet != nil {
		if *o.Wallet != WithdrawalWalletSpot && *o.Wallet != WithdrawalWalletFunding {
			return nil, fmt.Errorf("binance wallet: unrecognized withdrawal wallet")
		}
		req.SetFormParam("walletType", strconv.FormatInt(int64(*o.Wallet), 10))
	}
	if o.FeeToDestination != nil {
		req.SetFormParam("transactionFeeFlag", strconv.FormatBool(*o.FeeToDestination))
	}
	return req, nil
}
