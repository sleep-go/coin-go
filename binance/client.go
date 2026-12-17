package binance

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sleep-go/coin-go/binance/consts"
)

var LogLevel = os.Stderr

// Client provides access to the Binance APIs. Configure its exported fields
// before concurrent use, and do not copy a Client after first use.
type Client struct {
	APIKey         string
	SecretKey      string
	BaseURL        string
	HTTPClient     *http.Client
	Logger         *log.Logger
	TimeOffset     int64
	Debug          bool
	PrivateKey     crypto.Signer
	conn           atomic.Pointer[websocket.Conn]
	dialer         *websocket.Dialer
	IsCombined     bool
	IsFast         bool // 更新速度更快： 100ms
	Timezone       string
	wsAPI          *wsAPIState
	ReqResponseMap map[string]chan []byte
}

// NewClient 创建客户端函数来初始化客户端
func NewClient(apiKey, secretKey string, baseURL ...string) *Client {
	api := consts.REST_API
	if len(baseURL) > 0 {
		api = baseURL[0]
	}
	prefix := "[INFO] "
	switch LogLevel {
	case os.Stderr:
		prefix = "[ERROR] "
	case os.Stdout:
		prefix = "[INFO] "
	}
	return &Client{
		APIKey:     apiKey,
		SecretKey:  secretKey,
		BaseURL:    api,
		HTTPClient: http.DefaultClient,
		Logger:     log.New(LogLevel, prefix, log.LstdFlags),
	}
}

// NewRSAClient constructs a client using an RSA private key in a PEM file.
// It returns an error if the file cannot be read or does not contain an RSA key.
func NewRSAClient(apiKey, privateKeyPath string, baseURL ...string) (*Client, error) {
	privateKey, err := loadRsaPrivateKey(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("binance: load RSA private key: %w", err)
	}
	return newSigningClient(apiKey, privateKey, baseURL...), nil
}

// NewEd25519Client constructs a client using an Ed25519 private key in a PEM file.
// It returns an error if the file cannot be read or does not contain an Ed25519 key.
func NewEd25519Client(apiKey, privateKeyPath string, baseURL ...string) (*Client, error) {
	privateKey, err := loadED25519PrivateKey(privateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("binance: load Ed25519 private key: %w", err)
	}
	return newSigningClient(apiKey, privateKey, baseURL...), nil
}

func newSigningClient(apiKey string, privateKey crypto.Signer, baseURL ...string) *Client {
	client := NewClient(apiKey, "", baseURL...)
	client.PrivateKey = privateKey
	return client
}

// NewRsaClient constructs an RSA client and panics on key-loading errors.
//
// Deprecated: use NewRSAClient to handle key-loading errors.
func NewRsaClient(apiKey, privateKeyPath string, baseURL ...string) *Client {
	client, err := NewRSAClient(apiKey, privateKeyPath, baseURL...)
	if err != nil {
		panic(err)
	}
	return client
}

// NewED25519Client constructs an Ed25519 client and panics on key-loading errors.
//
// Deprecated: use NewEd25519Client to handle key-loading errors.
func NewED25519Client(apiKey, privateKeyPath string, baseURL ...string) *Client {
	client, err := NewEd25519Client(apiKey, privateKeyPath, baseURL...)
	if err != nil {
		panic(err)
	}
	return client
}

