# Portfolio Account

Implements the nine signed REST operations in the [Portfolio Account OpenAPI schema](https://developers.binance.info/en/docs/catalog/vip-and-institutional-portfolio-account/api/rest-api/1.0.0/schema.yaml), covering trading-team and investor APIs. This is separate from Portfolio Margin.

Portfolio account IDs are numeric on the basic/NAV/history trading-team routes and strings on the API-sharing routes, as specified by Binance. The investor endpoints use string portfolio IDs and require authorized access. The test suite sends all nine requests to a local HTTP fixture; it does not change any real sharing settings.
