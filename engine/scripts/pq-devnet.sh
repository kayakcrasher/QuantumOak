#!/usr/bin/env bash

set -uo pipefail
set -o errexit

BIN=/tmp/qoak-bin
LOG=/tmp/qoak-logs
ROOT="$(mktemp -d)"
A="$ROOT/oak-a"
B="$ROOT/oak-b"

mkdir -p "$LOG"

cat > "$ROOT/keygen.go" <<'GO'
package main

import (
    "fmt"
    "github.com/cometbft/cometbft/crypto/mldsa65"
)

func main() {
    key, err := mldsa65.GenPrivKey()
    if err != nil {
        panic(err)
    }
    fmt.Printf("%x", key.PubKey().Bytes())
}
GO

PUB="$(go run "$ROOT/keygen.go")"

"$BIN/qoak-init" \
    -home "$A" \
    -public-key "$PUB"

ID="$("$BIN/consensus" show-node-id --home "$A")"

HASH="$(sha256sum "$A/config/genesis.json" | cut -d' ' -f1)"

"$BIN/qoak-init" \
    -home "$B" \
    -join "$A/config/genesis.json" \
    -checksum "$HASH" \
    -peers "$ID@127.0.0.1:26656"

cmp "$A/config/genesis.json" \
    "$B/config/genesis.json"

python - "$A" "$B" <<'PY'
import sys
from pathlib import Path

for root, offset in [(sys.argv[1], 0), (sys.argv[2], 100)]:
    p = Path(root) / "config/config.toml"
    s = p.read_text()

    for port in (26656, 26657, 26658):
        s = s.replace(str(port), str(port + offset))

    if offset:
        s = s.replace(
            "127.0.0.1:26756",
            "127.0.0.1:26656"
        )

    s = s.replace(
        'addr_book_strict = true',
        'addr_book_strict = false'
    )

    p.write_text(s)
PY

"$BIN/qoak-node" -home "$A" \
    -abci tcp://127.0.0.1:26658 \
    > "$LOG/app-a.log" 2>&1 &

"$BIN/qoak-node" -home "$B" \
    -abci tcp://127.0.0.1:26758 \
    > "$LOG/app-b.log" 2>&1 &

sleep 3

"$BIN/consensus" start --home "$A" \
    > "$LOG/consensus-a.log" 2>&1 &

"$BIN/consensus" start --home "$B" \
    > "$LOG/consensus-b.log" 2>&1 &

python - <<'PY'
import json
import time
import urllib.request

def rpc(port, method):
    with urllib.request.urlopen(
        f"http://127.0.0.1:{port}/{method}",
        timeout=3
    ) as response:
        return json.load(response)["result"]

for attempt in range(45):
    try:
        a = rpc(26657, "status")
        b = rpc(26757, "status")
        peers = rpc(26757, "net_info")

        ha = int(a["sync_info"]["latest_block_height"])
        hb = int(b["sync_info"]["latest_block_height"])

        print(
            f"Oak A: {ha} | Oak B: {hb} | "
            f"Peers: {peers['n_peers']}",
            flush=True
        )

        if (
            ha >= 3
            and hb >= 3
            and abs(ha - hb) <= 2
            and int(peers["n_peers"]) >= 1
            and a["node_info"]["id"] != b["node_info"]["id"]
        ):
            print("QUANTUMOAK TWO-NODE DEVNET VERIFIED")
            break

    except Exception as exc:
        print(f"Waiting: {exc}", flush=True)

    time.sleep(2)
else:
    raise RuntimeError("Devnet synchronization failed")
PY

python scripts/verify-devnet.py
