package utils_test

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"

	apierrors "github.com/sleep-go/coin-go/pkg/errors"
	"github.com/sleep-go/coin-go/pkg/utils"
)

type trackedBody struct {
	*strings.Reader
	closes int
}

func (b *trackedBody) Close() error { b.closes++; return nil }

func TestParseHttpResponse(t *testing.T) {
	type payload struct{ Value int }
	for _, tt := range []struct {
		name      string
		status    int
		data      string
		wantValue int
		wantCode  int32
		wantMsg   string
	}{
		{"created", 201, `{"value":7}`, 7, 0, ""},
		{"array instead of value", 200, `{"value":[]}`, 0, 0, ""},
		{"null success", 200, "null", 0, 0, ""},
		{"extra object", 200, `{"value":7}{}`, 0, 0, ""},
		{"api error", 400, `{"code":-1021,"msg":"bad timestamp"}`, 0, -1021, "bad timestamp"},
		{"missing code", 429, `{"msg":"slow down"}`, 0, 429, "slow down"},
		{"missing fields", 502, `{}`, 0, 502, "Bad Gateway"},
		{"null error", 502, "null", 0, 502, "Bad Gateway"},
		{"not JSON", 502, "<html>", 0, 502, "Bad Gateway"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b := &trackedBody{Reader: strings.NewReader(tt.data)}
			got, err := utils.ParseHttpResponse[*payload](&http.Response{StatusCode: tt.status, Status: http.StatusText(tt.status), Body: b})
			if b.closes != 1 {
				t.Errorf("body closed %d times", b.closes)
			}
			if tt.wantValue != 0 {
				if err != nil || got == nil || got.Value != tt.wantValue {
					t.Fatalf("got %v, %v", got, err)
				}
				return
			}
			if got != nil || err == nil {
				t.Fatalf("wanted error without partial result, got %v, %v", got, err)
			}
			if tt.wantCode != 0 {
				var apiErr *apierrors.Error
				if !errors.As(err, &apiErr) || apiErr == nil || apiErr.Code != tt.wantCode || apiErr.Msg != tt.wantMsg {
					t.Errorf("unexpected API error: %#v", apiErr)
				}
			}
		})
	}
}

func TestParseHttpResponseInvalidInput(t *testing.T) {
	for _, resp := range []*http.Response{nil, {StatusCode: http.StatusOK}} {
		if _, err := utils.ParseHttpResponse[int](resp); err == nil {
			t.Error("expected missing response/body error")
		}
	}
}

func TestParseHttpResponseReadError(t *testing.T) {
	for _, status := range []int{200, 500} {
		r := io.MultiReader(strings.NewReader(`{"value":7}`), iotest.ErrReader(io.ErrUnexpectedEOF))
		resp := &http.Response{StatusCode: status, Body: io.NopCloser(r)}
		if _, err := utils.ParseHttpResponse[map[string]int](resp); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("status %d: lost read error: %v", status, err)
		}
	}
}
