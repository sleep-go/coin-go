# Spot and Futures acceptance

This record distinguishes matching an official inventory, exercising a local fixture, and reaching a Binance non-production environment. None of these counts implies complete validation of every parameter or authenticated exchange behavior.

| Surface | Inventory evidence | Independent offline checks | External evidence |
| --- | --- | --- | --- |
| Spot REST | 47/47 current documented method/path pairs in the pinned Spot Markdown (retired OCO excluded) | Public ping, clock, exchange rules, book and candle data; HMAC account/balance/fills; nonmatching `order/test` with/without commission calculation; typed filter rejection. `exchangeInfo` filters and newer capability flags have additional fixtures. | Public Testnet ping/time/exchangeInfo/depth passed with no API key. |
| Spot JSON WebSocket API and streams | Native queries plus keep-priority amend, OPO and OPOCO; see [Spot WebSocket scope](spot-ws-acceptance.md) for the remaining transport gaps. | Ed25519 signature, subscription ID zero, ping/pong, private event demultiplexing, pending response and terminal server shutdown; native market controls, typed decoded market data, and server-reported lists before and after unsubscribe. | Public Testnet JSON WebSocket API ping/time passed anonymously in an earlier batch. Dynamic market-stream delivery was checked on localhost only; no authenticated session or account permissions were validated. |
| USD-M Futures REST | 95/95 method/path pairs in the pinned Go connector REST inventories including Convert; deprecated legacy routes are not counted. | Time/order book, independent HMAC and decimal/ID precision, balances and positions, success and API error paths for nonmatching `order/test`. | Public Demo time and depth passed with no API key. Authenticated Demo account-read is separately gated and was not run. |
| USD-M JSON WebSocket API and streams | 21 native API request/session bindings; typed public and private event paths, fixed combined subscriptions, and five native dynamic market-stream controls. | JSON types, HMAC/Ed25519, routing, ping/pong, cancellation and listen-key expiry; separate dynamic fixtures cover routed raw streams, reply order, limits, and heartbeat. A mixed futures ticker fixture checks pair symbol, product discriminator and decimal precision. | No external authenticated session, mutable order or fund movement tested. |
| COIN-M REST | 70/70 method/path and exposed request parameter names match the pinned official Go connector (transport signing fields excluded). | Independent public depth, API-key historical trades and listen-key, signed balances, order query, simulated order operations, status/precision and no hidden retry. | Public Testnet ping/time/exchangeInfo passed without credentials. |
| COIN-M JSON WebSocket API and streams | 12 native WS RPC methods in the pinned official client; 19 public market topic families plus the published all-symbol mark stream. | Exact method/JSON types, signed order mock, API-key-only lifecycle, public stream routing, fixed 1,024-name boundary, and mixed-market ticker and mark-price payloads, and private ordered event forwarding, expiry, cancellation and key redaction on localhost. | No authenticated COIN-M or production sessions were used. |

## How to reproduce

Offline (Go 1.26 or later for the optional adapter; no exchange calls):

```sh
tools/binance-acceptance/offline.sh
```

This runs the root and optional modules separately (race tests and vet), and runs the
integration-tagged test packages with all external opt-ins and Demo credentials
unset, even if they were exported by the caller. Go may still download toolchains
or modules on a cold cache. To test the root module on the minimum supported Go
version, run `GOTOOLCHAIN=go1.25.0 go test -count=1 ./...` separately. Use the pinned docs from the [source inventory](binance-sources.md) to reproduce static route counts. For Spot, `python3 -B tools/binance-catalog/spot_rest.py <pinned-rest-api.md>` verifies the method/path set.

Credential-free public smoke is optional and allows no new order, cancellation, amendment, or private account query:

```sh
COIN_GO_SPOT_TESTNET_READONLY=1 go test -tags integration ./binance_test/spot -run '^(TestSpotPublicTestnet|TestSpotPublicWebSocketTestnet)$' -count=1
BINANCE_FUTURES_DEMO_SMOKE=1 go test -tags integration ./binance_test/futures -run '^TestDemoMarketData$' -count=1
COIN_GO_COINM_TESTNET_READONLY=1 go test -tags integration ./binance_test/coinm -run '^TestCoinMPublicTestnet$' -count=1
```

