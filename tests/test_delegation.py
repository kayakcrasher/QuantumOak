import pytest
from dataclasses import replace

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.transaction import Transaction
from quantumoak.blockchain.policy import ATOMS_PER_QOAK
from quantumoak.staking.pools import StakePool, PoolRegistry
from quantumoak.staking.delegation import (
    Delegation,
    StakingEngine,
)

Q = ATOMS_PER_QOAK


@pytest.fixture(scope="module")
def wallets():
    return Wallet.create(), Wallet.create()


@pytest.fixture
def setup(wallets):
    operator, user = wallets

    ledger = Ledger({
        operator.address: 1000 * Q,
        user.address: 1000 * Q,
    })

    registry = PoolRegistry()

    pool = StakePool.create(
        operator, "Oak Grove", "community"
    )

    registry.register(pool)

    engine = StakingEngine(ledger, registry)
    return engine, pool, operator, user


def action(setup, amount=100*Q, nonce=0):
    engine, pool, operator, user = setup
    return Delegation.create(
        user, pool.pool_id, amount, nonce
    )


def test_valid_delegation(setup):
    assert action(setup).valid()


def test_bond_balance(setup):
    engine, pool, operator, user = setup
    engine.delegate(action(setup), 0)

    assert engine.ledger.bonded(user.address) == 100*Q
    assert engine.ledger.balance(user.address) == 900*Q


def test_supply_conservation(setup):
    engine = setup[0]
    before = engine.ledger.total_supply
    engine.delegate(action(setup), 0)

    assert engine.ledger.total_supply == before


def test_non_custodial(setup):
    engine, pool, operator, user = setup
    engine.delegate(action(setup), 0)

    assert engine.ledger.balance(operator.address) == 1000*Q
    assert engine.ledger.bonded(operator.address) == 0


def test_pending_stake(setup):
    engine, pool, *_ = setup
    engine.delegate(action(setup), 0)

    assert engine.pool_stake(pool.pool_id, 0) == 0


def test_next_epoch_activation(setup):
    engine, pool, *_ = setup
    engine.delegate(action(setup), 0)

    assert engine.pool_stake(pool.pool_id, 1) == 100*Q


def test_replay_rejected(setup):
    engine = setup[0]
    signed = action(setup)
    engine.delegate(signed, 0)

    with pytest.raises(ValueError, match="nonce"):
        engine.delegate(signed, 0)


def test_insufficient_funds(setup):
    engine = setup[0]

    with pytest.raises(ValueError, match="balance"):
        engine.delegate(action(setup, 1001*Q), 0)


def test_minimum_delegation(setup):
    with pytest.raises(ValueError):
        action(setup, Q-1)


def test_tampered_amount(setup):
    signed = action(setup)
    assert not replace(signed, amount=200*Q).valid()


def test_tampered_owner(setup):
    signed = action(setup)
    assert not replace(
        signed, owner=setup[2].address
    ).valid()


def test_unknown_pool(setup):
    engine, pool, operator, user = setup

    signed = Delegation.create(
        user, "a"*128, Q, 0
    )

    with pytest.raises(ValueError, match="Unknown"):
        engine.delegate(signed, 0)


def test_bonded_coins_cannot_be_spent(setup):
    engine, pool, operator, user = setup

    engine.delegate(action(setup, 1000*Q), 0)

    tx = Transaction.create(
        user, operator.address, Q, 0, 1
    )

    with pytest.raises(ValueError, match="balance"):
        engine.ledger.apply(tx)


def test_delegation_does_not_replace_pledge(setup):
    engine, pool, *_ = setup
    engine.delegate(action(setup), 0)

    assert not engine.eligible(pool.pool_id, 1)


def test_operator_pledge(setup):
    engine, pool, operator, user = setup

    signed = Delegation.create(
        operator, pool.pool_id, 100*Q, 0
    )

    engine.delegate(signed, 0)

    assert not engine.eligible(pool.pool_id, 0)
    assert engine.eligible(pool.pool_id, 1)


def test_bonded_balance_restoration(setup):
    engine, pool, operator, user = setup
    engine.delegate(action(setup), 0)

    restored = Ledger.restore(
        engine.ledger.snapshot()
    )

    assert restored.bonded(user.address) == 100*Q
    assert restored.total_supply == 2000*Q


def test_transfer_preserves_bond(setup):
    engine, pool, operator, user = setup
    engine.delegate(action(setup), 0)

    tx = Transaction.create(
        user, operator.address, Q, 0, 1
    )

    engine.ledger.apply(tx)

    assert engine.ledger.bonded(user.address) == 100*Q
    assert engine.ledger.total_supply == 2000*Q


def test_shared_nonce(setup):
    engine, pool, operator, user = setup

    signed = action(setup)

    engine.ledger.apply(Transaction.create(
        user, operator.address, Q, 0, 0
    ))

    with pytest.raises(ValueError, match="nonce"):
        engine.delegate(signed, 0)
