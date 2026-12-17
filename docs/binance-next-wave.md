# Binance API coverage follow-up

This batch follows the [baseline coverage ledger](binance-coverage.md). Method counts are scoped to the named product and transport. They do not imply all protocol variants or live exchange verification.

| Product or change | Native additions | Source and coverage boundary |
| --- | --- | --- |
| Spot Block Matching | Seven REST operations | [Current API reference](https://developers.binance.info/en/docs/catalog/vip-and-institutional-spot-block-matching/api/rest-api). The historical announcement and current reference disagree on two reads; the SDK chooses the current GET contract and never tries the old route as a fallback. |
| VIP CAAS Markup | Ten fee-group and reporting REST operations | [Markup API](https://developers.binance.info/en/docs/catalog/vip-and-institutional-vip-caas/api/rest-api); not the separate full CAAS product. Form signing and query-only signing with JSON use distinct, locally tested modes. |
| HK stocks | Four REST market data operations | [Market data reference](https://developers.binance.me/en/docs/catalog/advanced-trading-hk-stocks-trading/api/rest-api); no account/order/stream claims. |
| OMS Toolkit | 13 Futures/Portfolio Margin and Spot attribution/reporting routes, read-only | [OMS Futures reference](https://developers.binance.info/en/docs/catalog/vip-and-institutional-oms/api/rest-api/futures); not all OMS endpoints or client-management operations. |
| Wallet Travel Rule | Five policy/directory lookups and four signed V1/V2 history queries | [Official pinned Go contract](https://github.com/binance/binance-connector-go/blob/d8eb5bacbdef8c8e007020577f41cbadf27128d0/clients/wallet/src/restapi/api_travel_rule.go); no questionnaire submissions or Travel Rule withdrawals in this batch. |
| Margin | 31 Trade REST methods covering orders, linked orders, liquidation/liability and low-latency key controls | [Margin Trade](https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/trade). Also supports separate legacy-token and V2 dedicated listen-key lifecycle routes. See the updated [Margin user-data API](https://developers.binance.com/en/docs/catalog/core-trading-margin-trading/api/rest-api/user-data-stream) for migrated accounts. Only offline fixtures; no real low-latency credentials. |
| USD-M | 21 request/response WebSocket bindings, fixed combined public streams and private listen-key delivery | Local JSON/signature/event fixtures, not verification of every wire field or live stream. The private stream requires WSS except on loopback. Dynamic subscription/multi-key connections are not covered by the fixed combined client. |
| Derivatives safety | COIN-M/Options required batch bounds and COIN-M amendment validation | Invalid local requests are rejected without transmission. |
| Native REST redirect policy | Signed and API-key-bearing requests return a redirect response instead of silently following it | Anonymous requests retain the caller's HTTP redirect configuration. |

Use a separate consumer account and the appropriate official environment for future integration testing. This batch only exercises local fixtures and doesn't contact Binance API servers or submit trades, transfers or withdrawals. Unverified long-tail specifications remain open rather than guessed.
