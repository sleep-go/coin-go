package trading

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/wsjson"
)

// WSPlaceOPO submits an OPO order list via the Spot JSON WebSocket API.
// On production clients this places live orders without automatic replay.
func WSPlaceOPO(ctx context.Context, c *binance.Client, p OPOParams) (*OPOResponse, error) {
	req, err := newWSOPORequest(p.OPOBase, "orderList.place.opo")
	if err != nil {
		return nil, err
	}
	if p.Pending.Type == "" {
		return nil, errors.New("binance: OPO requires pending type")
	}
	if err := writeWSPending(req, "pending", p.Pending); err != nil {
		return nil, err
	}
	return wsjson.Result[*OPOResponse](ctx, c, req)
}

func newWSOPORequest(p OPOBase, method string) (*binance.Request, error) {
	req, err := p.request(method)
	if err != nil {
		return nil, err
	}
	return req, setWSPegOffset(req, "working", p.Working.PegOffsetValue)
}

func setWSPegOffset(req *binance.Request, prefix string, offset *int64) error {
	if offset == nil {
		return nil
	}
	if *offset < 0 || *offset > 100 {
		return errors.New("binance: peg offset value must be between 0 and 100")
	}
	return req.SetWSNumberParam(prefix+"PegOffsetValue", json.Number(strconv.FormatInt(*offset, 10)))
}

func writeWSPending(req *binance.Request, prefix string, p PendingOrder) error {
	p.write(req, prefix)
	if err := setWSPegOffset(req, prefix, p.PegOffsetValue); err != nil {
		return err
	}
	if p.TrailingDelta != "" {
		// Unlike older native WS order wrappers, Binance documents these
		// particular OPO fields as decimal JSON numbers, not integer types.
		return req.SetWSNumberParam(prefix+"TrailingDelta", json.Number(p.TrailingDelta))
	}
	return nil
}

// WSPlaceOPOCO submits a working order plus two pending OCO legs via the Spot
// JSON WebSocket API. On production clients this places live orders.
func WSPlaceOPOCO(ctx context.Context, c *binance.Client, p OPOCOParams) (*OPOResponse, error) {
	req, err := newWSOPORequest(p.OPOBase, "orderList.place.opoco")
	if err != nil {
		return nil, err
	}
	if p.PendingAbove.Type == "" {
		return nil, errors.New("binance: OPOCO requires pending-above type")
	}
	if err := writeWSPending(req, "pendingAbove", p.PendingAbove); err != nil {
		return nil, err
	}
	if err := writeWSPending(req, "pendingBelow", p.PendingBelow); err != nil {
		return nil, err
	}
	return wsjson.Result[*OPOResponse](ctx, c, req)
}
