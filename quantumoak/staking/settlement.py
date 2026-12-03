from dataclasses import dataclass

from quantumoak.staking.state import snapshot, restore
from quantumoak.staking.rewards import epoch_rewards
from quantumoak.staking.unbonding import release_matured


@dataclass(frozen=True)
class EpochReceipt:
    completed_epoch: int
    next_epoch: int
    distributed: int
    released: int
    payouts: dict


def advance_epoch(engine, next_epoch, performance):
    if type(next_epoch) is not int:
        raise ValueError("Invalid epoch")

    if next_epoch != engine.current_epoch + 1:
        raise ValueError("Non-sequential epoch")

    # Stage changes without modifying the original.
    candidate = restore(snapshot(engine))

    completed = candidate.current_epoch

    payouts = epoch_rewards(
        candidate,
        completed,
        candidate.ledger.fees,
        performance,
    )

    distributed = candidate.ledger._distribute_fees(
        payouts
    )

    matured = release_matured(
        candidate,
        next_epoch,
    )

    candidate.current_epoch = next_epoch

    if (
        candidate.ledger.total_supply
        != engine.ledger.total_supply
    ):
        raise ValueError("Supply conservation failure")

    # Validate complete resulting state.
    candidate = restore(snapshot(candidate))

    receipt = EpochReceipt(
        completed_epoch=completed,
        next_epoch=next_epoch,
        distributed=distributed,
        released=sum(b.amount for b in matured),
        payouts=payouts,
    )

    return candidate, receipt


def settle_and_save(
    store, engine, next_epoch, performance
):
    candidate, receipt = advance_epoch(
        engine,
        next_epoch,
        performance,
    )

    store.save(candidate)

    return candidate, receipt
