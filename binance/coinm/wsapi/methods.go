package wsapi

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/sleep-go/coin-go/binance/coinm"
)

// AccountPosition preserves WS-specific position fields in account.status.
type AccountPosition struct {
	coinm.AccountResultPositions
	IsolatedWallet string `json:"isolatedWallet"`
}

// AccountStatus is the COIN-M account.status result.
type AccountStatus struct {
	coinm.AccountResult
	Positions []AccountPosition `json:"positions"`
}

// Position includes the extra WS position detail fields.
type Position struct {
	coinm.PositionRiskResult
	NotionalValue  string `json:"notionalValue"`
	IsolatedWallet string `json:"isolatedWallet"`
}

// OrderStatus preserves cumulative filled contract quantity in the WS result.
type OrderStatus struct {
	coinm.QueryOrderResult
	CumQty string `json:"cumQty"`
}

func validSide(side string) bool { return side == "BUY" || side == "SELL" }

func validRef(symbol string, id *int64, clientID string) error {
	if strings.TrimSpace(symbol) == "" {
		return fmt.Errorf("coinm wsapi: symbol required")
	}
	if (id != nil && *id <= 0) || (id == nil && strings.TrimSpace(clientID) == "") {
		return fmt.Errorf("coinm wsapi: positive orderId or origClientOrderId required")
	}
	return nil
}

// Account returns account balances, permissions and positions.
func (c *Client) Account(ctx context.Context) (*Response[AccountStatus], error) {

	return send[AccountStatus](ctx, c, "account.status", true, nil)
}

// Balances returns each COIN-M settlement asset balance.
func (c *Client) Balances(ctx context.Context) (*Response[[]coinm.BalancesResult], error) {

	return send[[]coinm.BalancesResult](ctx, c, "account.balance", true, nil)
}

// Positions returns open-position details using optional filters.
func (c *Client) Positions(ctx context.Context, p coinm.PositionRiskParams) (*Response[[]Position], error) {

	return send[[]Position](ctx, c, "account.position", true, p)
}

// QueryOrder looks up one regular order.
func (c *Client) QueryOrder(ctx context.Context, p coinm.QueryOrderParams) (*Response[OrderStatus], error) {
	if err := validRef(p.Symbol, p.OrderID, p.OrigClientOrderID); err != nil {
		return nil, err
	}
	return send[OrderStatus](ctx, c, "order.status", true, p)
}

// CancelOrder cancels a regular order.
func (c *Client) CancelOrder(ctx context.Context, p coinm.CancelOrderParams) (*Response[coinm.CancelOrderResult], error) {
	if err := validRef(p.Symbol, p.OrderID, p.OrigClientOrderID); err != nil {
		return nil, err
	}
	return send[coinm.CancelOrderResult](ctx, c, "order.cancel", true, p)
}

// ModifyOrder replaces a regular order's price and quantity.
func (c *Client) ModifyOrder(ctx context.Context, p coinm.ModifyOrderParams) (*Response[coinm.ModifyOrderResult], error) {
	if err := validRef(p.Symbol, p.OrderID, p.OrigClientOrderID); err != nil {
		return nil, err
	}
	if !validSide(p.Side) || strings.TrimSpace(p.Quantity) == "" || strings.TrimSpace(p.Price) == "" {
		return nil, fmt.Errorf("coinm wsapi: BUY/SELL side, price and quantity required")
	}
	return send[coinm.ModifyOrderResult](ctx, c, "order.modify", true, p)
}

var orderQuantityPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)(\.[0-9]+)?$`)

// PlaceOrder sends one regular order. After a timeout, check its status before resending.
// Quantity, when sent, is a plain positive decimal encoded as a JSON number; price remains a JSON string.
func (c *Client) PlaceOrder(ctx context.Context, p coinm.PlaceOrderParams) (*Response[coinm.PlaceOrderResult], error) {
	if strings.TrimSpace(p.Symbol) == "" || strings.TrimSpace(p.Type) == "" || !validSide(p.Side) {
		return nil, fmt.Errorf("coinm wsapi: symbol, type and BUY/SELL side required")
	}
	if p.Quantity == "" && (p.Type == "LIMIT" || p.Type == "MARKET") {
		return nil, fmt.Errorf("coinm wsapi: quantity required for %s orders", p.Type)
	}
	if p.Quantity != "" && (!orderQuantityPattern.MatchString(p.Quantity) || !strings.ContainsAny(p.Quantity, "123456789")) {
		return nil, fmt.Errorf("coinm wsapi: quantity must be a positive plain decimal")
	}
	return send[coinm.PlaceOrderResult](ctx, c, "order.place", true, p, "quantity")
}

// PlaceAlgoOrder sends one conditional order.
func (c *Client) PlaceAlgoOrder(ctx context.Context, p coinm.PlaceAlgoOrderParams) (*Response[coinm.PlaceAlgoOrderResult], error) {
	if strings.TrimSpace(p.Symbol) == "" || strings.TrimSpace(p.Type) == "" || !validSide(p.Side) {
		return nil, fmt.Errorf("coinm wsapi: symbol, type and BUY/SELL side required")
	}
	if strings.TrimSpace(p.AlgoType) == "" {
		return nil, fmt.Errorf("coinm wsapi: algoType required")
	}
	return send[coinm.PlaceAlgoOrderResult](ctx, c, "algoOrder.place", true, p)
}

// CancelAlgoOrder cancels a conditional order by one of its IDs.
func (c *Client) CancelAlgoOrder(ctx context.Context, p coinm.CancelAlgoOrderParams) (*Response[coinm.CancelAlgoOrderResult], error) {

	if (p.AlgoID != nil && *p.AlgoID <= 0) || (p.AlgoID == nil && strings.TrimSpace(p.ClientAlgoID) == "") {
		return nil, fmt.Errorf("coinm wsapi: positive algoId or clientAlgoId required")
	}
	return send[coinm.CancelAlgoOrderResult](ctx, c, "algoOrder.cancel", true, p)
}

// StartUserStream creates or refreshes a listen key without subscribing to private events.
func (c *Client) StartUserStream(ctx context.Context) (*Response[coinm.StartUserStreamResult], error) {

	return send[coinm.StartUserStreamResult](ctx, c, "userDataStream.start", false, nil)
}

// KeepAliveUserStream extends the account's listen key.
func (c *Client) KeepAliveUserStream(ctx context.Context) (*Response[coinm.KeepAliveUserStreamResult], error) {

	return send[coinm.KeepAliveUserStreamResult](ctx, c, "userDataStream.ping", false, nil)
}

// CloseUserStream invalidates the account's listen key.
func (c *Client) CloseUserStream(ctx context.Context) (*Response[struct{}], error) {

	return send[struct{}](ctx, c, "userDataStream.stop", false, nil)
}
