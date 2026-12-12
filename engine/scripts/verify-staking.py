import base64
import hashlib
import json
import subprocess
import time
import urllib.request
from pathlib import Path

BIN = Path("/tmp/qoak-bin")
LOG = Path("/tmp/qoak-logs")

oak_b = Path(
    (LOG / "oak-b-home.txt").read_text().strip()
)

def rpc(port, method, params):
    body = json.dumps({
        "jsonrpc": "2.0",
        "id": 1,
        "method": method,
        "params": params,
    }).encode()

    request = urllib.request.Request(
        f"http://127.0.0.1:{port}/",
        data=body,
        headers={"Content-Type": "application/json"},
    )

    with urllib.request.urlopen(
        request, timeout=30
    ) as response:
        data = json.load(response)

    if "error" in data:
        raise RuntimeError(data["error"])

    return data["result"]


def submit(action, sequence, *args):
    raw = bytes.fromhex(subprocess.check_output([
        str(BIN / "qoak-devstake"),
        "-action", action,
        "-sequence", str(sequence),
        *args,
    ], text=True).strip())

    digest = hashlib.sha256(raw).digest()

    result = rpc(26657, "broadcast_tx_commit", {
        "tx": base64.b64encode(raw).decode(),
    })

    assert int(result["check_tx"].get("code", 0)) == 0, result
    assert int(result["tx_result"].get("code", 0)) == 0, result

    for attempt in range(30):
        try:
            confirmed = rpc(26757, "tx", {
                "hash": base64.b64encode(digest).decode(),
                "prove": False,
            })
        except (RuntimeError, OSError):
            time.sleep(2)
            continue

        assert int(
            confirmed["tx_result"].get("code", 0)
        ) == 0, confirmed

        assert confirmed["hash"].upper() == digest.hex().upper()
        assert confirmed["height"] == result["height"]

        print(f"VERIFIED: {action}", flush=True)

        return {
            "action": action,
            "sequence": sequence,
            "hash": digest.hex(),
            "height": confirmed["height"],
            "oak_a_committed": True,
            "oak_b_confirmed": True,
        }

    raise RuntimeError(f"Oak B failed to confirm {action}")


report = []

report.append(submit("pool", 1))

report.append(submit(
    "validator", 2,
    "-validator-key",
    str(oak_b / "config/priv_validator_key.json"),
    "-validator-state",
    str(oak_b / "data/priv_validator_state.json"),
))

report.append(submit("delegate", 3))

output = json.dumps(report, indent=2)

(LOG / "staking.json").write_text(output)

print(output)
print("QUANTUMOAK LIVE STAKING VERIFIED")

sender, recipient = (
    LOG / "accounts.txt"
).read_text().splitlines()

def query(port, *args):
    return int(subprocess.check_output([
        str(BIN / "qoak-query"),
        "-rpc", f"http://127.0.0.1:{port}",
        *args,
    ], text=True).strip())

balances = {}

for port in (26657, 26757):
    state = {
        "sender": query(port, "-address", sender),
        "recipient": query(port, "-address", recipient),
        "supply": query(port, "-supply"),
        "escrow": query(port, "-escrow"),
    }

    assert state["sender"] == 89899960000, state
    assert state["recipient"] == 100000000, state
    assert state["supply"] == 100000000000, state
    assert state["escrow"] == 10000000000, state

    state["fee_remainder"] = (
        state["supply"]
        - state["sender"]
        - state["recipient"]
        - state["escrow"]
    )

    assert state["fee_remainder"] == 40000, state

    balances[str(port)] = state

assert balances["26657"] == balances["26757"]

(LOG / "staking-balances.json").write_text(
    json.dumps(balances, indent=2)
)

print("QUANTUMOAK STAKING BALANCES VERIFIED")
