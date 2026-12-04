import base64
import json
import time
import urllib.request

RPC = "http://127.0.0.1:26657"

def rpc(path):
    with urllib.request.urlopen(
        RPC + path, timeout=10
    ) as response:
        data = json.load(response)

    if "error" in data:
        raise RuntimeError(data["error"])

    return data["result"]

def main():
    status = rpc("/status")
    validator = status["validator_info"]
    key = validator["pub_key"]
    sync = status["sync_info"]

    assert status["node_info"]["network"] == (
        "quantumoak-devnet-1"
    )

    assert key["type"] == "cometbft/PubKeyMlDsa65"

    assert len(base64.b64decode(
        key["value"], validate=True
    )) == 1952

    height = int(sync["latest_block_height"])

    assert height > 0
    assert int(validator["voting_power"]) > 0
    assert not sync["catching_up"]

    print("PASS: Chain identity")
    print("PASS: ML-DSA-65 validator")
    print("PASS: Public key length")
    print("PASS: Active voting power")
    print("PASS: Node synchronized")
    print("Starting height:", height)

    time.sleep(15)

    latest = int(
        rpc("/status")["sync_info"][
            "latest_block_height"
        ]
    )

    assert latest > height, "Block production stalled"

    commit = rpc(f"/commit?height={latest - 1}")

    signatures = commit["signed_header"][
        "commit"
    ]["signatures"]

    assert any(
        len(base64.b64decode(
            s.get("signature") or ""
        )) == 3309
        for s in signatures
    )

    print("Current height:", latest)
    print("PASS: Continuous block production")
    print("PASS: ML-DSA-65-sized commit signature")
    print("QUANTUMOAK DEVNET GREEN")

if __name__ == "__main__":
    main()
