# Derivatives REST generator

Run `python3 binance/internal/derivgen/generate.py` from the repository root (only Python 3 and gofmt required), then run `go test ./binance/coinm ./binance/options` for the installed products. Do not edit generated Go files directly.

Sources: Binance's [COIN-M](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/rest-api/market-data) and [Options](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-options/api/rest-api/market-data) REST reference, 2026-12-17. Each record's section is the sibling page slug. HTTP method and path identify the operation within that page. The checked-in manifests record wire fields and response shapes, not example values or credentials. Reconcile updates with the reference manually; generation makes no network requests.

Input `!` indicates a required parameter. Optional integers and booleans use pointers to distinguish zero and false from omission. Decimal request values are strings. JSON arrays are passed as a single form parameter. API-key-only and signed requests are distinct; the shared Binance client owns the clock, receive window, signing and transport. The generator does not implement exchange-side business validation (e.g. tick size, account permissions or order-dependent combinations). No orders, downloads or other API calls are made by the generator or by the default tests.

Contract fixtures check representative decoding and error handling. The generated route tests check request metadata and auth against the manifests, not live availability. Separate WebSocket methods and push subscriptions are not part of these REST manifests.
