// Package options provides Binance Options REST operations.
// Request contexts control cancellation. Optional integer and boolean fields
// use pointers to distinguish explicit zero or false from an absent filter.
package options

import (
	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/binance/internal/derivrest"
)

//go:generate python3 ../internal/derivgen/generate.py options

// BaseURL is the production REST origin. Use NewClient with an explicit
// binance.Client for custom transports, test servers and asymmetric keys.
const BaseURL = "https://eapi.binance.com"

// Client is a product-specific REST client.
type Client struct{ client *binance.Client }

// New prepares a production client. Both credentials may be empty for public queries.
func New(apiKey, secret string) *Client { return NewClient(binance.NewClient(apiKey, secret, BaseURL)) }

// NewClient uses the supplied client and its base URL without modifying it.
// Configure it with BaseURL or a custom options URL before first use.
func NewClient(c *binance.Client) *Client { return &Client{client: c} }

// Candle represents a single row of candlestick data.
type Candle = derivrest.Candle
