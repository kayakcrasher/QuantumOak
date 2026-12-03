import pytest
from dataclasses import replace

from quantumoak.wallet.core import Wallet
from quantumoak.blockchain.transaction import (
    Transaction,
    ATOMS_PER_QOAK,
)


@pytest.fixture(scope="module")
def wallets():
    return Wallet.create(), Wallet.create()


@pytest.fixture(scope="module")
def tx(wallets):
    sender, recipient = wallets

    return Transaction.create(
        sender,
        recipient.address,
        10 * ATOMS_PER_QOAK,
        1000,
        0,
    )


def test_valid_transaction(tx):
    assert tx.valid()


def test_transaction_id(tx):
    assert len(tx.txid) == 128


def test_deterministic_id(tx):
    assert tx.txid == tx.txid


def test_tampered_amount(tx):
    assert not replace(tx, amount=1).valid()


def test_tampered_fee(tx):
    assert not replace(tx, fee=0).valid()


def test_tampered_nonce(tx):
    assert not replace(tx, nonce=1).valid()


def test_wrong_network(tx):
    assert not replace(
        tx, chain_id="other-network"
    ).valid()


def test_negative_amount(tx):
    assert not replace(tx, amount=-1).valid()


def test_zero_amount(tx):
    assert not replace(tx, amount=0).valid()


def test_negative_fee(tx):
    assert not replace(tx, fee=-1).valid()


def test_negative_nonce(tx):
    assert not replace(tx, nonce=-1).valid()


def test_float_amount(tx):
    assert not replace(tx, amount=1.5).valid()


def test_boolean_amount(tx):
    assert not replace(tx, amount=True).valid()


def test_invalid_recipient(tx):
    assert not replace(
        tx, recipient="fake"
    ).valid()


def test_self_transfer(tx):
    assert not replace(
        tx, recipient=tx.sender
    ).valid()


def test_wrong_public_key(tx, wallets):
    assert not replace(
        tx, public_key=wallets[1].public_key
    ).valid()


def test_missing_signature(tx):
    assert not replace(tx, signature=b"").valid()


def test_amount_overflow(tx):
    assert not replace(tx, amount=2**64).valid()
