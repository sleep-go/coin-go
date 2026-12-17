# Binance Options market streams

Use `options.MarketStreams{}` without credentials. Each callback method serves one
connection and returns when the server closes normally, the context is canceled,
or an error occurs. The connection is capped at 24 hours, and you can use a
shorter context deadline. Handlers run synchronously; return an error to stop
processing. There is no automatic reconnect or local order-book reconstruction.

- `/public`: trade, book ticker, incremental and partial depth, 24-hour ticker.
- `/market`: index price, candles, option mark price with implied volatility and
  greeks, newly listed contracts, open interest.
  `MarketStreams.Klines` accepts the 13 intervals in the
  [WebSocket candle contract](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/ws-streams/market#kline-candlestick-streams);
  `8h` and `1M` are documented on the distinct REST candle endpoint.
- `CombinedPublic` and `CombinedMarket` multiplex named streams on their
  respective routes, returning the stream name and event JSON.

See the official [connection guide](https://developers.binance.com/en/docs/products/derivatives-trading-options/websocket-market-streams/Connect),
[public catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/ws-streams/public),
and [market catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/ws-streams/market).

## Live subscription controls

Use `(options.MarketStreams{}).OpenSubscriptions(ctx, options.PublicRoute)`
or `options.MarketRoute` for an initially empty combined connection. Defer
`session.Close()` and drain `session.Events()` continuously. Use the catalog's
wire names (e.g. `btc-270123-126000-c@optionTrade` on public,
`btcusdt@optionMarkPrice` on market). Decode `event.Data` with `json.Unmarshal`
into `options.TradeEvent` or `[]options.MarkPriceEvent`, respectively.
`event.Stream` is empty in raw mode.

`Subscribe`, `Unsubscribe`, `Subscriptions`, `SetCombined` and `Combined` are
[serialized commands](https://developers.binance.com/en/docs/products/derivatives-trading-options/websocket-market-streams/Live-Subscribing-Unsubscribing-to-streams)
with separate contexts and numeric IDs. Acknowledgments do not enter the
event queue. Use deadlines: canceling an in-flight command closes the session
because the server may have applied it. The client enforces 200 active streams
per connection; callers must respect the 10 incoming messages/second server
limit. Automatic ping responses are enabled. Check `session.Err()` after
the event channel closes, including for `ErrSubscriptionOverflow` if the
256-event buffer filled. No retry or subscription replay occurs.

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
