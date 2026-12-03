import pytest

from quantumoak.crypto.signatures import (
    generate_keypair,
    sign,
    verify,
)
from quantumoak.crypto.hashing import hash256, hash512


@pytest.fixture(scope="module")
def keys():
    return generate_keypair()


def test_keypair(keys):
    private, public = keys
    assert b"PRIVATE KEY" in private
    assert b"PUBLIC KEY" in public


def test_signature(keys):
    private, public = keys
    message = b"QuantumOak Genesis"
    signature = sign(private, message)
    assert verify(public, message, signature)


def test_signature_size(keys):
    private, _ = keys
    assert len(sign(private, b"QOAK")) == 3309


def test_tampered_message(keys):
    private, public = keys
    signature = sign(private, b"Send 10 QOAK")
    assert not verify(
        public, b"Send 100 QOAK", signature
    )


def test_wrong_key(keys):
    private, _ = keys
    _, other_public = generate_keypair()
    signature = sign(private, b"QOAK")
    assert not verify(other_public, b"QOAK", signature)


def test_tampered_signature(keys):
    private, public = keys
    signature = bytearray(sign(private, b"QOAK"))
    signature[0] ^= 1
    assert not verify(public, b"QOAK", bytes(signature))


def test_invalid_signature(keys):
    _, public = keys
    assert not verify(public, b"QOAK", b"fake")


def test_hash256():
    assert len(hash256(b"QOAK")) == 64


def test_hash512():
    assert len(hash512(b"QOAK")) == 128


def test_hash_deterministic():
    assert hash512(b"Oak") == hash512(b"Oak")


def test_hash_difference():
    assert hash512(b"Oak") != hash512(b"Tree")
