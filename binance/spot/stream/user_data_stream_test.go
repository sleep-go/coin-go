package stream_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/spot/stream"
	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error { b.closed = true; return nil }

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLegacyListenKeyResponses(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, status := range []int{200, 204, 400} {
			payload := map[int]string{200: "{}", 204: "", 400: `{"code":-1125,"msg":"invalid listen key"}`}[status]
			b := &trackedBody{Reader: strings.NewReader(payload)}
			c := binance.NewClient("fixture", "", "https://example.invalid")
			c.HTTPClient = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
				if r.Method != method || r.URL.Query().Get("listenKey") != "test" {
					t.Errorf("wrong request: %v", r.URL)
				}
				return &http.Response{StatusCode: status, Body: b}, nil
			})}
			req := stream.NewUserDataStream(c).SetListenKey("test")
			call := req.CallUpdate
			if method == http.MethodDelete {
				call = req.CallDelete
			}
			err := call(context.Background())
			var apiErr *apierrors.Error
			if status == 400 && (!errors.As(err, &apiErr) || apiErr.Code != -1125) || status < 300 && err != nil || !b.closed {
				t.Errorf("%s %d: got %v closed=%v", method, status, err, b.closed)
			}
		}
	}
}
