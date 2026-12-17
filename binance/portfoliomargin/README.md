# Binance Portfolio Margin

The collateral operations use the Spot SAPI host (default client base URL).
The retail tier endpoints and asset index require an API key but do not sign;
Portfolio Margin Pro tiered rates require a configured signer. All precision-sensitive
values are kept as strings. The legacy flat rate remains available for callers
that need it; use the tiered endpoint for current retail Portfolio Margin.

See the [official market data API](https://developers.binance.com/en/docs/catalog/advanced-trading-derivatives-trading-portfolio-margin-pro/api/rest-api/market-data).
Reproduce the signed and unsigned HTTP contracts with `go test ./binance/portfoliomargin`;
the tests use fake keys and loopback only.