Authenticated USD-M account reads are not part of the smoke above. They explicitly require Demo-only keys and a separate opt-in; legacy environment variables are not reused. Missing access, real credential/signature permutations, live order scenarios, and full FIX/SBE acceptance remain separate work. There is no automatic switch to production when test infrastructure is unavailable.

Binance's COIN-M WebSocket examples disagree on order quantity wire types. The native `order.place` follows the documented numeric JSON frame using exact decimal text for the number and HMAC; prices stay strings. This does not settle the conflicting modify/algo samples or imply authenticated Testnet verification.

## Protocol boundaries

- **Spot JSON market-stream controls, JSON WebSocket API and SBE are different transports.**
  Successful JSON WebSocket API ping/time is not a check for dynamic market subscriptions
  on the stream host, nor for decoding SBE. Binance documents
  [SBE market streams](https://github.com/binance/binance-spot-api-docs/blob/master/sbe-market-data-streams.md)
  with an Ed25519 key sent in the handshake, JSON subscription/control frames, and binary
  data with a distinct schema and microsecond timestamps. SBE market streaming, REST SBE,
  and WebSocket API SBE are not covered by this acceptance.
- **FIX is a separate TLS session protocol.** Binance's
  [FIX documentation](https://github.com/binance/binance-spot-api-docs/blob/master/fix-api.md)
  separates Market Data, Drop Copy, and Order Entry. Even Market Data needs an Ed25519
  key with an appropriate FIX permission. FIX framing, logon, and session recovery are
  not implemented or accepted here; passing REST or WebSocket fixtures does not cover them.

- **COIN-M and Options:** Native Options offers both fixed URL subscriptions and
  five dynamic controls on either public route. The native COIN-M package uses
  fixed URL subscriptions; the optional adapter presents COIN-M subscribe,
  unsubscribe and list, without resolving actual server compatibility. The
  [COIN-M product guide](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/websocket-market-streams/Live-Subscribing-Unsubscribing-to-streams)
  uses numeric request IDs; the
  [COIN-M catalog](https://developers.binance.com/en/docs/catalog/core-trading-derivatives-trading-coin-m-futures/api/ws-streams)
  shows string IDs. No server conclusion is inferred from the local fixed-route
  fixtures. Options public and market controls use their own routes, not the COIN-M host.
  The [Options public connection guide](https://developers.binance.com/en/docs/products/derivatives-trading-options/websocket-market-streams/Connect)
  documents a 200-stream limit; loopback verifies that boundary for fixed and dynamic subscriptions, reply handling, and delivery of market frames distinct from control replies.
  Native Options private push uses the distinct
  [private route](https://developers.binance.com/en/docs/products/derivatives-trading-options/user-data-streams)
  and the Options REST key lifecycle. Local tests cover the wrapped account event and
  distinguish key expiry from socket disconnection. There is no authenticated venue result.

- **Merged USD-M and COIN-M public tickers:** The
  [architecture notice](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/Important-CM-UM-Integration-Notice)
  describes mixed all-market payloads. Do not classify batches by connection host
  alone: use `st` where supplied (`1` for USD-M, `2` for COIN-M). The USD-M
  `AllTickers` fixture also checks the `ps` pair alongside the full contract symbol.

### USD-M / COIN-M shared architecture

The [migration notice, sections A and C](https://developers.binance.com/en/docs/products/derivatives-trading-coin-futures/Important-CM-UM-Integration-Notice)
documents a shared account position-mode setting and shared exchange-side IP
and order limits. Separate SDK clients do not give an application independent
budgets or positions. Reading position mode is distinct from changing it.

REST and WebSocket write acknowledgements may omit fill price and cumulative
amounts. Treat missing values as unavailable, not as proof of a zero-price fill.
Read the order or its trades for execution details. A loopback USD-M fixture
verifies the acknowledgement and subsequent order query separately, including
large IDs and decimal precision. The public USD-M `/fapi/v1/assetIndex` route
is unchanged; another fixture verifies a mixed response and a filtered COIN-M
settlement-asset lookup. Neither fixture contacted Binance or modified position
mode, and the acknowledgement is not a record of an actual order.
