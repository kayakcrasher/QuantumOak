from dataclasses import asdict
from collections import Counter

from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import MIN_DELEGATION, UNBONDING_EPOCHS
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import Bond, StakingEngine
from quantumoak.wallet.core import valid_address


def snapshot(engine):
    pools = []

    for pool in engine.registry.list_pools():
        data = asdict(pool)
        data["public_key"] = pool.public_key.hex()
        data["signature"] = pool.signature.hex()
        pools.append(data)

    bonds = sorted(
        engine._bonds,
        key=lambda b: (b.owner, b.nonce),
    )

    return {
        "version": 1,
        "current_epoch": engine.current_epoch,
        "ledger": engine.ledger.snapshot(),
        "pools": pools,
        "bonds": [asdict(b) for b in bonds],
    }


def restore(state):
    if type(state["version"]) is not int:
        raise ValueError("Invalid version")

    if state["version"] != 1:
        raise ValueError("Unsupported version")

    ledger = Ledger.restore(state["ledger"])
    registry = PoolRegistry()

    for data in state["pools"]:
        data = dict(data)
        data["public_key"] = bytes.fromhex(
            data["public_key"]
        )
        data["signature"] = bytes.fromhex(
            data["signature"]
        )
        registry.register(StakePool(**data))

    engine = StakingEngine(ledger, registry)

    epoch = state.get("current_epoch", 0)

    if type(epoch) is not int or epoch < 0:
        raise ValueError("Invalid current epoch")

    engine.current_epoch = epoch


    totals = Counter()
    seen = set()

    for data in state["bonds"]:
        bond = Bond(**data)

        if not valid_address(bond.owner):
            raise ValueError("Invalid bond owner")

        if registry.get(bond.pool_id) is None:
            raise ValueError("Unknown bond pool")

        if type(bond.amount) is not int:
            raise ValueError("Invalid bond amount")

        if bond.amount < MIN_DELEGATION:
            raise ValueError("Invalid bond amount")

        if type(bond.activation_epoch) is not int:
            raise ValueError("Invalid activation")

        if bond.activation_epoch < 1:
            raise ValueError("Invalid activation")

        if type(bond.nonce) is not int:
            raise ValueError("Invalid bond nonce")

        if not 0 <= bond.nonce < ledger.nonce(bond.owner):
            raise ValueError("Invalid bond nonce")

        if bond.deactivation_epoch is None:
            if bond.release_epoch is not None:
                raise ValueError("Invalid release epoch")
        else:
            if type(bond.deactivation_epoch) is not int:
                raise ValueError("Invalid deactivation epoch")

            if bond.deactivation_epoch < bond.activation_epoch:
                raise ValueError("Invalid deactivation epoch")

            if type(bond.release_epoch) is not int:
                raise ValueError("Invalid release epoch")

            if bond.release_epoch != (
                bond.deactivation_epoch + UNBONDING_EPOCHS
            ):
                raise ValueError("Invalid release epoch")

        identity = (bond.owner, bond.nonce)

        if identity in seen:
            raise ValueError("Duplicate bond")

        seen.add(identity)
        totals[bond.owner] += bond.amount
        engine._bonds.append(bond)

    for owner, account in ledger.snapshot()["accounts"].items():
        if totals[owner] != account["bonded"]:
            raise ValueError("Bonded balance mismatch")

    return engine