func (c *Client) request(ctx context.Context, r *Request) (*http.Request, error) {
	// 每次请求独立生成签名，避免重试时将上次的签名计入待签名内容。
	query := r.query
	form := r.form
	if r.jsonBody != nil && (len(form) != 0 || r.signForm) {
		return nil, fmt.Errorf("binance: JSON body cannot be mixed with form parameters")
	}
	if r.signForm && len(query) != 0 {
		return nil, fmt.Errorf("binance: signed form cannot be mixed with query parameters")
	}
	contentType := "application/x-www-form-urlencoded"
	if r.jsonBody != nil {
		contentType = "application/json"
	}
	if r.needSign {
		values := query
		if r.signForm {
			values = form
		}
		signed := Request{query: maps.Clone(values)}
		signed.query.Del("signature")
		signed.SetOptionalParam("recvWindow", c.TimeOffset)
		signed.SetParam("timestamp", time.Now().UnixMilli())
		raw := signed.query.Encode()
		if !r.signForm && r.jsonBody == nil {
			raw += form.Encode()
		}
		var signature string
		switch {
		case c.SecretKey != "":
			signature = signPayload(raw, c.SecretKey)
		case c.PrivateKey != nil:
			signature = signPayload(raw, c.PrivateKey)
		default:
			return nil, fmt.Errorf("binance: signing key required for signed REST request")
		}
		if signature == "" {
			return nil, fmt.Errorf("binance: could not sign REST request with configured key")
		}
		signed.SetParam("signature", signature)
		if r.signForm {
			form = signed.query
		} else {
			query = signed.query
		}
	}
	body := form.Encode()
	if r.jsonBody != nil {
		body = string(r.jsonBody)
	}
	fullURL := c.BaseURL + r.Path
	if encoded := query.Encode(); encoded != "" {
		fullURL += "?" + encoded
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, fullURL, strings.NewReader(body))
	if err != nil {
		if parseErr, ok := err.(*url.Error); ok {
			// url.Error includes the full URL, which may contain signed query data.
			return nil, fmt.Errorf("binance: invalid REST request URL: %w", parseErr.Err)
		}
		return nil, err
	}
	req.Header.Set("X-MBX-APIKEY", c.APIKey)
	req.Header.Set("Content-Type", contentType)
	c.Debugf("request: %s %s", req.Method, req.URL.Path)
	return req, nil
}
func (c *Client) Do(ctx context.Context, r *Request) (*http.Response, error) {
	request, err := c.request(ctx, r)
	if err != nil {
		c.Debugf("could not build REST request")
		return nil, err
	}
	httpClient := c.HTTPClient
	// A redirect may replay a credentialed request to another endpoint.
	// Return the original response without mutating a caller-owned client.
	if r.needSign || c.APIKey != "" {
		copy := *httpClient
		copy.CheckRedirect = func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}
		httpClient = &copy
	}
	resp, err := httpClient.Do(request)
	// net/http attaches the full request URL to failures. Hide signed
	// query parameters without losing the transport error or its cause.
	if transportErr, ok := err.(*url.Error); ok && r.needSign {
		err = &url.Error{Op: transportErr.Op, URL: request.URL.EscapedPath(), Err: transportErr.Err}
	}
	return resp, err
}
func (c *Client) Debugf(format string, v ...interface{}) {
	if c.Debug {
		c.Logger.Printf(format, v...)
	}
}
func (c *Client) Println(v ...interface{}) {
	c.Logger.Println(v...)
}

// loadRsaPrivateKey 加载并解析 PEM 编码的 RSA 私钥
func loadRsaPrivateKey(path string) (crypto.Signer, error) {
	privKeyPEM, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(privKeyPEM)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block containing the key")
	}
	switch block.Type {
	case "PRIVATE KEY":
		privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		key, ok := privateKey.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("expected RSA private key, got %T", privateKey)
		}
		return key, nil
	case "RSA PRIVATE KEY":
		privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		return privateKey, nil
	default:
		return nil, fmt.Errorf("failed to decode PEM block containing the key")
	}
}

// loadED25519PrivateKey 加载并解析 PEM 编码的 Ed25519 私钥
func loadED25519PrivateKey(path string) (crypto.Signer, error) {
	privKeyPEM, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	block, _ := pem.Decode(privKeyPEM)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block containing the key")
	}
	switch block.Type {
	case "PRIVATE KEY":
		privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		prvKey, ok := privateKey.(ed25519.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("failed to decode PEM block containing the key")
		}
		return prvKey, nil
	default:
		return nil, fmt.Errorf("unsupported key type")
	}
}
