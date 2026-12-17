# Binance Fiat queries

This package implements all three GET operations in the official Fiat REST API:

| Operation | Endpoint |
| --- | --- |
| `GetDepositWithdrawHistory` | `GET /sapi/v1/fiat/orders` |
| `GetPaymentsHistory` | `GET /sapi/v1/fiat/payments` |
| `GetOrderDetail` | `GET /sapi/v1/fiat/get-order-detail` |

These signed calls require a Binance API key with access to the relevant user data.
Set the receive window using the shared Binance client's `TimeOffset` field, which
the shared transport sends as `recvWindow` in milliseconds when nonzero.
The Fiat deposit and withdrawal initiation endpoints are not included.

Sources: [Binance Fiat API catalog](https://developers.binance.com/en/docs/catalog/investment-and-services-fiat/api/rest-api/~)
and [official Binance Go client Fiat v1.9.0 schemas](https://github.com/binance/binance-connector-go/tree/8c1e188e78f87d0100680fbc8cac6d5ad5afd706/clients/fiat/src/restapi).
