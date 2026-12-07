import json
import subprocess
from pathlib import Path

sender, recipient = Path(
    "/tmp/qoak-logs/accounts.txt"
).read_text().splitlines()

def query(port, *args):
    return int(subprocess.check_output([
        "/tmp/qoak-bin/qoak-query",
        "-rpc", f"http://127.0.0.1:{port}",
        *args,
    ], text=True).strip())

report = {}

for port in (26657, 26757):
    balances = {
        "sender": query(port, "-address", sender),
        "recipient": query(port, "-address", recipient),
        "supply": query(port, "-supply"),
    }

    assert balances["sender"] == 99899990000, balances
    assert balances["recipient"] == 100000000, balances
    assert balances["supply"] == 100000000000, balances

    remainder = (
        balances["supply"]
        - balances["sender"]
        - balances["recipient"]
    )

    assert remainder == 10000

    balances["remaining_atoms"] = remainder

    report[str(port)] = balances

assert report["26657"] == report["26757"]

output = json.dumps(report, indent=2)
print(output)

Path("/tmp/qoak-logs/monetary.json").write_text(output)

print("QUANTUMOAK MONETARY ACCOUNTING VERIFIED")
