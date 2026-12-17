package ticker

// RESTOptions specifies optional filters for the five public Spot REST ticker
// queries. These options do not affect any WebSocket subscriptions.
type RESTOptions struct {
	// SymbolStatus restricts the query to symbols with the given trading
	// status, for example TRADING. Leave it empty to omit the filter.
	SymbolStatus string
}
