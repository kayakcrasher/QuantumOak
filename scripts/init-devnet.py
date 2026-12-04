import json
import os
import subprocess
from pathlib import Path

os.umask(0o077)

ROOT = Path(__file__).resolve().parents[1]
BIN = ROOT / "engine/bin/cometbft"
HOME = Path.home() / ".quantumoak/devnet-1"

def run(*args):
    return subprocess.run(
        [str(BIN), *args],
        check=True,
        text=True,
        capture_output=True,
    ).stdout

def main():
    if not BIN.is_file():
        raise RuntimeError("Consensus binary missing")

    help_text = run("init", "--help")

    genesis = HOME / "config/genesis.json"

    if not genesis.exists():
        if HOME.exists():
            raise RuntimeError(
                "Incomplete node directory; inspect manually"
            )

        if "--key-type" not in help_text:
            raise RuntimeError(
                "Upstream key selection requires inspection"
            )

        run(
            "init",
            "--home", str(HOME),
            "--key-type", "ml_dsa_65",
        )

    data = json.loads(genesis.read_text())

    validators = data.get("validators", [])

    if len(validators) != 1:
        raise RuntimeError("Expected one devnet validator")

    validator = validators[0]
    key_type = validator["pub_key"]["type"]

    normalized = key_type.lower().replace("_", "")

    if "mldsa65" not in normalized:
        raise RuntimeError(
            "Classical validator key rejected"
        )

    state = HOME / "data/priv_validator_state.json"

    if state.exists():
        signing_state = json.loads(state.read_text())

        if int(signing_state["height"]) > 0:
            raise RuntimeError(
                "Existing chain detected; genesis unchanged"
            )

    data["chain_id"] = "quantumoak-devnet-1"

    data["consensus_params"]["validator"][
        "pub_key_types"
    ] = ["ml_dsa_65"]

    temporary = genesis.with_suffix(".tmp")

    temporary.write_text(
        json.dumps(data, indent=2) + "\n"
    )

    temporary.replace(genesis)

    print("Chain:", data["chain_id"])
    print("Validator key:", key_type)
    print("Voting power:", validator["power"])
    print("Genesis:", genesis)
    print("QuantumOak genesis initialized")

if __name__ == "__main__":
    main()
