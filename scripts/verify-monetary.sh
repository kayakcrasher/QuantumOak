#!/usr/bin/env bash
# Live multi-node monetary verification
# Assumes nodes are already running via ./scripts/multinode.sh start
# Usage: ./scripts/verify-monetary.sh [N]

set -euo pipefail

NODES="${1:-4}"
BASE="${QOAK_BASE:-$HOME/.quantumoak/multinode}"
BIN="\( {QOAK_BIN:- \)(cd "$(dirname "$0")/.." && pwd)/bin}"

echo "=== QuantumOak multi-node monetary verification ==="
echo "Nodes: $NODES"

# Wait for nodes to produce blocks
echo "Waiting for height >= 2 on all nodes..."
for i in $(seq 1 60); do
  READY=0
  for n in $(seq 0 $((NODES-1))); do
    RPC=$((26657 + n*10))
    HEIGHT=$(curl -sf "http://127.0.0.1:$RPC/status" 2>/dev/null | \
      grep -o '"latest_block_height":"[0-9]*"' | head -1 | grep -o '[0-9]*' || echo 0)
    if [ "${HEIGHT:-0}" -ge 2 ]; then
      READY=$((READY+1))
    fi
  done
  if [ "$READY" -eq "$NODES" ]; then
    echo "All nodes at height >= 2"
    break
  fi
  sleep 2
done

if [ "$READY" -ne "$NODES" ]; then
  echo "ERROR: not all nodes reached height 2"
  exit 1
fi

# Query supply on every node and confirm they match
echo
echo "Querying supply on all nodes..."
SUPPLY=""
for n in $(seq 0 $((NODES-1))); do
  RPC=$((26657 + n*10))
  S=$("$BIN/qoak-query" -rpc "http://127.0.0.1:$RPC" -supply 2>/dev/null || echo "fail")
  echo "node$n supply: $S"
  if [ "$n" -eq 0 ]; then
    SUPPLY="$S"
  elif [ "$S" != "$SUPPLY" ]; then
    echo "ERROR: supply mismatch on node$n"
    exit 1
  fi
done

echo
echo "SUCCESS: all $NODES nodes agree on supply ($SUPPLY atoms)"
echo "Multi-node monetary state is consistent."
