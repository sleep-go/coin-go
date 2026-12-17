// Package config gives every official connector a fresh, scheme-checked configuration.
package config

import (
	"errors"
	"maps"
	"net"
	"net/url"

	"github.com/binance/binance-connector-go/common/v2/common"
)

func validate(raw, scheme string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return errors.New("binance: invalid endpoint base URL")
	}
	if u.Scheme == scheme+"s" {
		return nil
	}
	if u.Scheme == scheme && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()) {
		return nil
	}
	return errors.New("binance: endpoint requires a secure URL or local test server")
}

func REST(base string, opts ...common.ConfigurationRestAPIOption) (*common.ConfigurationRestAPI, error) {
	cfg := common.NewConfigurationRestAPI(common.WithBasePath(base))
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("binance: nil REST option")
		}
		opt(cfg)
	}
	if err := validate(cfg.BasePath, "http"); err != nil {
		return nil, err
	}
	// The upstream constructor adds a User-Agent; keep caller-owned headers untouched.
	cfg.CustomHeaders = maps.Clone(cfg.CustomHeaders)
	// In particular do not replay DELETE after an ambiguous network failure.
	cfg.Retries = 0
	return cfg, nil
}

func WS(base string, opts ...common.ConfigurationWebsocketApiOption) (*common.ConfigurationWebsocketApi, error) {
	cfg := common.NewConfigurationWebsocketApi(common.WithWsAPIBasePath(base))
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("binance: nil WebSocket option")
		}
		opt(cfg)
	}
	if err := validate(cfg.BasePath, "ws"); err != nil {
		return nil, err
	}
	if cfg.PoolSize < 1 {
		return nil, errors.New("binance: invalid WebSocket pool size")
	}
	return cfg, nil
}

func Streams(base string, opts ...common.ConfigurationWebsocketStreamsOption) (*common.ConfigurationWebsocketStreams, error) {
	cfg := common.NewConfigurationWebsocketStreams(common.WithWsStreamsBasePath(base))
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("binance: nil stream option")
		}
		opt(cfg)
	}
	if err := validate(cfg.BasePath, "ws"); err != nil {
		return nil, err
	}
	if cfg.PoolSize < 1 {
		return nil, errors.New("binance: invalid stream pool size")
	}
	return cfg, nil
}
