#!/usr/bin/env bash
# QuantumOak local multi-node launcher
# Usage:
#   ./scripts/multinode.sh setup [N]     # default N=4
#   ./scripts/multinode.sh start
#   ./scripts/multinode.sh stop
#   ./scripts/multinode.sh status

set -euo pipefail

ROOT="\( (cd " \)(dirname "$0")/.." && pwd)"
NODES="${2:-4}"
BASE="${QOAK_BASE:-$HOME/.quantumoak/multinode}"
BIN="${QOAK_BIN:-$ROOT/bin}"

mkdir -p "$BIN" "$BASE"

build() {
  echo "Building binaries..."
  (cd "$ROOT/engine" && \
    go build -o "$BIN/qoak-init"  ./cmd/qoak-init && \
    go build -o "$BIN/qoak-node"  ./cmd/qoak-node && \
    go build -o "$BIN/cometbft"   ./consensus/core/cmd/cometbft)
  chmod +x "$BIN"/*
}

setup() {
  build
  echo "Setting up $NODES nodes under $BASE"

  WALLET_PUB="\( {QOAK_WALLET_PUB:- \)(openssl rand -hex 32)}"
  "$BIN/qoak-init" -home "$BASE/node0" -public-key "$WALLET_PUB"

  GENESIS="$BASE/node0/config/genesis.json"
  CHECKSUM=$(sha256sum "$GENESIS" | awk '{print $1}')

  declare -a PEERS=()
  for i in $(seq 0 $((NODES-1))); do
    NODE_DIR="$BASE/node$i"
    if [ "$i" -ne 0 ]; then
      "$BIN/qoak-init" -home "$NODE_DIR" -join "$GENESIS" -checksum "$CHECKSUM"
    fi

    P2P=$((26656 + i*10))
    RPC=$((26657 + i*10))
    ABCI=$((26658 + i*10))

    CFG="$NODE_DIR/config/config.toml"
    sed -i "s|^laddr = \"tcp://0.0.0.0:26656\"|laddr = \"tcp://0.0.0.0:$P2P\"|" "$CFG" || true
    sed -i "s|^laddr = \"tcp://127.0.0.1:26657\"|laddr = \"tcp://127.0.0.1:$RPC\"|" "$CFG" || true
    sed -i "s|^proxy_app = \"tcp://127.0.0.1:26658\"|proxy_app = \"tcp://127.0.0.1:$ABCI\"|" "$CFG" || true

    NODE_ID=$("$BIN/cometbft" show-node-id --home "$NODE_DIR")
    PEERS+=("${NODE_ID}@127.0.0.1:$P2P")
  done

  PEER_LIST=\( (IFS=, ; echo " \){PEERS[*]}")
  for i in $(seq 0 $((NODES-1))); do
    CFG="$BASE/node$i/config/config.toml"
    sed -i "s|^persistent_peers = \"\"|persistent_peers = \"$PEER_LIST\"|" "$CFG"
    sed -i 's|^timeout_commit = ".*"|timeout_commit = "1s"|' "$CFG"
  done

  echo "Setup complete."
  echo "Genesis checksum: $CHECKSUM"
  echo "Peer list: $PEER_LIST"
  echo "Start with: $0 start"
}

start() {
  for i in $(seq 0 $((NODES-1))); do
    NODE_DIR="$BASE/node$i"
    ABCI=$((26658 + i*10))
    echo "Starting node$i ..."
    nohup "$BIN/qoak-node" -home "$NODE_DIR" -abci "tcp://127.0.0.1:$ABCI" \
      > "$BASE/node$i.abci.log" 2>&1 &
    nohup "$BIN/cometbft" start --home "$NODE_DIR" \
      > "$BASE/node$i.comet.log" 2>&1 &
  done
  echo "All nodes launched. Logs in $BASE/node*.log"
}

stop() {
  pkill -f "qoak-node" || true
  pkill -f "cometbft start" || true
  echo "Stopped."
}

status() {
  for i in $(seq 0 $((NODES-1))); do
    RPC=$((26657 + i*10))
    echo "=== node$i (rpc $RPC) ==="
    curl -s "http://127.0.0.1:$RPC/status" | head -c 200 || echo "unreachable"
    echo
  done
}

case "${1:-}" in
  setup)  setup ;;
  start)  start ;;
  stop)   stop ;;
  status) status ;;
  *) echo "Usage: $0 {setup|start|stop|status} [N]" ;;
esac
