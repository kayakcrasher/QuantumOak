import pytest

from quantumoak.wallet.core import (
    Wallet,
    derive_address,
    valid_address,
)


@pytest.fixture(scope="module")
def wallet():
    return Wallet.create()


def test_wallet_creation(wallet):
    assert wallet.private_key
    assert wallet.public_key


def test_address_prefix(wallet):
    assert wallet.address.startswith("qoak1")


def test_address_length(wallet):
    assert len(wallet.address) == 133


def test_valid_address(wallet):
    assert valid_address(wallet.address)


def test_deterministic_address(wallet):
    assert wallet.address == derive_address(
        wallet.public_key
    )


def test_unique_wallets(wallet):
    assert Wallet.create().address != wallet.address


def test_wallet_signature(wallet):
    message = b"QuantumOak wallet test"
    assert wallet.verify(message, wallet.sign(message))


def test_tampered_message(wallet):
    signature = wallet.sign(b"10 QOAK")
    assert not wallet.verify(b"100 QOAK", signature)


def test_invalid_address():
    assert not valid_address("qoak1fake")


def test_invalid_prefix(wallet):
    assert not valid_address("wrong" + wallet.address[5:])


def test_invalid_public_key():
    with pytest.raises(ValueError):
        derive_address(b"fake")


def test_private_key_hidden(wallet):
    assert "PRIVATE KEY" not in repr(wallet)
