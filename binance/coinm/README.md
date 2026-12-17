# Binance COIN-M Futures

The native REST client provides 70 operations: 26 market-data, 13 account,
28 trade, and 3 listen-key lifecycle operations. At the acceptance baseline
`83613367`, all 70 method/path pairs and endpoint parameters matched the
[official Go connector snapshot](https://github.com/binance/binance-connector-go/tree/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/derivativestradingcoinfutures/src/restapi),
excluding transport-owned timestamp and receive-window controls. Reproduce
the endpoint inventory using the [catalog inventory instructions](../../docs/binance-sources.md).

`MarketStreams` supports the 19 public JSON channel templates in the
[COIN-M stream catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-streams/~),
plus the all-symbol mark price feed described in the
[COIN-M migration notice](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/Important-CM-UM-Integration-Notice).
Combined URLs multiplex named channels; no automatic reconnect, dynamic
subscribe/unsubscribe, or local order-book reconstruction is provided. The
server may mix COIN-M and USD-M symbols in all-market feeds; inspect
`SymbolType` where the exchange publishes it.

The official adapter in the separate module, `official/coinm.NewWS`, exposes
the upstream request/response WebSocket client. That client and the public
market streams are different protocols. The native REST listen-key methods
do not themselves subscribe to private events.

Validation: `go test ./binance/coinm` runs the 70-operation manifest route
checks, independent REST wire samples, and local public-stream fixtures.
The independent REST fixtures check unsigned, API-key-only and signed
requests, exact decimal/identifier preservation, and no retry after a
transmission failure response. These are offline; counts do not imply
verification against a live exchange, full schema proof, or account permissions.
