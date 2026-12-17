package base

import (
	"net/http"
	"net/url"
)

const (
	TestApi = "https://api.shasta.trongrid.io"
	ProdApi = "https://api.trongrid.io"
)

type Client struct {
	Debug   bool
	baseUrl string
	*http.Client
}

func (c *Client) Get(path string, values url.Values) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, c.baseUrl+path, nil)
	if err != nil {
		return nil, err
	}
	if query := values.Encode(); query != "" {
		if req.URL.RawQuery != "" {
			req.URL.RawQuery += "&"
		}
		req.URL.RawQuery += query
	}
	req.Header.Set("Accept", "application/json")

	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	return client.Do(req)
}

func NewClient(httpClient *http.Client, debug bool) *Client {
	var baseUrl = TestApi
	if !debug {
		baseUrl = ProdApi
	}
	return &Client{
		Debug:   debug,
		baseUrl: baseUrl,
		Client:  httpClient,
	}
}
