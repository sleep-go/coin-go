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

## Tokenized-asset conversion queries

The official [HK Stocks Trading REST API 1.0.0 schema](https://developers.binance.info/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/1.0.0/schema.yaml)
(OpenAPI 3.0.2, SHA-256
`173d8f842359142322ca8d1121b86fc14e5de1eb183c29379ee084eb71c31e4d`)
documents both operations on the Spot REST host. Supply a configured REST
client with an HK-enabled API key and signing key. The SDK provides
`X-MBX-APIKEY`, a signed timestamp, and optional recvWindow through that
client. Both endpoints return top-level JSON, not a data envelope.

| Method | Signed GET path |
| --- | --- |
| ConvertStatus | `/sapi/v1/equity-hk/tokenized/convert-status` |
| ConvertHistory | `/sapi/v1/equity-hk/tokenized/history` |

Status requires MINT/REDEEM and exactly one of the two transaction identifiers.
History is one descending-ID page at a time. Pass the previous page's
`NextLastID` as `FromID` when `HasMore` is true. Nullable amounts/cursors
are represented as nil when absent or null. Amounts stay decimal strings;
IDs and cursors are int64. Tests use synthetic credentials on loopback only.
These methods never mint, redeem, or poll automatically.

## Current open orders

`OpenOrders(ctx, client)` performs a signed
[USER_DATA GET](https://developers.binance.com/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api/trade#current-open-orders)
to `/sapi/v1/equity-hk/order/open-orders`. The client supplies credentials
and signing parameters; the endpoint takes no business parameters. It returns
a top-level array of the caller's unfinished orders. Prices, quantities, and
amounts retain their exact decimal strings; limit price and session can be
absent or null. `FilledNotional` is in HKD and `TotalCost` is in USDC,
including fees.

Use the snapshot to reconcile active orders after an order-stream interruption.
It cannot tell you which orders became terminal during that interruption.
