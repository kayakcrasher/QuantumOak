import pytest

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.transaction import Transaction
from quantumoak.blockchain.policy import ATOMS_PER_QOAK
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import Delegation, StakingEngine
from quantumoak.staking.state import snapshot, restore
from quantumoak.staking.settlement import (
    advance_epoch,
    settle_and_save,
)
from quantumoak.staking.unbonding import (
    UnbondRequest,
    request_unbond,
)
from quantumoak.storage.staking import (
    StakingStore,
    staking_root,
)

Q = ATOMS_PER_QOAK


@pytest.fixture(scope="module")
def wallets():
    return Wallet.create(), Wallet.create()


@pytest.fixture
def setup(wallets):
    operator, user = wallets

    ledger = Ledger({
        operator.address: 1000*Q,
        user.address: 1000*Q,
    })

    registry = PoolRegistry()

    pool = StakePool.create(
        operator, "Oak Grove", "community", 300
    )

    registry.register(pool)
    engine = StakingEngine(ledger, registry)

    for wallet in wallets:
        engine.delegate(
            Delegation.create(
                wallet, pool.pool_id, 100*Q, 0
            ), 0
        )

    ledger.apply(Transaction.create(
        operator, user.address, Q, 10*Q, 1
    ))

    return engine, pool, operator, user


def activate(setup):
    engine, pool, *_ = setup

    return advance_epoch(
        engine, 1, {pool.pool_id: 100}
    )[0]


def test_initial_epoch(setup):
    assert setup[0].current_epoch == 0


def test_epoch_advance(setup):
    engine = activate(setup)
    assert engine.current_epoch == 1


def test_pending_stake_not_rewarded(setup):
    engine = activate(setup)
    assert engine.ledger.fees == 10*Q


def test_reward_settlement(setup):
    engine = activate(setup)
    pool = setup[1]

    updated, receipt = advance_epoch(
        engine, 2, {pool.pool_id: 100}
    )

    assert receipt.distributed == 10*Q
    assert updated.ledger.fees == 0


def test_receipt(setup):
    engine = activate(setup)

    updated, receipt = advance_epoch(
        engine, 2, {setup[1].pool_id: 100}
    )

    assert receipt.completed_epoch == 1
    assert receipt.next_epoch == 2
    assert sum(receipt.payouts.values()) == 10*Q


def test_supply_conservation(setup):
    engine = activate(setup)

    updated, _ = advance_epoch(
        engine, 2, {setup[1].pool_id: 100}
    )

    assert updated.ledger.total_supply == (
        engine.ledger.total_supply
    )


def test_duplicate_epoch(setup):
    engine = activate(setup)

    with pytest.raises(ValueError, match="sequential"):
        advance_epoch(engine, 1, {})


def test_skipped_epoch(setup):
    with pytest.raises(ValueError, match="sequential"):
        advance_epoch(setup[0], 5, {})


def test_backward_epoch(setup):
    engine = activate(setup)

    with pytest.raises(ValueError):
        advance_epoch(engine, 0, {})


def test_invalid_epoch_type(setup):
    with pytest.raises(ValueError):
        advance_epoch(setup[0], True, {})


def test_original_state_unchanged(setup):
    engine = activate(setup)
    before = staking_root(engine)

    advance_epoch(
        engine, 2, {setup[1].pool_id: 100}
    )

    assert staking_root(engine) == before


def test_invalid_performance_atomic(setup):
    engine = activate(setup)
    before = staking_root(engine)

    with pytest.raises(ValueError):
        advance_epoch(
            engine, 2, {setup[1].pool_id: -1}
        )

    assert staking_root(engine) == before


def test_no_performance_preserves_fees(setup):
    engine = activate(setup)
    updated, receipt = advance_epoch(engine, 2, {})

    assert receipt.distributed == 0
    assert updated.ledger.fees == 10*Q


def test_epoch_restoration(setup):
    engine = activate(setup)

    recovered = restore(snapshot(engine))
    assert recovered.current_epoch == 1


def test_invalid_restored_epoch(setup):
    state = snapshot(setup[0])
    state["current_epoch"] = -1

    with pytest.raises(ValueError):
        restore(state)


def test_persistent_settlement(setup, tmp_path):
    engine = activate(setup)
    store = StakingStore(tmp_path / "staking.db")

    updated, receipt = settle_and_save(
        store, engine, 2,
        {setup[1].pool_id: 100},
    )

    recovered = store.load()

    assert recovered.current_epoch == 2
    assert recovered.ledger.fees == 0
    assert staking_root(recovered) == staking_root(updated)


def test_duplicate_after_restart(setup, tmp_path):
    engine = activate(setup)
    store = StakingStore(tmp_path / "staking.db")

    settle_and_save(
        store, engine, 2,
        {setup[1].pool_id: 100},
    )

    with pytest.raises(ValueError):
        advance_epoch(store.load(), 2, {})


def test_failed_save_preserves_original(
    setup, monkeypatch, tmp_path
):
    engine = activate(setup)
    before = staking_root(engine)

    store = StakingStore(tmp_path / "staking.db")
    store.save(engine)

    def fail(candidate):
        raise OSError("Storage unavailable")

    monkeypatch.setattr(store, "save", fail)

    with pytest.raises(OSError):
        settle_and_save(
            store, engine, 2,
            {setup[1].pool_id: 100},
        )

    assert staking_root(engine) == before
    assert staking_root(store.load()) == before


def test_deterministic_transition(setup):
    engine = activate(setup)
    performance = {setup[1].pool_id: 100}

    first, _ = advance_epoch(
        engine, 2, performance
    )

    second, _ = advance_epoch(
        engine, 2, performance
    )

    assert staking_root(first) == staking_root(second)


def test_automatic_bond_release(setup):
    engine = activate(setup)
    user = setup[3]

    request_unbond(
        engine,
        UnbondRequest.create(user, 0, 1),
        1,
    )

    engine, _ = advance_epoch(engine, 2, {})
    engine, _ = advance_epoch(engine, 3, {})
    engine, _ = advance_epoch(engine, 4, {})

    assert engine.ledger.bonded(user.address) == 100*Q

    engine, receipt = advance_epoch(engine, 5, {})

    assert receipt.released == 100*Q
    assert engine.ledger.bonded(user.address) == 0
