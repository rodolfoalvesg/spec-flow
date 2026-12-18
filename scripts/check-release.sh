#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
(cd dist && sha256sum -c SHA256SUMS)

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
install -m 755 dist/flowspec-linux-amd64 "$tmp/flowspec"
manifest="$PWD/examples/users.yaml"

(
    cd "$tmp"
    export XDG_STATE_HOME="$tmp/state"
    ./flowspec --version
    ./flowspec validate "$manifest"
    ./flowspec start --port 19431 >startup.log &
    pid=$!
    trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true' EXIT

    for asset in index.html app.js app.css app.js.LEGAL.txt; do
        path=$asset
        if [ "$asset" = index.html ]; then
            path=""
        fi

        curl --noproxy '*' --retry 4 --retry-connrefused -fs \
            "http://127.0.0.1:19431/$path" -o "$asset"
        test -s "$asset"
    done
    kill -0 "$pid"
    test -s state/flowspec/history.db
)
