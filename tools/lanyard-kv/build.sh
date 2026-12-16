#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

export CGO_ENABLED=0
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o lanyard-kv.exe .
GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o lanyard-kv .
