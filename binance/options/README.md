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
