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

// Client define API client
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
func NewRsaClient(apiKey, privateKeyPath string, baseURL ...string) *Client {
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
	// 加载 private key
	privateKey, err := loadRsaPrivateKey(privateKeyPath)
	if err != nil {
		panic(err)
	}
	return &Client{
		APIKey:     apiKey,
		PrivateKey: privateKey,
		BaseURL:    api,
		HTTPClient: http.DefaultClient,
		Logger:     log.New(LogLevel, prefix, log.LstdFlags),
	}
}
func NewED25519Client(apiKey, privateKeyPath string, baseURL ...string) *Client {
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
	// 加载 private key
	privateKey, err := loadED25519PrivateKey(privateKeyPath)
	if err != nil {
		panic(err)
	}
	return &Client{
		APIKey:     apiKey,
		PrivateKey: privateKey,
		BaseURL:    api,
		HTTPClient: http.DefaultClient,
		Logger:     log.New(LogLevel, prefix, log.LstdFlags),
	}
}
func (c *Client) request(ctx context.Context, r *Request) (*http.Request, error) {
	// 每次请求独立生成签名，避免重试时将上次的签名计入待签名内容。
	query := r.query
	body := r.form.Encode()
	if r.needSign {
		signed := Request{query: maps.Clone(r.query)}
		signed.query.Del("signature")
		signed.SetOptionalParam("recvWindow", c.TimeOffset)
		signed.SetParam("timestamp", time.Now().UnixMilli())
		raw := signed.query.Encode() + body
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
		query = signed.query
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
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	c.Debugf("request: %s %s", req.Method, req.URL.Path)
	return req, nil
}
func (c *Client) Do(ctx context.Context, r *Request) (*http.Response, error) {
	request, err := c.request(ctx, r)
	if err != nil {
		c.Debugf("could not build REST request")
		return nil, err
	}
	return c.HTTPClient.Do(request)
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
