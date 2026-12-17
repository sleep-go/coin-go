# HK Stocks

The native package provides four REST market queries and a read-only receiver
for the shared [order-report push stream](https://developers.binance.me/en/docs/products/hk-stocks/websocket-streams-general-info).
Supply an existing HK Stocks listen key. This package does not create or renew
it, sign the account disclaimer, submit or cancel orders, or authenticate the
separate market data stream.

The receiver reads the documented raw `orderReportV3` channel and forwards only
`hk_equity` reports. Asset names remain opaque (bare tickers and prefixed asset
codes are both valid). Raw decimal and ID representations are retained; missing
and null odd-lot flags both mean unknown. A listen key is not the HK market
data JWT. Pushed order changes are best effort and do not replace reconciliation
with REST after a disconnect. Tests use localhost only and verify neither
account permissions nor external delivery.
