package binance

import "net/url"

// AddQueryParam appends a REST query value without replacing existing values
// for the same key. Repeated values are signed and transmitted in insertion order.
func (r *Request) AddQueryParam(key, value string) *Request {
	if r.query == nil {
		r.query = url.Values{}
	}
	r.query.Add(key, value)
	return r
}
