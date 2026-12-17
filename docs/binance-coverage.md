# Binance SDK coverage

See [the pinned catalog and upstream inventory](binance-sources.md). Treat the following as separate evidence:

- **Route coverage:** the SDK exposes the documented operation, method and path.
- **Contract coverage:** an offline test verifies signing, input encoding, success and error decoding, or WebSocket subscription and delivery.
- **Live verification:** the exchange accepted an actual test request. This work does not include live verification, real orders, transfers or withdrawals.

## Native additions

| Module | In this branch | Coverage boundary |
| --- | --- | --- |
| Spot REST | Existing market/account/order APIs and six missing routes: amendments, relevant filters, keep-priority, OPO/OPOCO and historical block trades | All 47 current method/path pairs in the [pinned Spot REST reference](https://github.com/binance/binance-spot-api-docs/blob/bbc11e79619c2f8e864e20f03222d67992ebcce2/rest-api.md) have a corresponding native route; the retired legacy POST /api/v3/order/oco is not included. Route matching is not a claim that every optional parameter has been tested. |
| Spot WebSocket | JSON user-data session, signed subscription, unsubscribe, event routing and typed account/order events | Not a replacement for FIX or binary SBE. A handshake is not proof of delivery; the tests cover both. |
| USDⓈ-M | Signed V3 account, position risk and balance, plus public JSON book/ticker/mark-price streams | Additional market, trading, private WS and stream methods need separate reconciliation. |
| Convert | All nine Spot Convert REST routes in the pinned official Go connector, using exact decimal strings for amounts | Local signed/unsigned wire fixtures for all nine. No live conversion or cancellation. |
| Wallet / Margin | Signed Wallet asset and history queries; Margin account, ledger, fee, market and risk queries | Product support is partial. Account permissions, funds movement and all market/trading routes are not presumed complete. |
| Pay / C2C / Rebate | One signed transaction-history route in each product | Local mock verification only. These are history APIs, not payment or order execution SDKs. |

## Maintenance rules

1. Match each product separately; one authentication or WebSocket design does not fit all products. Keep root Go compatibility at 1.25.
2. Commit each tested product or independent capability separately. A product is only fully matched when REST methods, WS requests and streams reconcile against the source inventory. Record obsolete or unverifiable routes explicitly.
3. Use loopback fixtures by default. Signed fixtures use fake credentials. Running authenticated exchange integration requires an explicitly selected test environment and credentials; financial actions are never inferred from a request to implement an SDK.

To reproduce the Spot REST method/path count, download the linked pinned
`rest-api.md` and run `python3 -B tools/binance-catalog/spot_rest.py /path/to/rest-api.md`.
The checker deliberately excludes the retired OCO route and prints any
legacy routes still exposed by the SDK.
