#!/usr/bin/env bash

if cd "$(dirname "$0")/.."; then
    if [ -n "${TERMUX_VERSION:-}" ] || \
       [[ "${PREFIX:-}" == *com.termux* ]]; then
        export GOOS=linux
        export GOARCH="$(go env GOARCH)"
        export CGO_ENABLED=0
    fi

    GOMAXPROCS=2 go test -p 2 "$@" ./...
fi
