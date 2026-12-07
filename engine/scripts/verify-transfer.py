import json
import hashlib
import subprocess
import urllib.request
import time
from pathlib import Path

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

    with urllib.request.urlopen(request, timeout=30) as r:
        data = json.load(r)

    if "error" in data:
        raise RuntimeError(data["error"])

    return data["result"]

import base64

raw = bytes.fromhex(subprocess.check_output(
    ["/tmp/qoak-bin/qoak-devtx"],
    text=True
).strip())

digest = hashlib.sha256(raw).digest()

result = rpc(26657, "broadcast_tx_commit", {
    "tx": base64.b64encode(raw).decode()
})

assert int(result["check_tx"].get("code", 0)) == 0, result
assert int(result["tx_result"].get("code", 0)) == 0, result

print("OAK A: TRANSFER COMMITTED", flush=True)

for attempt in range(30):
    try:
        confirmed = rpc(26757, "tx", {
            "hash": base64.b64encode(digest).decode(),
            "prove": False,
        })
    except RuntimeError:
        time.sleep(2)
        continue

    assert int(confirmed["tx_result"].get("code", 0)) == 0
    assert confirmed["hash"].upper() == digest.hex().upper()
    assert confirmed["height"] == result["height"]

    report = {
        "transaction": digest.hex(),
        "height": confirmed["height"],
        "amount_qoak": 1,
        "fee_atoms": 10000,
        "oak_a_committed": True,
        "oak_b_confirmed": True,
    }

    output = json.dumps(report, indent=2)
    print(output)

    Path("/tmp/qoak-logs/transfer.json").write_text(output)

    print("QUANTUMOAK NETWORK TRANSFER VERIFIED")
    break
else:
    raise RuntimeError("Oak B did not confirm transfer")
