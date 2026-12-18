#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

(
    cd web
    npm ci --no-audit --no-fund
    npm run build
)

export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
mkdir -p dist
go build -mod=readonly -trimpath -buildvcs=false -ldflags="-s -w" \
    -o dist/flowspec-linux-amd64 ./cmd/flowspec

python3 scripts/sbom.py dist/flowspec-linux-amd64 > dist/flowspec.cdx.json
cd dist
sha256sum flowspec-linux-amd64 flowspec.cdx.json > SHA256SUMS
