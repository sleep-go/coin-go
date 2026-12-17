package options

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance/internal/derivtest"
)

// Options Connect specifies 200 per socket, not the futures limit. Use the
// per-channel catalog for the suffixes, not the generic Connect examples.
func TestOptionsCombinedRouteLimits(t *testing.T) {
	for _, tc := range []struct {
		route, pattern, payload string
		open                    func(MarketStreams, context.Context, []string, func(CombinedMarketEvent) error) error
	}{
		{"/public", "btc-270123-%d-c@optionTrade", `{"e":"trade","p":"210.5000","t":9007199254740993}`, MarketStreams.CombinedPublic},
		{"/market", "btc-270123-%d-c@kline_1m", `{"e":"kline","k":{"i":"1m","c":"210.5000"}}`, MarketStreams.CombinedMarket},
	} {
		t.Run(strings.TrimPrefix(tc.route, "/"), func(t *testing.T) {
			if got := (MarketStreams{}).baseURL(tc.route); got != "wss://fstream.binance.com"+tc.route {
				t.Fatalf("default host and route: %q", got)
			}
			names := make([]string, 200)
			for i := range names {
				names[i] = fmt.Sprintf(tc.pattern, 100000+i)
			}
			last := names[len(names)-1]
			derivtest.CheckStream(t, tc.route+"/stream?streams="+strings.Join(names, "/"),
				fmt.Sprintf(`{"stream":%q,"data":%s}`, last, tc.payload),
				func(ctx context.Context, base string, handle func(CombinedMarketEvent) error) error {
					return tc.open(MarketStreams{BaseURL: base + "/"}, ctx, names, handle)
				},
				func(e CombinedMarketEvent) bool {
					return e.Stream == last && string(e.Data) == tc.payload
				})

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Error("out-of-bounds subscription reached handshake")
				w.WriteHeader(http.StatusBadRequest)
			}))
			defer server.Close()
			client := MarketStreams{BaseURL: "ws" + strings.TrimPrefix(server.URL, "http")}
			for _, invalid := range [][]string{nil, append(names, fmt.Sprintf(tc.pattern, 100200))} {
				if err := tc.open(client, context.Background(), invalid, func(CombinedMarketEvent) error { return nil }); err == nil {
					t.Errorf("accepted %d names", len(invalid))
				}
			}
		})
	}
}
