# Spot SBE market streams

Use the API key **identifier** associated with an Ed25519 key. No private key,
signature, timestamp, or trading permission is needed. Dial connects directly
to `wss://stream-sbe.binance.com` (verified TLS, no redirects or proxy).
Keep draining events; a private reader handles pings and replies. Example inside a function
returning `error`, with a caller-owned lifetime context `ctx`:

```go
// import "github.com/sleep-go/coin-go/binance/spot/sbe"
c, err := sbe.Dial(ctx, "REPLACE_WITH_API_KEY_ID", "BTCUSDT@bestBidAsk", "BTCUSDT@trade")
if err != nil { return err }
defer c.Close()
for {
    event, err := c.Read()
    if err != nil { return err }
    switch {
    case event.Shutdown != nil:
        return errors.New("replace SBE connection")
    case event.BestBidAsk != nil:
        fmt.Println(event.BestBidAsk.BidPrice)
    case event.Trades != nil:
        fmt.Println(event.Trades.Symbol)
    case event.Control != nil:
        return errors.New("unexpected JSON control response")
    }
}
```

Symbols accept letters and digits. Also available: `@depth` (diff) and
`@depth20` (snapshot). No automatic reconnect or
order book synchronization. Plan to replace connections within 24 hours.

Tested with fake keys on loopback TLS only. For both URL forms the reader
expects one raw schema 1/version 0 payload per binary message, identified by
template and symbol. The [stream specification](https://github.com/binance/binance-spot-api-docs/blob/bbc11e79619c2f8e864e20f03222d67992ebcce2/sbe-market-data-streams.md)
documents binary SBE events but does not show a combined-stream wire capture.
Alternate envelopes and batching are not supported; live framing is unverified.

## Live controls

Call `Subscribe(ctx, names...)`, `Unsubscribe(ctx, names...)`, or
`ListSubscriptions(ctx)` on an open connection. Only the symbol is lowercased
and case-sensitive stream suffixes are unchanged. Lists report the venue's
reply; a list overlapping an update has no ordering guarantee. Concurrent
commands affecting the same stream are rejected locally. The limit of 1024
counts confirmed subscriptions and pending additions; a pending removal
does not free up capacity.

The reader routes command replies separately from market events. Drain
`Read` promptly: if the 16-event queue fills, the connection closes with
`ErrEventOverflow`. Shutdown delivers an event (if queue capacity permits),
closes the connection and releases pending commands.

Commands wait at most 10 seconds (or the caller's earlier deadline). If an
active command is canceled before its acknowledgment, the SDK closes the
connection and reports `ErrOutcomeUnknown`: the server may already have
applied the request. Reconnect with the desired subscriptions; do not assume
that cancellation rolled back the request. The SDK does not rate-limit
outgoing controls. Pace your calls so control messages **plus automatic
PONGs** stay within five messages per second.
