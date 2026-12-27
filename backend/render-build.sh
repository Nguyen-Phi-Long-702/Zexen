#!/bin/sh
set -eu
export GOTOOLCHAIN=go1.24.13
go version
test "$(go env GOVERSION)" = go1.24.13
go mod download
go mod verify
go build -mod=readonly -trimpath -ldflags="-s -w" -o bin/api ./cmd/api
go version bin/api
