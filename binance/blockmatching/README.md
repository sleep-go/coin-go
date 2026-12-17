# Spot Block Matching

Implements all seven REST operations listed in the [Binance Spot Block Matching API reference](https://developers.binance.info/en/docs/catalog/vip-and-institutional-spot-block-matching/api/rest-api), using the shared Spot REST client's signer and transport.

The API reference and current [machine-readable index](https://developers.binance.com/en/docs/llms.txt) specify GET for open orders and order history. The 2025 release announcement and changelog list POST for those two routes. This package follows the present API reference and does not automatically fall back to POST. Verify live compatibility on an authorized account before deploying.

All seven routes are signed. POST fields are sent as URL-encoded form data; the settlement key stays out of the request URL. Do not log responses containing the settlement key. A failed or timed-out trade response does not prove that an order failed: reconcile status rather than resubmitting automatically. Tests use an HTTP fixture; they do not contact Binance, submit orders, or verify account permissions.
