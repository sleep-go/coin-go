# Institutional Loan · read-only

The [official Institutional Loan schema, version 1.0.0](https://developers.binance.info/en/docs/catalog/advanced-trading-institutional-loan/api/rest-api/1.0.0/schema.yaml)
(SHA-256 `a9fc0349554c59f0688dbb82d1a7f9e129e8b3a1d6e83899cc78a130d4ea47db`, checked 2026-12-17)
lists eleven signed USER_DATA queries and five TRADE mutations. This package implements
the eleven queries only. It does not edit membership, close risk units, borrow,
repay or transfer assets.

Use a configured `*binance.Client` for the appropriate account. Risk-unit detail,
closed units, transaction, interest and liquidation history require credit-account
access, while active units and rebate balances need a parent account. For
`MaxBorrowable`, a parent must specify the group ID; a credit account can omit it.
The server enforces account roles. A nil or empty limit is not a zero balance.

The request filter for rebate records is numeric: pass nil for all, or a pointer
to `RebateAdd` to include the explicit zero. Responses use labels such as `ADD`.
Times are Unix milliseconds. Monetary values retain the schema's decimal strings or
JSON numbers; no conversion to float64 is performed.

Run `go test -race ./binance/institutionalloan` from the root. Local HTTP fixtures
verify methods, paths, signed queries, optional fields, precision and permission
errors, not live permissions or balances.
