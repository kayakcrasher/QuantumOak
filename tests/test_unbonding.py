import pytest
from dataclasses import replace

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import ATOMS_PER_QOAK
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import Delegation, StakingEngine
from quantumoak.staking.unbonding import (
    UnbondRequest,
    request_unbond,
    release_matured,
)
from quantumoak.staking.state import snapshot, restore
from quantumoak.storage.staking import StakingStore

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

    engine.delegate(
        Delegation.create(user, pool.pool_id, 100*Q, 0),
        0,
    )

    return engine, pool, operator, user


def begin(setup):
    engine, pool, operator, user = setup

    return request_unbond(
        engine,
        UnbondRequest.create(user, 0, 1),
        1,
    )


def test_signed_request(setup):
    assert UnbondRequest.create(setup[3], 0, 1).valid()


def test_unbond_schedule(setup):
    bond = begin(setup)
    assert bond.deactivation_epoch == 2
    assert bond.release_epoch == 5


def test_stake_remains_current_epoch(setup):
    begin(setup)
    engine, pool, *_ = setup
    assert engine.pool_stake(pool.pool_id, 1) == 100*Q


def test_stake_removed_next_epoch(setup):
    begin(setup)
    engine, pool, *_ = setup
    assert engine.pool_stake(pool.pool_id, 2) == 0


def test_no_early_release(setup):
    begin(setup)
    engine, pool, operator, user = setup

    assert release_matured(engine, 4) == ()
    assert engine.ledger.bonded(user.address) == 100*Q


def test_mature_release(setup):
    begin(setup)
    engine, pool, operator, user = setup

    assert len(release_matured(engine, 5)) == 1
    assert engine.ledger.bonded(user.address) == 0
    assert engine.ledger.balance(user.address) == 1000*Q


def test_supply_conservation(setup):
    engine = setup[0]
    before = engine.ledger.total_supply

    begin(setup)
    release_matured(engine, 5)

    assert engine.ledger.total_supply == before


def test_double_release(setup):
    begin(setup)
    engine = setup[0]

    release_matured(engine, 5)
    assert release_matured(engine, 5) == ()


def test_duplicate_request(setup):
    begin(setup)
    engine, pool, operator, user = setup

    with pytest.raises(ValueError, match="Already"):
        request_unbond(
            engine,
            UnbondRequest.create(user, 0, 2),
            1,
        )


def test_operator_cannot_withdraw_user_stake(setup):
    engine, pool, operator, user = setup

    with pytest.raises(ValueError, match="Unknown"):
        request_unbond(
            engine,
            UnbondRequest.create(operator, 0, 0),
            1,
        )


def test_tampered_request(setup):
    request = UnbondRequest.create(setup[3], 0, 1)
    assert not replace(request, bond_nonce=5).valid()


def test_invalid_nonce(setup):
    engine, pool, operator, user = setup

    with pytest.raises(ValueError, match="nonce"):
        request_unbond(
            engine,
            UnbondRequest.create(user, 0, 0),
            1,
        )


def test_nonce_consumed(setup):
    begin(setup)
    assert setup[0].ledger.nonce(setup[3].address) == 2


def test_persistent_unbonding(setup, tmp_path):
    begin(setup)
    store = StakingStore(tmp_path / "staking.db")
    store.save(setup[0])

    recovered = store.load()

    assert recovered.owner_bonds(
        setup[3].address
    )[0].release_epoch == 5

    assert len(release_matured(recovered, 5)) == 1


def test_invalid_release_state(setup):
    begin(setup)
    state = snapshot(setup[0])
    state["bonds"][0]["release_epoch"] = 2

    with pytest.raises(ValueError, match="release"):
        restore(state)


def test_released_state_restoration(setup):
    begin(setup)
    engine = setup[0]

    release_matured(engine, 5)
    recovered = restore(snapshot(engine))

    assert recovered.owner_bonds(setup[3].address) == ()
    assert recovered.ledger.balance(
        setup[3].address
    ) == 1000*Q
