#!/bin/sh
# Exercise Go and localhost fixtures only. Go may download toolchains/modules.
set -eu
cd "$(dirname "$0")/../.."
GOWORK=off
GOFLAGS=
GOENV=off
export GOWORK GOFLAGS GOENV
# Ambient settings must never turn the integration compile/check into a live run.
unset COIN_GO_SPOT_TESTNET_READONLY COIN_GO_COINM_TESTNET_READONLY
unset COIN_GO_COINM_DEMO_MARKET_WS
unset BINANCE_FUTURES_DEMO_SMOKE COIN_GO_USDM_DEMO_ACCOUNT_READ
unset COIN_GO_TRONGRID_SHASTA_READONLY
unset BINANCE_FUTURES_DEMO_API_KEY BINANCE_FUTURES_DEMO_SECRET_KEY

go test -race -count=1 ./...
go vet ./...
go test -tags=integration -count=1 ./binance_test/... ./trongrid
cd binance/official
go test -race -count=1 ./...
go vet ./...
