import pytest

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.transaction import Transaction
from quantumoak.blockchain.policy import ATOMS_PER_QOAK
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import Delegation, StakingEngine
from quantumoak.staking.unbonding import UnbondRequest, request_unbond
from quantumoak.staking.rewards import (
    proportional_split,
    active_weights,
    pool_rewards,
    epoch_rewards,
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

    engine.delegate(
        Delegation.create(
            operator, pool.pool_id, 100*Q, 0
        ), 0
    )

    engine.delegate(
        Delegation.create(
            user, pool.pool_id, 900*Q, 0
        ), 0
    )

    ledger.apply(Transaction.create(
        operator, user.address, Q, 10*Q, 1
    ))

    return engine, pool, operator, user


def test_equal_split():
    assert proportional_split(
        100, {"a": 1, "b": 1}
    ) == {"a": 50, "b": 50}


def test_weighted_split():
    assert proportional_split(
        100, {"a": 1, "b": 9}
    ) == {"a": 10, "b": 90}


def test_rounding_conservation():
    result = proportional_split(
        100, {"a": 1, "b": 1, "c": 1}
    )

    assert sum(result.values()) == 100


def test_deterministic_rounding():
    assert proportional_split(
        1, {"b": 1, "a": 1}
    ) == {"a": 1, "b": 0}


def test_empty_weights():
    assert proportional_split(100, {}) == {}


def test_negative_reward():
    with pytest.raises(ValueError):
        proportional_split(-1, {"a": 1})


def test_negative_weight():
    with pytest.raises(ValueError):
        proportional_split(100, {"a": -1})


def test_pending_stake_excluded(setup):
    engine, pool, *_ = setup
    assert active_weights(engine, pool.pool_id, 0) == {}


def test_active_stake(setup):
    engine, pool, *_ = setup

    assert sum(active_weights(
        engine, pool.pool_id, 1
    ).values()) == 1000*Q


def test_operator_commission(setup):
    engine, pool, operator, user = setup

    payouts = pool_rewards(
        engine, pool.pool_id, 1, 1000
    )

    assert payouts[operator.address] == 127
    assert payouts[user.address] == 873


def test_reward_conservation(setup):
    engine, pool, *_ = setup

    payouts = pool_rewards(
        engine, pool.pool_id, 1, 1001
    )

    assert sum(payouts.values()) == 1001


def test_ineligible_pool(setup):
    engine, pool, *_ = setup

    with pytest.raises(ValueError):
        pool_rewards(engine, pool.pool_id, 0, 100)


def test_epoch_distribution(setup):
    engine, pool, *_ = setup

    payouts = epoch_rewards(
        engine, 1, 10*Q, {pool.pool_id: 100}
    )

    assert sum(payouts.values()) == 10*Q


def test_zero_performance(setup):
    engine, pool, *_ = setup

    assert epoch_rewards(
        engine, 1, 10*Q, {pool.pool_id: 0}
    ) == {}


def test_reward_budget_limit(setup):
    engine, pool, *_ = setup

    with pytest.raises(ValueError):
        epoch_rewards(
            engine, 1, 11*Q, {pool.pool_id: 100}
        )


def test_unbonded_stake_excluded(setup):
    engine, pool, operator, user = setup

    request_unbond(
        engine,
        UnbondRequest.create(user, 0, 1),
        1,
    )

    weights = active_weights(
        engine, pool.pool_id, 2
    )

    assert user.address not in weights
    assert weights[operator.address] == 100*Q


def test_fee_settlement(setup):
    engine, pool, operator, user = setup

    payouts = epoch_rewards(
        engine, 1, 10*Q, {pool.pool_id: 100}
    )

    before = engine.ledger.balance(user.address)
    engine.ledger._distribute_fees(payouts)

    assert engine.ledger.fees == 0
    assert engine.ledger.balance(user.address) == (
        before + payouts[user.address]
    )


def test_supply_conservation(setup):
    engine, pool, *_ = setup
    before = engine.ledger.total_supply

    payouts = epoch_rewards(
        engine, 1, 10*Q, {pool.pool_id: 100}
    )

    engine.ledger._distribute_fees(payouts)

    assert engine.ledger.total_supply == before


def test_failed_settlement_atomic(setup):
    engine, pool, operator, user = setup
    before = engine.ledger.snapshot()

    with pytest.raises(ValueError):
        engine.ledger._distribute_fees({
            operator.address: Q,
            user.address: 100*Q,
        })

    assert engine.ledger.snapshot() == before


def test_rewards_do_not_change_nonce(setup):
    engine, pool, operator, user = setup
    before = engine.ledger.nonce(user.address)

    engine.ledger._distribute_fees({
        user.address: Q
    })

    assert engine.ledger.nonce(user.address) == before
