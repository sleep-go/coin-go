package hkstocks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"strings"

	"github.com/sleep-go/coin-go/binance/internal/derivws"
)

// OrderReport is a Hong Kong report from the shared orderReportV3 stream.
// Asset can be a bare HKEX ticker or an internal asset code. OrderID and
// OddLot retain their wire representation. A missing or null OddLot is nil.
// Raw contains private account data; do not log it.
type OrderReport struct {
	Asset         string
	OrderID       json.RawMessage
	ClientOrderID string
	Side          string
	OrderType     string
	Status        string
	OddLot        json.RawMessage
	Raw           json.RawMessage
}

// OrderStreams receives HK order updates without placing or changing orders.
// BaseURL is a trusted WebSocket origin override, with no path or credentials.
type OrderStreams struct{ BaseURL string }

// Receive reads one raw HK order-report stream using a caller-supplied listen
// key. It ignores updates for other stock products, does not obtain or renew
// credentials, and does not reconnect. Push delivery is best effort; reconcile
// with existing orders after reconnecting.
func (s OrderStreams) Receive(ctx context.Context, listenKey string, handle func(OrderReport) error) error {
	if ctx == nil || handle == nil {
		return errors.New("binance hkstocks: context and order report handler required")
	}
	if listenKey == "" || strings.ContainsFunc(listenKey, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) {
		return errors.New("binance hkstocks: invalid order report listen key")
	}
	base := s.BaseURL
	if base == "" {
		base = "wss://nbstream.binance.com"
	}
	u, err := url.Parse(base)
	if err != nil || u.User != nil || u.Hostname() == "" || (u.Path != "" && u.Path != "/") ||
		u.RawPath != "" || u.RawQuery != "" || u.ForceQuery || strings.Contains(base, "#") {
		return errors.New("binance hkstocks: invalid order-report WebSocket origin")
	}
	if u.Scheme != "wss" && !(u.Scheme == "ws" && net.ParseIP(u.Hostname()).IsLoopback()) {
		return errors.New("binance hkstocks: order report requires wss outside IP loopback")
	}
	err = derivws.Raw(ctx, strings.TrimRight(base, "/")+"/equity", listenKey+"@orderReportV3", func(raw json.RawMessage) error {
		var fields map[string]json.RawMessage
		var assetClass string
		if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(fields["ac"], &assetClass) != nil || assetClass == "" {
			return errors.New("binance hkstocks: invalid order report market")
		}
		if assetClass != "hk_equity" {
			return nil
		}
		if bytes.Contains(raw, []byte(listenKey)) {
			return errors.New("binance hkstocks: invalid private order report")
		}
		result := OrderReport{OrderID: fields["i"], Raw: raw}
		for tag, dst := range map[string]*string{
			"b": &result.Asset, "ci": &result.ClientOrderID, "S": &result.Side,
			"o": &result.OrderType, "s": &result.Status,
		} {
			if v, ok := fields[tag]; ok && json.Unmarshal(v, dst) != nil {
				return errors.New("binance hkstocks: invalid private order report field")
			}
		}
		if odd := fields["ol"]; len(odd) > 0 && !bytes.Equal(odd, []byte("null")) {
			result.OddLot = odd
		}
		return handle(result)
	})
	if err != nil && strings.Contains(err.Error(), listenKey) {
		return errors.New("binance hkstocks: private order WebSocket failed")
	}
	return err
}
