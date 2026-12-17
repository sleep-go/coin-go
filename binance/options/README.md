# Binance Options market streams

Use `options.MarketStreams{}` without credentials. Each method serves one
connection and returns when the server closes normally, the context is canceled,
or an error occurs. The connection is capped at 24 hours, and you can use a
shorter context deadline. Handlers run synchronously; return an error to stop
processing. There is no automatic reconnect or local order-book reconstruction.

- `/public`: trade, book ticker, incremental and partial depth, 24-hour ticker.
- `/market`: index price, candles, option mark price with implied volatility and
  greeks, newly listed contracts, open interest.
- `CombinedPublic` and `CombinedMarket` multiplex named streams on their
  respective routes, returning the stream name and event JSON.

See the official [connection guide](https://developers.binance.com/en/docs/products/derivatives-trading-options/websocket-market-streams/Connect),
[public catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/ws-streams/public),
and [market catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/ws-streams/market).

## Private events

Use the Options REST client to start a stream with `StartUserStream`, then call
`options.UserDataStreams{}.Receive(ctx, key.ListenKey, handler)` on the returned
key. The receiver opens `wss://fstream.binance.com/private/ws/<listenKey>`,
unwraps `stream`/`data` frames, and delivers each event's type, timestamps and
inner JSON in order. Unknown event types are forwarded. Do not log private
payloads. The expiry callback deliberately receives no raw body or stream name.

The caller manages the key using [Options REST](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/rest-api/user-data-streams)
(`/eapi/v1/listenKey`): renew with `KeepAliveUserStream` before the 60-minute
deadline and use `CloseUserStream` only when that key is no longer needed.
The [Options user stream guide](https://developers.binance.com/en/docs/products/derivatives-trading-options/user-data-streams)
distinguishes a connection's 24-hour lifetime from key expiry. After delivering
`listenKeyExpired`, the SDK returns `ErrListenKeyExpired` and closes locally;
the server need not disconnect. A normal socket close returns nil, a canceled
context returns its error, and neither invalidates the key. No reconnection,
renewal or account operation runs implicitly.

The transport, heartbeat, cancellation, expiry and key lifecycle fixtures
use localhost only; they do not verify account permissions or live payloads.
