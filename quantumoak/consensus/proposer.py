import json

from quantumoak.crypto.hashing import hash512
from quantumoak.blockchain.transaction import CHAIN_ID


def valid_hash(value):
    return (
        isinstance(value, str)
        and len(value) == 128
        and all(c in "0123456789abcdef" for c in value)
    )


def select_proposer(validators, seed, slot, round_number=0):
    if not valid_hash(seed):
        raise ValueError("Invalid consensus seed")

    for value in (slot, round_number):
        if type(value) is not int:
            raise ValueError("Invalid consensus position")

        if not 0 <= value < 2**64:
            raise ValueError("Invalid consensus position")

    total = validators.total_stake
    space = 2**512
    limit = space - space % total

    counter = 0

    while True:
        payload = json.dumps({
            "domain": "QOAK:PROPOSER:1",
            "chain_id": CHAIN_ID,
            "validator_root": validators.root,
            "seed": seed,
            "slot": slot,
            "round": round_number,
            "counter": counter,
        }, sort_keys=True, separators=(",", ":")).encode()

        value = int(hash512(payload), 16)

        if value < limit:
            ticket = value % total
            break

        counter += 1

    for validator in validators.validators:
        if ticket < validator.stake:
            return validator

        ticket -= validator.stake

    raise RuntimeError("Proposer selection invariant failed")
