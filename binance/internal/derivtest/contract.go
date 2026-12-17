// Package derivtest checks generated bindings against the checked-in REST manifests.
// Reflection is confined to test code; no network requests are made.
package derivtest

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
)

type operation struct {
	Name, Path, Method, Auth string
	Params                   map[string]any
	Result                   any
}
type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Check exercises the Go methods, including encoding of explicitly set
// optional values. The generated fixtures validate structure, not business rules.
func Check(t *testing.T, product string, client any, c *binance.Client) {
	t.Helper()
	b, err := os.ReadFile("../internal/derivgen/" + product + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var ops []operation
	if err := json.Unmarshal(b, &ops); err != nil {
		t.Fatal(err)
	}
	for _, op := range ops {
		t.Run(op.Name, func(t *testing.T) {
			method := reflect.ValueOf(client).MethodByName(op.Name)
			if !method.IsValid() {
				t.Fatal("missing SDK method")
			}
			args := []reflect.Value{reflect.ValueOf(context.Background())}
			want := url.Values{}
			if len(op.Params) > 0 {
				input := reflect.New(method.Type().In(1))
				sample := fixture(op.Params).(map[string]any)
				raw, err := json.Marshal(sample)
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(raw, input.Interface()); err != nil {
					t.Fatal(err)
				}
				args = append(args, input.Elem())
				for key, val := range sample {
					switch val.(type) {
					case []any:
						raw, err := json.Marshal(val)
						if err != nil {
							t.Fatal(err)
						}
						want.Set(key, string(raw))
					default:
						want.Set(key, fmt.Sprint(val))
					}
				}
			}
			calls := 0
			c.HTTPClient = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.Path != op.Path || r.Method != op.Method {
					t.Errorf("unexpected route: %s %s", r.Method, r.URL.Path)
				}
				if (r.Header.Get("X-MBX-APIKEY") == "fixture") != (op.Auth != "public") {
					t.Error("wrong API key policy")
				}
				q := r.URL.Query()
				if op.Auth == "signed" {
					sig := q.Get("signature")
					q.Del("signature")
					if q.Get("timestamp") == "" {
						t.Error("timestamp absent")
					}
					mac := hmac.New(sha256.New, []byte("not-a-key"))
					mac.Write([]byte(q.Encode()))
					if sig != hex.EncodeToString(mac.Sum(nil)) {
						t.Error("signature mismatch")
					}
					q.Del("timestamp")
				}
				for k, vals := range want {
					if strings.HasPrefix(vals[0], "[") {
						var actual, expected any
						if json.Unmarshal([]byte(q.Get(k)), &actual) != nil || json.Unmarshal([]byte(vals[0]), &expected) != nil || !reflect.DeepEqual(actual, expected) {
							t.Errorf("array mismatch: %s", k)
						}
						q.Del(k)
						want.Del(k)
					}
				}
				if q.Encode() != want.Encode() {
					t.Errorf("query %v; want %v", q, want)
				}
				data, err := json.Marshal(fixture(op.Result))
				if err != nil {
					t.Fatal(err)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})}
			result := method.Call(args)
			if !result[1].IsNil() {
				t.Fatalf("unexpected error: %v", result[1].Interface())
			}
			if calls != 1 {
				t.Fatalf("sent %d requests", calls)
			}
		})
	}
}

func fixture(shape any) any {
	switch v := shape.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, f := range v {
			out[k] = fixture(f)
		}
		return out
	case []any:
		return []any{fixture(v[0])}
	case string:
		switch strings.TrimSuffix(v, "!") {
		case "int64":
			return 17
		case "json.Number":
			return 1.25
		case "bool":
			return false
		case "[]int64":
			return []any{1, 2}
		case "[]string":
			return []any{"one", "two"}
		case "[]Candle":
			return []any{[]any{1, "2", "3", "1", "2", "0", 2, "0", 1, "0", "0", "0"}}
		case "[][2]string":
			return []any{[]any{"10.00", "1.00"}}
		case "decimal":
			return "1.00000001"
		}
	}
	return "fixture"
}
