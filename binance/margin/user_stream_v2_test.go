package margin_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/margin"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

func TestUserDataStreamV2(t *testing.T) {
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method || r.URL.Path != "/sapi/v2/margin/listen-key" || r.URL.RawQuery != "" || r.ContentLength != 0 || r.Header.Get("X-MBX-APIKEY") != "fixture-key" {
					t.Errorf("unexpected v2 lifecycle wire: %s %s", r.Method, r.URL)
				}
				if method == http.MethodPost {
					fmt.Fprint(w, `{"listenKey":"fixture/key"}`)
				}
			}))
			defer s.Close()
			c := binance.NewClient("fixture-key", "", s.URL)
			ctx := context.Background()
			switch method {
			case http.MethodPost:
				out, err := margin.StartUserDataStreamV2(ctx, c)
				if err != nil || out.ListenKey != "fixture/key" || out.StreamURL() != "wss://fstream.binance.com/private/ws/fixture%2Fkey" {
					t.Fatalf("start: %+v %v", out, err)
				}
				if strings.Contains(fmt.Sprintf("%#v %v", out, out), out.ListenKey) {
					t.Error("fmt exposed a listen key")
				}
			case http.MethodPut:
				if err := margin.KeepaliveUserDataStreamV2(ctx, c); err != nil {
					t.Fatal(err)
				}
			case http.MethodDelete:
				if err := margin.CloseUserDataStreamV2(ctx, c); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestUserDataStreamV2Errors(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			fmt.Fprint(w, `{"listenKey":""}`)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"code":-1125,"msg":"This listenKey does not exist."}`)
	}))
	defer s.Close()
	ctx := context.Background()
	c := binance.NewClient("fixture-key", "", s.URL)
	if _, err := margin.StartUserDataStreamV2(ctx, c); err == nil {
		t.Error("accepted missing listen key")
	}
	var apiErr *apierrors.Error
	if err := margin.KeepaliveUserDataStreamV2(ctx, c); !errors.As(err, &apiErr) || apiErr.Code != -1125 {
		t.Fatalf("expected typed API error, got %v", err)
	}
}
