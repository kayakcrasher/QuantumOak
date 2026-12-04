import pytest
from dataclasses import replace

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.ledger import Ledger
from quantumoak.blockchain.policy import GENESIS_SUPPLY
from quantumoak.blockchain.transaction import Transaction


@pytest.fixture(scope="module")
def wallets():
    return Wallet.create(), Wallet.create()


@pytest.fixture
def ledger(wallets):
    return Ledger({wallets[0].address: 1000})


@pytest.fixture(scope="module")
def tx(wallets):
    return Transaction.create(
        wallets[0], wallets[1].address, 100, 5, 0
    )


def test_genesis_balance(ledger, wallets):
    assert ledger.balance(wallets[0].address) == 1000


def test_empty_account(ledger, wallets):
    assert ledger.balance(wallets[1].address) == 0


def test_genesis_supply(ledger):
    assert ledger.total_supply == 1000


def test_genesis_supply_limit(wallets):
    with pytest.raises(ValueError):
        Ledger({wallets[0].address: GENESIS_SUPPLY + 1})


def test_negative_allocation(wallets):
    with pytest.raises(ValueError):
        Ledger({wallets[0].address: -1})


def test_invalid_allocation_address():
    with pytest.raises(ValueError):
        Ledger({"fake": 1000})


def test_transfer(ledger, tx):
    ledger.apply(tx)
    assert ledger.balance(tx.recipient) == 100


def test_sender_debit(ledger, tx):
    ledger.apply(tx)
    assert ledger.balance(tx.sender) == 895


def test_fee_accounting(ledger, tx):
    ledger.apply(tx)
    assert ledger.fees == 5


def test_supply_conservation(ledger, tx):
    ledger.apply(tx)
    assert ledger.total_supply == 1000


def test_nonce_increment(ledger, tx):
    ledger.apply(tx)
    assert ledger.nonce(tx.sender) == 1


def test_replay_rejected(ledger, tx):
    ledger.apply(tx)
    with pytest.raises(ValueError, match="nonce"):
        ledger.apply(tx)


def test_insufficient_funds(wallets, tx):
    ledger = Ledger({wallets[0].address: 50})
    with pytest.raises(ValueError, match="balance"):
        ledger.apply(tx)


def test_invalid_signature(ledger, tx):
    with pytest.raises(ValueError):
        ledger.apply(replace(tx, signature=b"fake"))


def test_failed_transfer_preserves_state(ledger, tx):
    with pytest.raises(ValueError):
        ledger.apply(replace(tx, amount=5000))

    assert ledger.balance(tx.sender) == 1000
    assert ledger.balance(tx.recipient) == 0
    assert ledger.nonce(tx.sender) == 0
    assert ledger.fees == 0


def test_sequential_transfers(ledger, tx, wallets):
    ledger.apply(tx)

    second = Transaction.create(
        wallets[0], wallets[1].address, 200, 5, 1
    )

    ledger.apply(second)

    assert ledger.balance(tx.recipient) == 300
    assert ledger.nonce(tx.sender) == 2
    assert ledger.total_supply == 1000


def signed_self_transfer(wallet, amount, fee, nonce):
    tx = Transaction(
        sender=wallet.address,
        recipient=wallet.address,
        amount=amount,
        fee=fee,
        nonce=nonce,
        public_key=wallet.public_key,
    )

    return replace(
        tx,
        signature=wallet.sign(tx.payload()),
    )


def test_self_transfer_rejected(ledger, wallets):
    tx = signed_self_transfer(wallets[0], 100, 5, 0)

    before = ledger.snapshot()

    assert not tx.valid()

    with pytest.raises(ValueError):
        ledger.apply(tx)

    assert ledger.snapshot() == before


def test_self_transfer_factory_rejected(wallets):
    wallet = wallets[0]

    with pytest.raises(ValueError):
        Transaction.create(
            wallet, wallet.address, 100, 5, 0
        )


def test_self_transfer_defense_in_depth(
    ledger, wallets, monkeypatch
):
    wallet = wallets[0]

    # Simulate an admission-layer failure.
    monkeypatch.setattr(
        Transaction, "valid", lambda self: True
    )

    for nonce in range(10):
        tx = signed_self_transfer(
            wallet, 100, 5, nonce
        )

        ledger.apply(tx)

        assert ledger.total_supply == 1000

    assert ledger.balance(wallet.address) == 950
    assert ledger.nonce(wallet.address) == 10
    assert ledger.fees == 50


def test_self_transfer_bond_protection(
    ledger, wallets, monkeypatch
):
    wallet = wallets[0]

    ledger._bond(wallet.address, 500, 0)

    monkeypatch.setattr(
        Transaction, "valid", lambda self: True
    )

    tx = signed_self_transfer(wallet, 100, 5, 1)

    ledger.apply(tx)

    assert ledger.bonded(wallet.address) == 500
    assert ledger.balance(wallet.address) == 495
    assert ledger.nonce(wallet.address) == 2
    assert ledger.total_supply == 1000


def test_self_transfer_balance_protection(
    ledger, wallets, monkeypatch
):
    monkeypatch.setattr(
        Transaction, "valid", lambda self: True
    )

    tx = signed_self_transfer(wallets[0], 1000, 5, 0)

    before = ledger.snapshot()

    with pytest.raises(ValueError, match="balance"):
        ledger.apply(tx)

    assert ledger.snapshot() == before
