package wsapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func requireSignature(t *testing.T, r fixtureRequest) {
	t.Helper()
	if string(r.Params["apiKey"]) != `"fixture-key"` || len(r.Params["timestamp"]) == 0 {
		t.Error("missing API key/timestamp")
	}
	var keys []string
	for k := range r.Params {
		if k != "signature" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var parts []string
	for _, k := range keys {
		v := r.Params[k]
		value := string(v)
		if v[0] == '"' {
			if err := json.Unmarshal(v, &value); err != nil {
				t.Error(err)
			}
		}
		parts = append(parts, k+"="+value)
	}
	mac := hmac.New(sha256.New, []byte("fixture-secret"))
	mac.Write([]byte(strings.Join(parts, "&")))
	var signature string
	if err := json.Unmarshal(r.Params["signature"], &signature); err != nil || signature != hex.EncodeToString(mac.Sum(nil)) {
		t.Error("invalid HMAC")
	}
}

func TestAccountAndStreamMethods(t *testing.T) {
	want := []string{"v2/account.status", "account.status", "v2/account.balance", "account.balance", "v2/account.position", "account.position", "userDataStream.start", "userDataStream.ping", "userDataStream.stop"}
	seen := make(chan string, len(want))
	c, ctx := loopback(t, func(r fixtureRequest) string {
		seen <- r.Method
		switch r.Method {
		case "userDataStream.start", "userDataStream.ping", "userDataStream.stop":
			if len(r.Params) != 1 || string(r.Params["apiKey"]) != `"fixture-key"` {
				t.Error("expected API-key only")
			}
			return `{"id":"$id","status":200,"result":{"listenKey":"fixture"}}`
		default:
			requireSignature(t, r)
			if r.Method == "v2/account.position" && string(r.Params["symbol"]) != `"BTCUSDT"` {
				t.Errorf("position symbol missing")
			}
			if r.Method == "account.position" && r.Params["symbol"] != nil {
				t.Error("empty symbol must be omitted")
			}
			if strings.HasSuffix(r.Method, ".status") {
				return `{"id":"$id","status":200,"result":{"totalWalletBalance":"0.00000001"}}`
			}
			return `{"id":"$id","status":200,"result":[]}`
		}
	})
	if a, err := c.Account(ctx); err != nil || a.Result.TotalWalletBalance != "0.00000001" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := c.LegacyAccount(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Balances(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.LegacyBalances(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Positions(ctx, "BTCUSDT"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.LegacyPositions(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if a, err := c.StartUserDataStream(ctx); err != nil || a.Result.ListenKey != "fixture" {
		t.Fatalf("%+v %v", a, err)
	}
	if _, err := c.PingUserDataStream(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := c.StopUserDataStream(ctx); err != nil {
		t.Fatal(err)
	}
	for _, m := range want {
		select {
		case got := <-seen:
			if got != m {
				t.Errorf("method=%s, want %s", got, m)
			}
		default:
			t.Fatalf("missing method %s", m)
		}
	}
}
