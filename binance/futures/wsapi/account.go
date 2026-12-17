package wsapi

import (
	"context"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/futures/account"
	"github.com/sleep-go/coin-go/binance/futures/stream"
)

// Account returns the current USD-M account and all active positions.
func (c *Client) Account(ctx context.Context) (*Response[account.AccountV3], error) {
	return send[account.AccountV3](ctx, c, "v2/account.status", signed, nil)
}

// LegacyAccount requests the original WebSocket account response.
func (c *Client) LegacyAccount(ctx context.Context) (*Response[account.AccountV2], error) {
	return send[account.AccountV2](ctx, c, "account.status", signed, nil)
}

// Balances returns USD-M account balances.
func (c *Client) Balances(ctx context.Context) (*Response[[]account.BalanceV3], error) {
	return send[[]account.BalanceV3](ctx, c, "v2/account.balance", signed, nil)
}

// LegacyBalances requests the original WebSocket balance response.
func (c *Client) LegacyBalances(ctx context.Context) (*Response[[]account.BalanceV2], error) {
	return send[[]account.BalanceV2](ctx, c, "account.balance", signed, nil)
}

// Positions reports position risk. An empty symbol omits the filter.
func (c *Client) Positions(ctx context.Context, symbol string) (*Response[[]account.PositionRiskV3], error) {
	return send[[]account.PositionRiskV3](ctx, c, "v2/account.position", signed, optionalSymbol(symbol))
}

// LegacyPositions requests the original WebSocket position risk response.
func (c *Client) LegacyPositions(ctx context.Context, symbol string) (*Response[[]account.PositionRiskV2], error) {
	return send[[]account.PositionRiskV2](ctx, c, "account.position", signed, optionalSymbol(symbol))
}

func optionalSymbol(symbol string) func(*binance.Request) {
	return func(r *binance.Request) { r.SetOptionalParam("symbol", symbol) }
}

// StartUserDataStream creates (or extends) a listen key via the WebSocket API.
// Connect to a separate USD-M event stream to consume events for this key.
func (c *Client) StartUserDataStream(ctx context.Context) (*Response[stream.ListenKey], error) {
	return send[stream.ListenKey](ctx, c, "userDataStream.start", apiKey, nil)
}

// PingUserDataStream extends the listen key associated with the client's key.
func (c *Client) PingUserDataStream(ctx context.Context) (*Response[stream.ListenKey], error) {
	return send[stream.ListenKey](ctx, c, "userDataStream.ping", apiKey, nil)
}

// StopUserDataStream invalidates the listen key associated with the client's key.
func (c *Client) StopUserDataStream(ctx context.Context) (*Response[struct{}], error) {
	return send[struct{}](ctx, c, "userDataStream.stop", apiKey, nil)
}
