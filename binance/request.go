package binance

import (
	"crypto"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"reflect"

	"github.com/spf13/cast"
)

type Request struct {
	Method         string //请求方法
	Path           string //请求路径
	query          url.Values
	form           url.Values
	needSign       bool
	jsonBody       []byte
	signForm       bool
	wsNumberParams map[string]struct{}
}

func (r *Request) SetNeedSign(needSign bool) *Request {
	r.needSign = needSign
	if !needSign {
		r.signForm = false
	}
	return r
}

// SetParam set param with key/value to query string
func (r *Request) SetParam(key string, value any) *Request {
	if r.query == nil {
		r.query = url.Values{}
	}
	switch value.(type) {
	case *int, *int8, *int16, *int32, *int64:
		r.query.Set(key, fmt.Sprintf("%v", cast.ToString(value)))
	case *uint, *uint8, *uint16, *uint32, *uint64:
		r.query.Set(key, fmt.Sprintf("%v", cast.ToUint(value)))
	case *string:
		r.query.Set(key, fmt.Sprintf("%v", cast.ToString(value)))
	default:
		r.query.Set(key, fmt.Sprintf("%v", value))
	}
	return r
}

// SetWSNumberParam opts a request parameter into JSON-number encoding for
// WebSocket requests. Its lexical value is retained for signing, without a
// float conversion. Use it only when the product contract requires a number;
// ordinary SetParam fields keep the existing defaults.
func (r *Request) SetWSNumberParam(key string, value json.Number) error {
	if _, err := json.Marshal(value); err != nil || value == "" {
		return fmt.Errorf("invalid WebSocket number parameter %q", key)
	}
	if r.wsNumberParams == nil {
		r.wsNumberParams = make(map[string]struct{})
	}
	r.wsNumberParams[key] = struct{}{}
	r.SetParam(key, value.String())
	return nil
}

func (r *Request) SetOptionalParam(key string, value any) *Request {
	if r.query == nil {
		r.query = url.Values{}
	}
	// 使用反射获取实际的值
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Invalid:
		return r
	case reflect.Ptr:
		// 如果是指针并且指向 nil，则不设置参数
		if v.IsNil() {
			return r
		}
		// 获取指针指向的实际值
		value = v.Elem().Interface()
		if value == 0 || value == "" {
			return r
		}
	case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		if v.IsZero() {
			return r
		}
	}
	// 设置查询参数
	r.query.Set(key, fmt.Sprintf("%v", value))
	return r
}

// SetFormParam sets a URL-encoded body field. Signed requests include the
// encoded form in the signature.
func (r *Request) SetFormParam(key, value string) *Request {
	if r.form == nil {
		r.form = url.Values{}
	}
	r.form.Set(key, value)
	return r
}

// SetJSONBody marshals the payload as application/json. For signed requests,
// only the query is signed; use only for endpoints documenting that convention.
func (r *Request) SetJSONBody(payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	r.jsonBody = body
	return nil
}

// SetNeedFormSign places the timestamp, receive window and signature in the
// form body. Do not mix with query parameters or a JSON body.
func (r *Request) SetNeedFormSign() *Request {
	r.needSign = true
	r.signForm = true
	return r
}

func (r *Request) Reset() *Request {
	r.form = nil
	r.jsonBody = nil
	r.query = nil
	r.wsNumberParams = nil
	return r
}
func signPayload(payload string, privateKey any) string {
	switch key := privateKey.(type) {
	case string:
		h := hmac.New(sha256.New, []byte(key))
		_, err := h.Write([]byte(payload))
		if err != nil {
			return ""
		}
		// 计算 HMAC 并将结果转换为十六进制字符串
		return hex.EncodeToString(h.Sum(nil))
	case *rsa.PrivateKey:
		if key == nil || key.N == nil || key.D == nil {
			return ""
		}
		hash := sha256.Sum256([]byte(payload))
		signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hash[:])
		if err != nil {
			return ""
		}
		return base64.StdEncoding.EncodeToString(signature)
	case ed25519.PrivateKey:
		if len(key) != ed25519.PrivateKeySize {
			return ""
		}
		signature := ed25519.Sign(key, []byte(payload))
		return base64.StdEncoding.EncodeToString(signature)
	default:
		log.Println(fmt.Errorf("unsupported signing algorithm"))
		return ""
	}
}
