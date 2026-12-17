package margin

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/sleep-go/coin-go/binance"
	"github.com/sleep-go/coin-go/pkg/utils"
)

// SpecialKey describes a Binance margin low-latency API key. APIKey is the key
// identifier, not signing secret. Prefer accessing fields directly to logging it.
type SpecialKey struct {
	APIKey         string `json:"apiKey"`
	IP             string `json:"ip"`
	APIName        string `json:"apiName"`
	Type           string `json:"type"`
	PermissionMode string `json:"permissionMode"`
}

func (SpecialKey) String() string     { return "margin.SpecialKey{redacted}" }
func (k SpecialKey) GoString() string { return k.String() }

// GetSpecialKey reads key metadata by key identifier. Isolated accounts also
// require their pair; do not pass a symbol for a cross margin account.
func GetSpecialKey(ctx context.Context, c *binance.Client, key, symbol string) (*SpecialKey, error) {
	if strings.TrimSpace(key) == "" {
		return nil, fmt.Errorf("binance margin: special key ID is required")
	}
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/apiKey"}
	req.SetParam("apiKey", key).SetOptionalParam("symbol", symbol)
	return query[*SpecialKey](ctx, c, req.SetNeedSign(true))
}

// ListSpecialKeys lists the margin special keys for the requested account.
func ListSpecialKeys(ctx context.Context, c *binance.Client, symbol string) ([]SpecialKey, error) {
	req := &binance.Request{Method: http.MethodGet, Path: "/sapi/v1/margin/api-key-list"}
	req.SetOptionalParam("symbol", symbol)
	return query[[]SpecialKey](ctx, c, req.SetNeedSign(true))
}

// CreateSpecialKeyOptions requests a low-latency API key. Provide raw PEM
// PublicKey for RSA or Ed25519 (the client handles URL encoding); leave it
// blank for HMAC. Read-only PermissionMode applies only to Ed25519 keys.
type CreateSpecialKeyOptions struct {
	Name, Symbol, PublicKey, PermissionMode string
	IPs                                     []string
}

// CreatedSpecialKey is the exchange-issued key. SecretKey is nil for
// asymmetric keys. Its fmt display is redacted; JSON serialization is not,
// so avoid including this value in logs.
type CreatedSpecialKey struct {
	APIKey    string  `json:"apiKey"`
	SecretKey *string `json:"secretKey"`
	Type      string  `json:"type"`
}

func (CreatedSpecialKey) String() string     { return "margin.CreatedSpecialKey{redacted}" }
func (k CreatedSpecialKey) GoString() string { return k.String() }

func validateKeyIPs(ips []string) error {
	if len(ips) > 30 {
		return fmt.Errorf("binance margin: at most 30 IP entries")
	}
	for _, ip := range ips {
		if strings.TrimSpace(ip) == "" || strings.Contains(ip, ",") {
			return fmt.Errorf("binance margin: invalid IP entry")
		}
	}
	return nil
}

// CreateSpecialKey requests one Binance margin low-latency API key. This may
// enter special key mode. Binance applies VIP, agreement and account eligibility.
func CreateSpecialKey(ctx context.Context, c *binance.Client, o CreateSpecialKeyOptions) (*CreatedSpecialKey, error) {
	if strings.TrimSpace(o.Name) == "" {
		return nil, fmt.Errorf("binance margin: special key name is required")
	}
	if err := validateKeyIPs(o.IPs); err != nil {
		return nil, err
	}
	req := &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/apiKey"}
	req.SetParam("apiName", o.Name).SetOptionalParam("symbol", o.Symbol).SetOptionalParam("ip", strings.Join(o.IPs, ",")).SetOptionalParam("publicKey", o.PublicKey).SetOptionalParam("permissionMode", o.PermissionMode)
	return query[*CreatedSpecialKey](ctx, c, req.SetNeedSign(true))
}

// SpecialKeyReference identifies a low-latency key. Omitting Key in favor of
// Name affects all matching keys. An explicit key takes precedence.
type SpecialKeyReference struct {
	Key, Name, Symbol string
}

// DeleteSpecialKey removes the specified key(s). This does not exit Margin
// Special Key mode; use ExitSpecialKeyMode separately if intended.
func DeleteSpecialKey(ctx context.Context, c *binance.Client, o SpecialKeyReference) error {
	if strings.TrimSpace(o.Key) == "" && strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("binance margin: special key ID or name is required")
	}
	req := &binance.Request{Method: http.MethodDelete, Path: "/sapi/v1/margin/apiKey"}
	req.SetOptionalParam("apiKey", o.Key).SetOptionalParam("apiName", o.Name).SetOptionalParam("symbol", o.Symbol)
	return doSignedNoContent(ctx, c, req)
}

// SetSpecialKeyIPs replaces the key's IP restriction list; Binance allows up
// to 30 entries. It does not modify the signing key itself.
func SetSpecialKeyIPs(ctx context.Context, c *binance.Client, key, symbol string, ips []string) error {
	if strings.TrimSpace(key) == "" || len(ips) == 0 {
		return fmt.Errorf("binance margin: key ID and at least one IP are required")
	}
	if err := validateKeyIPs(ips); err != nil {
		return err
	}
	req := &binance.Request{Method: http.MethodPut, Path: "/sapi/v1/margin/apiKey/ip"}
	req.SetParam("apiKey", key).SetParam("ip", strings.Join(ips, ",")).SetOptionalParam("symbol", symbol)
	return doSignedNoContent(ctx, c, req)
}

// ExitSpecialKeyMode requests an explicit return to standard Cross Margin
// Classic mode. Binance requires no outstanding liabilities or liquidation;
// success removes all special keys of that account and starts a cooldown.
func ExitSpecialKeyMode(ctx context.Context, c *binance.Client) error {
	return doSignedNoContent(ctx, c, &binance.Request{Method: http.MethodPost, Path: "/sapi/v1/margin/exit-special-key-mode"})
}

func doSignedNoContent(ctx context.Context, c *binance.Client, req *binance.Request) error {
	resp, err := send(ctx, c, req.SetNeedSign(true))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, err = utils.ParseHttpResponse[struct{}](resp)
		return err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}
