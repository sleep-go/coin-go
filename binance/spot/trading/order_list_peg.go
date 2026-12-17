package trading

import (
	"errors"

	"github.com/sleep-go/coin-go/binance"
)

// OrderListPeg configures peg pricing on an OTO or OTOCO leg. A nil
// OffsetValue omits the field; a pointer to zero explicitly sends zero.
type OrderListPeg struct {
	PriceType   string
	OffsetType  string
	OffsetValue *int64
}

func (p OrderListPeg) write(req *binance.Request, prefix string, ws bool) error {
	req.SetOptionalParam(prefix+"PegPriceType", p.PriceType)
	req.SetOptionalParam(prefix+"PegOffsetType", p.OffsetType)
	if p.OffsetValue == nil {
		return nil
	}
	if ws {
		return setWSPegOffset(req, prefix, p.OffsetValue)
	}
	if *p.OffsetValue < 0 || *p.OffsetValue > 100 {
		return errors.New("binance: peg offset value must be between 0 and 100")
	}
	req.SetParam(prefix+"PegOffsetValue", *p.OffsetValue)
	return nil
}
