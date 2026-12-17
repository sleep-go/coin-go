# Binance OMS Toolkit

The package covers 15 signed attribution and reporting reads for Spot, Futures
and Portfolio Margin. Use the endpoint family's base URL and the applicable
partner or end-user credential. COIN-M attribution/reporting uses the
`/fapi/v1/apiReferral/` routes with `type=2`, not the `dapi` host. For regular
USD-M income history, use the existing Futures account operation; it is not
duplicated here.

## Fast API status

`GET /v1/api-key/user-status` is separate from the signed OMS routes. Its
[API reference](https://developers.binance.info/en/docs/catalog/vip-and-institutional-oms/api/rest-api/fast-api#get-user-status)
specifies an OAuth Bearer token and generates a request to
`https://api.binance.com/v1/api-key/user-status`. Binance's
[Fast API environment guide](https://developers.binance.info/en/docs/products/oms/Fast-API/base-urls)
instead lists `https://www.binanceapis.com/oauth-api` as the production base,
and the [integration guide](https://developers.binance.info/en/docs/products/oms/integration-guide)
lists the same base and the `/v1/api-key/user-status` path. The REST 1.0.0
schema contains no operation-specific server override.

The operation uses the dedicated Fast API product guide for routing and the REST
schema for its Bearer header and response. `FastUserStatus(ctx, accessToken)`
uses only the Fast API production endpoint. It does not follow redirects, fall
back to the catalog host, perform OAuth login or create API keys. The caller
must obtain an access token for the account-status scope.

All package tests use offline fixtures and do not confirm partner permissions
or live account access.
