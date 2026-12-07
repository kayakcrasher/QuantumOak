import json
import urllib.request
from pathlib import Path

PORTS = (26657, 26757)

def rpc(port, method):
    url = f"http://127.0.0.1:{port}/{method}"

    with urllib.request.urlopen(
        url, timeout=5
    ) as response:
        data = json.load(response)

    if "error" in data:
        raise RuntimeError(data["error"])

    return data["result"]

a, b = [rpc(p, "status") for p in PORTS]

assert a["node_info"]["network"] == b["node_info"]["network"]
assert a["node_info"]["id"] != b["node_info"]["id"]

height = min(
    int(a["sync_info"]["latest_block_height"]),
    int(b["sync_info"]["latest_block_height"])
) - 1

assert height >= 2

blocks = [
    rpc(p, f"block?height={height}")
    for p in PORTS
]

headers = [block["block"]["header"] for block in blocks]

for field in (
    "chain_id",
    "height",
    "app_hash",
    "validators_hash",
    "next_validators_hash",
    "consensus_hash",
    "data_hash",
):
    assert headers[0][field] == headers[1][field], field

assert headers[0]["app_hash"], "Missing application hash"

block_hash = blocks[0]["block_id"]["hash"]

assert block_hash
assert block_hash == blocks[1]["block_id"]["hash"]

validators = [
    rpc(p, f"validators?height={height}")
    for p in PORTS
]

assert validators[0]["validators"] == validators[1]["validators"]
assert validators[0]["validators"]

report = {
    "chain": headers[0]["chain_id"],
    "verified_height": height,
    "block_hash": block_hash,
    "application_hash": headers[0]["app_hash"],
    "validator_hash": headers[0]["validators_hash"],
    "oak_a": a["node_info"]["id"],
    "oak_b": b["node_info"]["id"],
    "validator_count": len(validators[0]["validators"]),
    "state_agreement": True,
}

output = json.dumps(report, indent=2)

print(output)

Path("/tmp/qoak-logs/state-agreement.json").write_text(output)

print("QUANTUMOAK STATE AGREEMENT VERIFIED")
