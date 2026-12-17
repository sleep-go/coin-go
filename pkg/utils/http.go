package utils

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	apierrors "github.com/sleep-go/coin-go/pkg/errors"
)

// ParseHttpResponse reads a single JSON value and closes the response body.
func ParseHttpResponse[T any](resp *http.Response) (body T, err error) {
	if resp == nil || resp.Body == nil {
		return body, errors.New("missing HTTP response or body")
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var e apierrors.Error
		status := resp.Status
		if status == "" {
			status = http.StatusText(resp.StatusCode)
		}
		if err := decodeResponse(resp.Body, &e); err != nil {
			return body, apierrors.New(resp.StatusCode, err.Error(), status).WithCause(err)
		}
		if e.Code == 0 {
			e.Code = int32(resp.StatusCode)
		}
		if e.Msg == "" {
			e.Msg = status
		}
		return body, &e
	}

	var result *T
	if err := decodeResponse(resp.Body, &result); err != nil {
		return body, err
	}
	if result == nil {
		return body, errors.New("unexpected null JSON response")
	}
	return *result, nil
}

func decodeResponse(r io.Reader, dst any) error {
	dec := json.NewDecoder(r)
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// A successful first decode does not rule out a truncated transfer or trailing data.
	if err := dec.Decode(new(struct{})); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("multiple JSON values in HTTP response")
	}
	return nil
}
