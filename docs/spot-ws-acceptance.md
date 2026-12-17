# Spot WebSocket acceptance scope

The capability review uses Binance's published [Spot JSON WebSocket API](https://github.com/binance/binance-spot-api-docs/blob/master/web-socket-api.md) and [Spot WebSocket Streams](https://github.com/binance/binance-spot-api-docs/blob/master/web-socket-streams.md), not the REST inventory.

- Native API wrappers are not exhaustive. Native signed mutation coverage includes `order.amend.keepPriority`, `orderList.place.opo` and `orderList.place.opoco`; loopback fixtures validate method names, JSON field types, signing and response decoding. Native read-only coverage includes `exchangeInfo`, `myFilters` and `order.amendments`, each exercised in loopback tests. The deprecated OCO name `orderList.place` is distinct from `orderList.place.oco`.
- `binance/spot/stream` plus the native API client handles session logon and account subscriptions, distinct request/reply and account-event delivery, pong responses, cancellation and terminal shutdown without request replay. Create a new connection after a terminal error; reconcile account/order state before retrying a request whose outcome is unknown.
- The native `stream.MarketClient.OpenSubscriptions` opens an anonymous Spot market stream, not the JSON WebSocket API or a private subscription. Use `Subscribe`, `Subscriptions`, `SetCombined`, `Combined` and `Unsubscribe`. Drain `Events()` continuously; the client stops on reader overflow instead of dropping events. The loopback fixture decodes a trade as well as verifying acknowledgments and server listings before and after unsubscribe. No external dynamic subscription was run.
- The optional module has separate command and market-stream clients. Loopback contracts exercise its typed JSON server-time reply and two simultaneous combined market subscriptions, including routing numeric-string price data without precision loss. Individual upstream methods and dynamic stream controls are not covered by these representative fixtures. Use native modern user-data subscriptions, not legacy listen-key helpers on the market-stream adapter.

Reproduce the offline checks:

```sh
go test -race ./binance ./binance/spot/...
(cd binance/official && go test -race ./spot)
```

These checks do not use credentials or hit the exchange. Live permissions, real order placement, SBE binary messages and FIX are not part of this acceptance.
