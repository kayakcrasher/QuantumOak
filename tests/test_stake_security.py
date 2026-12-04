from dataclasses import replace

import pytest

from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import MIN_POOL_PLEDGE
from quantumoak.consensus.validators import ValidatorSet
from quantumoak.staking.delegation import Bond, StakingEngine
from quantumoak.staking.pools import PoolRegistry
from quantumoak.wallet.core import Wallet


@pytest.fixture(scope="module")
def wallet():
    return Wallet.create()


def test_fabricated_bond_rejected(wallet):
    ledger = Ledger({
        wallet.address: MIN_POOL_PLEDGE
    })

    engine = StakingEngine(ledger, PoolRegistry())

    engine._bonds.append(Bond(
        owner=wallet.address,
        pool_id="a" * 128,
        amount=MIN_POOL_PLEDGE,
        activation_epoch=1,
        nonce=0,
    ))

    engine.current_epoch = 1

    with pytest.raises(ValueError, match="Unknown bond pool"):
        ValidatorSet.from_engine(engine)


def test_unrecorded_bonded_balance_rejected(wallet):
    ledger = Ledger({
        wallet.address: MIN_POOL_PLEDGE
    })

    ledger._bond(
        wallet.address, MIN_POOL_PLEDGE, 0
    )

    engine = StakingEngine(ledger, PoolRegistry())

    with pytest.raises(ValueError, match="Bonded balance mismatch"):
        ValidatorSet.from_engine(engine)


def test_invalid_epoch_rejected(wallet):
    engine = StakingEngine(
        Ledger({wallet.address: MIN_POOL_PLEDGE}),
        PoolRegistry(),
    )

    engine.current_epoch = -1

    with pytest.raises(ValueError, match="Invalid current epoch"):
        ValidatorSet.from_engine(engine)
