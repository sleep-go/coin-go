# Spot and Futures acceptance

This record distinguishes matching an official inventory, exercising a local fixture, and reaching a Binance non-production environment. None of these counts implies complete validation of every parameter or authenticated exchange behavior.

| Surface | Inventory evidence | Independent offline checks | External evidence |
| --- | --- | --- | --- |
| Spot REST | 47/47 current documented method/path pairs in the pinned Spot Markdown (retired OCO excluded) | Public ping, clock, exchange rules, book and candle data; HMAC account/balance/fills; nonmatching `order/test` with/without commission calculation; typed filter rejection. `exchangeInfo` filters and newer capability flags have additional fixtures. | Public Testnet ping/time/exchangeInfo/depth passed with no API key. |
| Spot JSON WebSocket API and streams | Native queries cover most common operations; see [Spot WebSocket scope](spot-ws-acceptance.md) for current delegated methods and FIX/SBE gaps. | Ed25519 signature, subscription ID zero, ping/pong, private event demultiplexing, pending response and terminal server shutdown; representative official adapter RPC and combined market streams. | Public Testnet JSON WebSocket ping/time also passed anonymously. It does not validate an authenticated session or account permissions. |
| USD-M Futures REST | 95/95 method/path pairs in the pinned Go connector REST inventories including Convert; deprecated legacy routes are not counted. | Time/order book, independent HMAC and decimal/ID precision, balances and positions, success and API error paths for nonmatching `order/test`. | Public Demo time and depth passed with no API key. Authenticated Demo account-read is separately gated and was not run. |
| USD-M JSON WebSocket API and streams | 21 native API request/session bindings; typed public and private event paths and fixed combined subscriptions. | JSON types, HMAC/Ed25519, routing, ping/pong, cancellation and listen-key expiry from the native fixtures. | No external authenticated session, mutable order or fund movement tested. |
| COIN-M REST | 70/70 method/path and exposed request parameter names match the pinned official Go connector (transport signing fields excluded). | Independent public depth, API-key historical trades and listen-key, signed balances, order query, simulated order operations, status/precision and no hidden retry. | Public Testnet ping/time/exchangeInfo passed without credentials. |
| COIN-M JSON WebSocket API and streams | 12 native WS RPC methods in the pinned official client; 19 public market topic families plus the published all-symbol mark stream. | Exact method/JSON types, signed order mock, API-key-only lifecycle, public stream routing, and private ordered event forwarding, expiry, cancellation and key redaction on localhost. | No authenticated COIN-M or production sessions were used. |

## How to reproduce

Offline (default, no exchange calls):

```sh
go test -race -count=1 ./...
go vet ./...
(cd binance/official && GOWORK=off go test -race -count=1 ./spot)
go test -tags integration ./binance_test/... ./trongrid
```

The tagged command above assumes no opt-in variables are set. It keeps legacy credential files and production endpoints out of the verification path. Use the pinned docs from the [source inventory](binance-sources.md) to reproduce static route counts. For Spot, `python3 -B tools/binance-catalog/spot_rest.py <pinned-rest-api.md>` verifies the method/path set.

Credential-free public smoke is optional and allows no new order, cancellation, amendment, or private account query:

```sh
COIN_GO_SPOT_TESTNET_READONLY=1 go test -tags integration ./binance_test/spot -run '^(TestSpotPublicTestnet|TestSpotPublicWebSocketTestnet)$' -count=1
BINANCE_FUTURES_DEMO_SMOKE=1 go test -tags integration ./binance_test/futures -run '^TestDemoMarketData$' -count=1
COIN_GO_COINM_TESTNET_READONLY=1 go test -tags integration ./binance_test/coinm -run '^TestCoinMPublicTestnet$' -count=1
```

Authenticated USD-M account reads are not part of the smoke above. They explicitly require Demo-only keys and a separate opt-in; legacy environment variables are not reused. Missing access, real credential/signature permutations, live order scenarios, and full FIX/SBE acceptance remain separate work. There is no automatic switch to production when test infrastructure is unavailable.

Binance's COIN-M WebSocket examples disagree on order quantity wire types. The native `order.place` follows the documented numeric JSON frame using exact decimal text for the number and HMAC; prices stay strings. This does not settle the conflicting modify/algo samples or imply authenticated Testnet verification.
