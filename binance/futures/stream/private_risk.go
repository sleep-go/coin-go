package stream

import "errors"

// MarginCall is an exchange margin-risk warning, not a position snapshot.
// A position may already have been liquidated when this event arrives.
type MarginCall struct {
	// CrossWalletBalance is only present for crossed-margin warnings.
	CrossWalletBalance *string              `json:"cw,omitempty"`
	Positions          []MarginCallPosition `json:"p"`
}

// MarginCallPosition contains one affected position. Binance transmits
// sizes, prices and monetary values as decimal strings.
type MarginCallPosition struct {
	Symbol            string `json:"s"`
	PositionSide      string `json:"ps"`
	Amount            string `json:"pa"`
	MarginType        string `json:"mt"`
	IsolatedWallet    string `json:"iw"`
	MarkPrice         string `json:"mp"`
	UnrealizedPnL     string `json:"up"`
	MaintenanceMargin string `json:"mm"`
}

// DecodeMarginCall decodes a MARGIN_CALL warning from the private user stream.
func (e UserEvent) DecodeMarginCall() (MarginCall, error) {
	decoded, err := decodeUserEvent[*MarginCall](e, "MARGIN_CALL")
	if err != nil {
		return MarginCall{}, err
	}
	if decoded == nil {
		return MarginCall{}, errors.New("binance futures: missing MARGIN_CALL payload")
	}
	return *decoded, nil
}
