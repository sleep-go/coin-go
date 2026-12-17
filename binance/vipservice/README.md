# VIP Service

This package implements the **10 signed GET operations** in the [official VIP Service REST API OpenAPI 1.0.0](https://developers.binance.info/en/docs/catalog/vip-and-institutional-vip-service/api/rest-api/1.0.0/schema.yaml) (schema SHA-256: `f1417251bf262f8b17cd900b226fcd766defe68591ab8b900e9ba10ba0e9447d`).

It includes Futures IP whitelist queries, both IP and user-order rate-limit listings and pagination, compliance notice details, all three liquidity reports, and symbol commissions. It does not include the two whitelist write operations (add and remove). Those operations describe an IP-address array but do not provide a multi-value wire example to confirm gateway behavior.

Authenticated access depends on the Binance account's permissions. Compliance and commission results are decoded directly; other queries unwrap the VIP status/data response. Monetary values are preserved as decimal strings or JSON numbers rather than binary floats. All requests in the tests go to a local fixture.
