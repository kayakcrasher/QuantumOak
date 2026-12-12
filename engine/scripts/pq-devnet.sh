#!/usr/bin/env bash
set -uo pipefail
set -o errexit

BIN="/tmp/qoak-bin"
LOG="/tmp/qoak-logs"
ROOT="$(mktemp -d)"
A="$ROOT/oak-a"
B="$ROOT/oak-b"

mkdir -p "$LOG" "$BIN"
printf "%s\n" "$B" > "$LOG/oak-b-home.txt"

go build -p 2 -o "$BIN/qoak-init"   ./cmd/qoak-init
go build -p 2 -o "$BIN/qoak-node"   ./cmd/qoak-node
 (cd consensus/core && go build -p 2 -o "$BIN/consensus" ./cmd/cometbft)
go build -p 2 -o "$BIN/qoak-devtx"  ./cmd/qoak-devtx
go build -p 2 -o "$BIN/qoak-query"  ./cmd/qoak-query
go build -p 2 -o "$BIN/qoak-devstake" ./cmd/qoak-devstake

PUB="$("$BIN/qoak-devtx" -public)"

"$BIN/qoak-init" -home "$A" -public-key "$PUB"
ID="$("$BIN/consensus" show-node-id --home "$A")"
HASH="$(sha256sum "$A/config/genesis.json" | cut -d' ' -f1)"

"$BIN/qoak-init" \
    -home "$B" \
    -join "$A/config/genesis.json" \
    -checksum "$HASH" \
    -peers "$ID@127.0.0.1:26656"

# Force correct ports and peer
python3 - "$A" "$B" "$ID" <<'PY'
import sys
from pathlib import Path

def patch(path, p2p, rpc, abci, peers):
    p = Path(path) / "config/config.toml"
    s = p.read_text()
    s = s.replace('laddr = "tcp://0.0.0.0:26656"', f'laddr = "tcp://0.0.0.0:{p2p}"')
    s = s.replace('laddr = "tcp://127.0.0.1:26657"', f'laddr = "tcp://127.0.0.1:{rpc}"')
    s = s.replace('proxy_app = "tcp://127.0.0.1:26658"', f'proxy_app = "tcp://127.0.0.1:{abci}"')
    s = s.replace('persistent_peers = ""', f'persistent_peers = "{peers}"')
    s = s.replace('addr_book_strict = true', 'addr_book_strict = false')
    s = s.replace('pex = true', 'pex = true')
    p.write_text(s)

patch(sys.argv[1], 26656, 26657, 26658, "")
patch(sys.argv[2], 26756, 26757, 26758, f"{sys.argv[3]}@127.0.0.1:26656")
PY

"$BIN/qoak-node" -home "$A" -abci tcp://127.0.0.1:26658 > "$LOG/app-a.log" 2>&1 &
"$BIN/qoak-node" -home "$B" -abci tcp://127.0.0.1:26758 > "$LOG/app-b.log" 2>&1 &
sleep 2

"$BIN/consensus" start --home "$A" > "$LOG/consensus-a.log" 2>&1 &
"$BIN/consensus" start --home "$B" > "$LOG/consensus-b.log" 2>&1 &

# Wait for both to sync
python3 <<'PY'
import json, time, urllib.request

def rpc(port, method):
    with urllib.request.urlopen(f"http://127.0.0.1:{port}/{method}", timeout=3) as r:
        return json.load(r)["result"]

for i in range(60):
    try:
        a = rpc(26657, "status")
        b = rpc(26757, "status")
        peers = rpc(26757, "net_info")
        ha = int(a["sync_info"]["latest_block_height"])
        hb = int(b["sync_info"]["latest_block_height"])
        n = int(peers["n_peers"])
        print(f"Oak A: {ha} | Oak B: {hb} | Peers: {n}", flush=True)
        if ha >= 3 and hb >= 3 and abs(ha-hb) <= 2 and n >= 1:
            print("QUANTUMOAK TWO-NODE DEVNET VERIFIED")
            break
    except Exception as e:
        print(f"Waiting: {e}", flush=True)
    time.sleep(2)
else:
    raise RuntimeError("Devnet synchronization failed")
PY
