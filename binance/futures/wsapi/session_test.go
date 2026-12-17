package wsapi

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestSessionAuthentication(t *testing.T) {
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c, ctx := loopback(t, func(r fixtureRequest) string {
		switch r.Method {
		case "session.logon":
			var value string
			if err := json.Unmarshal(r.Params["signature"], &value); err != nil {
				t.Error(err)
			}
			sig, err := base64.StdEncoding.DecodeString(value)
			data := "apiKey=fixture-key&timestamp=" + string(r.Params["timestamp"])
			if err != nil || !ed25519.Verify(pub, []byte(data), sig) {
				t.Error("invalid Ed25519 session signature")
			}
			return `{"id":"$id","status":200,"result":{"apiKey":"fixture-key","authorizedSince":1700000000000}}`
		case "session.status", "session.logout":
			if len(r.Params) != 0 {
				t.Error("session status and logout must not contain params")
			}
			return `{"id":"$id","status":200,"result":{"apiKey":null,"authorizedSince":null}}`
		default:
			t.Errorf("unexpected method: %s", r.Method)
			return `{"id":"$id","status":400}`
		}
	})
	if _, err := c.Logon(ctx); err == nil {
		t.Fatal("HMAC session logon accepted")
	}
	ed, err := NewEd25519("fixture-key", key, c.transport.BaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer ed.Close()
	clear(key)
	if a, err := ed.Logon(ctx); err != nil || a.Result.AuthorizedSince == nil {
		t.Fatalf("%+v %v", a, err)
	}
	if a, err := ed.SessionStatus(ctx); err != nil || a.Result.APIKey != nil {
		t.Fatalf("%+v %v", a, err)
	}
	if a, err := ed.Logout(ctx); err != nil || a.Result.AuthorizedSince != nil {
		t.Fatalf("%+v %v", a, err)
	}
}
