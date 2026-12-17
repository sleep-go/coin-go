package account

import (
	"encoding/json"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/stream"
	"github.com/tidwall/gjson"
)

// UnmarshalJSON decodes the legacy fields without matching newer wire keys
// case-insensitively to fields with different meanings (I/i, M/m and v/V).
func (e *WsExecutionReportEvent) UnmarshalJSON(data []byte) error {
	type legacy WsExecutionReportEvent
	wire := struct {
		*legacy
		ExecutionID      json.RawMessage `json:"I"`
		Ignored          json.RawMessage `json:"M"`
		PreventedMatchID json.RawMessage `json:"v"`
	}{legacy: (*legacy)(e)}
	return json.Unmarshal(data, &wire)
}

// NewWsUserDataOrderEvents serves typed order and order-list updates from a
// raw legacy Spot listen-key frame source, such as a custom transport or replay
// server. It exposes conditional fields through the modern event types. Other
// event types are ignored. Either order callback may be nil.
//
// Binance retired the old Spot listen-key REST and WebSocket operations on
// February 20, 2026. For production Spot user data, use the WebSocket API with
// [stream.Subscribe] after session logon, or [stream.SubscribeSignature].
func NewWsUserDataOrderEvents(c *binance.Client, listenKey string,
	execution binance.Handler[*stream.ExecutionReport], list binance.Handler[*stream.ListStatus],
	exception binance.ErrorHandler,
) error {
	return legacyOrderEvents(c, listenKey, false, execution, list, exception)
}

// NewStreamUserDataOrderEvents is the combined-stream counterpart of
// NewWsUserDataOrderEvents.
func NewStreamUserDataOrderEvents(c *binance.Client, listenKey string,
	execution binance.Handler[*stream.ExecutionReport], list binance.Handler[*stream.ListStatus],
	exception binance.ErrorHandler,
) error {
	return legacyOrderEvents(c, listenKey, true, execution, list, exception)
}

func legacyOrderEvents(c *binance.Client, listenKey string, combined bool,
	execution binance.Handler[*stream.ExecutionReport], list binance.Handler[*stream.ListStatus],
	exception binance.ErrorHandler,
) error {
	return c.Serve(c.BaseURL+listenKey, func(mt int, msg []byte) {
		body := gjson.ParseBytes(msg)
		if combined {
			body = body.Get("data")
		}
		var err error
		switch body.Get("e").String() {
		case "executionReport":
			if execution != nil {
				event := new(stream.ExecutionReport)
				if err = json.Unmarshal([]byte(body.Raw), event); err == nil {
					execution(event)
				}
			}
		case "listStatus":
			if list != nil {
				event := new(stream.ListStatus)
				if err = json.Unmarshal([]byte(body.Raw), event); err == nil {
					list(event)
				}
			}
		}
		if err != nil && exception != nil {
			exception(mt, err)
		}
	}, exception)
}
