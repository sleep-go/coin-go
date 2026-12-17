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
Combined URLs multiplex named channels. A native dynamic session is also
available; automatic reconnect and local order-book reconstruction are not provided. The
server may mix COIN-M and USD-M symbols in all-market feeds; inspect
`SymbolType` where the exchange publishes it.

The native `coinm/wsapi` package covers the 12 request/response methods in
the [COIN-M account](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-api/account),
[trade](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-api/trade),
and [user-data lifecycle](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-api/user-data-streams) catalogs.
It uses HMAC and a single connection without automatic retries. The separate
`official/coinm.NewWS` adapter remains available for the upstream implementation.
Use `UserDataStreams{}.Receive(ctx, listenKey, handler)` with a key obtained
through the REST or WS request API. This connects to the official
[private COIN-M event stream](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/user-data-streams)
using `/ws/<listenKey>` and secure WebSocket outside loopback.
Each event includes its type, timestamps and original private JSON. Unknown
event types remain available. The caller keeps the key active and owns
reconnection; `ErrListenKeyExpired` signals that a fresh key is needed.

For an `ORDER_TRADE_UPDATE` with execution type `AMENDMENT`, call
`event.OrderAmendment()` to read the exact order ID, order price and quantity
strings, and optional `ModifyID` without changing `event.Raw`. A missing
`ModifyID` stays nil and differs from an explicit `"0"`. Binance does not
enforce uniqueness for this caller-supplied value. Other event types and
ordinary order updates return no amendment.
See the [July 21 COIN-M changelog](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/change-log#2026-07-21).

Validation: `go test ./binance/coinm/...` runs the 70-operation manifest route
checks, independent REST wire samples, local public/private stream fixtures and request/response checks for all 12 WS methods.
The independent REST fixtures check unsigned, API-key-only and signed
requests, exact decimal/identifier preservation, and no retry after a
transmission failure response. These are offline; counts do not imply
verification against a live exchange, full schema proof, or account permissions.

### WebSocket order quantities

Native COIN-M `order.place` sends a positive quantity as a JSON number
without a float conversion and keeps price as a decimal string. This follows
the [official request-format example](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/websocket-api-general-info#websocket-api-request-format),
the [trade catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-api/trade#new-order),
and the pinned official Go connector's quantity type. Binance also shows a
quoted quantity in its Python signing example, and the modify curl example
quotes price and quantity despite the catalog's numeric labels. The SDK
does not infer changes to modify or algo-order encoding from that conflict.
The tests check lexical precision and signatures offline; they do not establish
what the live exchange accepts in each variant.

### Market streams: fixed routes vs. control frames

The [migration notice (D.4–D.6)](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/Important-CM-UM-Integration-Notice)
describes merged all-market feeds. Local fixtures exercise both
`!markPrice@arr` and `!markPrice@arr@1s` with USD-M (`st=1`) and COIN-M
(`st=2`) in one array. They check routing and decoding, not live cadence.

Use `(coinm.MarketStreams{}).OpenSubscriptions(ctx)` to open a single
public market-stream connection. You can optionally seed it with initial
wire names such as `btcusd_perp@markPrice@1s`. Use `Subscribe`,
`Unsubscribe`, `Subscriptions`, `SetCombined` and `Combined`.
Read `Events()` continuously; after `Done()` closes, check `Err()`.
Control replies stay out of the event channel. Combined events keep the
server’s stream name; raw events have no stream name. If a control times out,
query the server's subscription list before retrying a change. Observe
the exchange's stream and message limits.

The native controls use numeric request IDs, as in the
[COIN-M live subscription guide](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/websocket-market-streams/Live-Subscribing-Unsubscribing-to-streams).
Run the loopback tests with `go test ./binance/coinm/...`. For an anonymous
Demo check of subscribe, delivered mark price, unsubscribe and list, run:

```sh
COIN_GO_COINM_DEMO_MARKET_WS=1 go test -tags integration ./binance_test/coinm -run '^TestCoinMDynamicMarketDemo$' -count=1
```

The all-market liquidation stream (`!forceOrder@arr`) emits one object per
frame. The [USD-M catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-usd-s-m-futures/api/ws-streams/market#all-market-liquidation-order-streams)
shows the pair at the event level (`Pair`); the
[COIN-M catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-streams/~#all-market-liquidation-order-streams)
shows it inside the order (`Order.Pair`). Both Futures clients preserve
the pair at its original location and expose the server-supplied `st` as
`SymbolType`; they do not infer either field from the contract symbol.
