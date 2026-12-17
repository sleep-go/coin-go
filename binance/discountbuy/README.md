# Discount Buy

All four operations from the [official Discount Buy OpenAPI](https://developers.binance.info/en/docs/catalog/investment-and-services-discount-buy/api/rest-api/1.0.0/schema.yaml). Product listing is unsigned. Holdings and positions use signed queries. Subscription signs the URL-encoded form, including the auth fields, as specified in the contract. The project and order IDs are encoded using the distinct types specified for listing and subscription; monetary values retain decimal precision.

Tests use a local HTTP fixture and do not make exchange requests or fund any subscription.
