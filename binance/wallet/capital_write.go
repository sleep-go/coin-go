package wallet

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
)

// DepositCreditOptions identifies an uncredited deposit to an expired address.
// Binance gives DepositID precedence; TxID is used when DepositID is unset.
type DepositCreditOptions struct {
	DepositID, SubUserID int64
	TxID, SubAccountID   string
}

// DepositCreditResult reports the exchange's application result, not a
// guarantee that funds have settled.
type DepositCreditResult struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    bool   `json:"data"`
	Success bool   `json:"success"`
}

// ApplyDepositCredit applies for one-click arrival of a deposit made to an
// expired address. It does not create a new deposit or initiate a transfer.
func ApplyDepositCredit(ctx context.Context, c *binance.Client, o DepositCreditOptions) (*DepositCreditResult, error) {
	if o.DepositID < 0 || o.SubUserID < 0 || (o.DepositID == 0 && strings.TrimSpace(o.TxID) == "") {
		return nil, fmt.Errorf("binance wallet: a valid deposit ID or transaction ID is required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/capital/deposit/credit-apply"}
	req.SetOptionalParam("depositId", o.DepositID).SetOptionalParam("txId", o.TxID).SetOptionalParam("subAccountId", o.SubAccountID).SetOptionalParam("subUserId", o.SubUserID)
	return signed[*DepositCreditResult](ctx, c, req)
}

// WithdrawalWallet identifies the account wallet funding a withdrawal.
type WithdrawalWallet int64

const (
	WithdrawalWalletSpot    WithdrawalWallet = 0
	WithdrawalWalletFunding WithdrawalWallet = 1
)

// StandardWithdrawalOptions is the request for the non-Travel-Rule capital
// withdrawal route. Amount is positive, plain decimal text. Nil Wallet
// defers to Binance's selected wallet. A nil FeeToDestination uses Binance's
// default for internal transfers.
type StandardWithdrawalOptions struct {
	Coin, Address, Amount                      string
	Network, AddressTag, Name, WithdrawOrderID string
	Wallet                                     *WithdrawalWallet
	FeeToDestination                           *bool
}

// WithdrawalRequestResult contains the exchange-assigned withdrawal ID.
type WithdrawalRequestResult struct {
	ID string `json:"id"`
}

// SubmitStandardWithdrawal sends one withdrawal request. Use this route only
// when Binance's questionnaire-requirements endpoint returns NIL, otherwise
// use the applicable Travel Rule endpoint. Confirm the network and address
// (including any required memo) against GetCoins before submitting. A transport
// failure can leave the result unknown: set a client WithdrawOrderID and query
// GetWithdrawalHistory to reconcile. This function does not retry the request.
func SubmitStandardWithdrawal(ctx context.Context, c *binance.Client, o StandardWithdrawalOptions) (*WithdrawalRequestResult, error) {
	if strings.TrimSpace(o.Coin) == "" || strings.TrimSpace(o.Address) == "" || !positiveDecimal(o.Amount) {
		return nil, fmt.Errorf("binance wallet: coin, address and positive decimal amount are required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/capital/withdraw/apply"}
	req.SetParam("coin", o.Coin).SetParam("address", o.Address).SetParam("amount", o.Amount)
	req.SetOptionalParam("network", o.Network).SetOptionalParam("addressTag", o.AddressTag).SetOptionalParam("name", o.Name).SetOptionalParam("withdrawOrderId", o.WithdrawOrderID)
	if o.Wallet != nil {
		if *o.Wallet != WithdrawalWalletSpot && *o.Wallet != WithdrawalWalletFunding {
			return nil, fmt.Errorf("binance wallet: unrecognized withdrawal wallet")
		}
		req.SetParam("walletType", *o.Wallet)
	}
	if o.FeeToDestination != nil {
		req.SetParam("transactionFeeFlag", *o.FeeToDestination)
	}
	return signed[*WithdrawalRequestResult](ctx, c, req)
}

// WithdrawalCancellation reports whether Binance cancelled the withdrawal.
type WithdrawalCancellation struct {
	Success bool `json:"success"`
}

// CancelWithdrawal requests cancellation of a Pending Top-Up (status 7)
// withdrawal. Binance requires a main-account withdrawal-enabled key. Use
// the exchange withdrawal ID, not a client order ID or Travel Rule trId.
func CancelWithdrawal(ctx context.Context, c *binance.Client, id string) (*WithdrawalCancellation, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("binance wallet: withdrawal ID is required")
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/capital/withdraw/cancel"}
	req.SetParam("id", id)
	return signed[*WithdrawalCancellation](ctx, c, req)
}

func positiveDecimal(s string) bool {
	nonzero := false
	dot := false
	if s == "" || s[0] == '.' || s[len(s)-1] == '.' {
		return false
	}
	for _, b := range s {
		switch {
		case b == '.' && !dot:
			dot = true
		case b >= '0' && b <= '9':
			nonzero = nonzero || b != '0'
		default:
			return false
		}
	}
	return nonzero
}
