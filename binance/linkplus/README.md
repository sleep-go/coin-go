# Binance Link Plus read-only reports

[Link Plus REST API 1.0.0](https://developers.binance.info/en/docs/catalog/vip-and-institutional-link-plus/api/rest-api/~)
documents five signed GET operations. Supply the master account's configured
Binance REST client to `NewClient`. All paths below are relative to `/sapi/v1/vip/`.

| Method | GET path | Returned data |
| --- | --- | --- |
| Overview | link-plus/overview | Summary |
| Groups | link-plus/subgroups/detail | []Group |
| LiquidityOverview | liquidity-programs/subgroups/overview | []TierReport |
| Performance | liquidity-programs/subgroups/performance | []PerformanceReport |
| WeeklyResults | liquidity-programs/subgroups/weekly-result | []WeeklyReport |

The client signs the query including timestamp, optional recvWindow, and
each repeated groupId (e.g. `groupId=1001&groupId=1002`). Omit IDs for all
active groups or pass up to 50 positive IDs. For the last two calls, pass
a Unix millisecond date before the IDs, or zero for the server default.

Methods return the non-null `data` field of the documented success envelope
(`status: OK`, `code: "000000000"`); the descriptive `type` is ignored. Volumes,
rates and other decimal fields remain strings. Only the applicable stats and
rebate fields are populated for each program. Group details include account
email addresses; do not log raw responses.

No writes are implemented. Local fixtures verify HTTP requests and responses,
not live permissions or availability.
