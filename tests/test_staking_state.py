import sqlite3
import pytest

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import ATOMS_PER_QOAK
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import Delegation, StakingEngine
from quantumoak.staking.state import snapshot, restore
from quantumoak.storage.staking import StakingStore, staking_root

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
        operator, "Oak Grove", "community"
    )

    registry.register(pool)
    engine = StakingEngine(ledger, registry)

    for wallet in wallets:
        engine.delegate(
            Delegation.create(
                wallet, pool.pool_id, 100*Q, 0
            ),
            0,
        )

    return engine, pool, operator, user


@pytest.fixture
def store(tmp_path):
    return StakingStore(tmp_path / "staking.db")


def test_empty_store(store):
    assert store.load() is None


def test_roundtrip(setup):
    engine = setup[0]
    assert snapshot(restore(snapshot(engine))) == snapshot(engine)


def test_save_load(store, setup):
    engine = setup[0]
    store.save(engine)
    assert snapshot(store.load()) == snapshot(engine)


def test_restart(store, setup):
    engine, pool, operator, user = setup
    store.save(engine)

    recovered = StakingStore(store.path).load()

    assert recovered.ledger.bonded(user.address) == 100*Q
    assert recovered.registry.count() == 1
    assert recovered.pool_stake(pool.pool_id, 1) == 200*Q


def test_supply_conservation(store, setup):
    store.save(setup[0])
    assert store.load().ledger.total_supply == 2000*Q


def test_pledge_recovery(store, setup):
    engine, pool, *_ = setup
    store.save(engine)
    assert store.load().eligible(pool.pool_id, 1)


def test_pending_stake_recovery(store, setup):
    engine, pool, *_ = setup
    store.save(engine)
    assert store.load().pool_stake(pool.pool_id, 0) == 0


def test_deterministic_root(setup):
    engine = setup[0]
    assert staking_root(engine) == staking_root(
        restore(snapshot(engine))
    )


def test_root_changes(setup):
    engine, pool, operator, user = setup
    before = staking_root(engine)

    engine.delegate(
        Delegation.create(user, pool.pool_id, Q, 1),
        1,
    )

    assert staking_root(engine) != before


def test_missing_bond(setup):
    state = snapshot(setup[0])
    state["bonds"].pop()

    with pytest.raises(ValueError, match="mismatch"):
        restore(state)


def test_duplicate_bond(setup):
    state = snapshot(setup[0])
    state["bonds"].append(dict(state["bonds"][0]))

    with pytest.raises(ValueError, match="Duplicate"):
        restore(state)


def test_unknown_pool(setup):
    state = snapshot(setup[0])
    state["bonds"][0]["pool_id"] = "a"*128

    with pytest.raises(ValueError, match="Unknown"):
        restore(state)


def test_tampered_pool(setup):
    state = snapshot(setup[0])
    state["pools"][0]["commission_bps"] = 9999

    with pytest.raises(ValueError):
        restore(state)


def test_invalid_activation(setup):
    state = snapshot(setup[0])
    state["bonds"][0]["activation_epoch"] = -1

    with pytest.raises(ValueError):
        restore(state)


def test_invalid_nonce(setup):
    state = snapshot(setup[0])
    state["bonds"][0]["nonce"] = 100

    with pytest.raises(ValueError):
        restore(state)


def test_corruption(store, setup):
    store.save(setup[0])

    with sqlite3.connect(store.path) as db:
        db.execute("""
            UPDATE staking_state SET payload = ?
        """, (b"corrupt",))

    with pytest.raises(ValueError, match="checksum"):
        store.load()


def test_failed_save_preserves_state(store, setup):
    engine = setup[0]
    store.save(engine)
    before = staking_root(engine)

    engine._bonds.pop()

    with pytest.raises(ValueError):
        store.save(engine)

    assert staking_root(store.load()) == before


def test_replay_after_restart(store, setup):
    engine, pool, operator, user = setup
    store.save(engine)

    recovered = store.load()

    action = Delegation.create(
        user, pool.pool_id, 100*Q, 0
    )

    with pytest.raises(ValueError, match="nonce"):
        recovered.delegate(action, 1)
