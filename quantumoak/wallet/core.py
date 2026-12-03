import base64
from dataclasses import dataclass, field

from quantumoak.crypto.signatures import (
    generate_keypair,
    sign,
    verify,
)
from quantumoak.crypto.hashing import hash512

ADDRESS_PREFIX = "qoak1"
ADDRESS_LENGTH = 133


def derive_address(public_key: bytes) -> str:
    lines = public_key.strip().splitlines()

    if (
        len(lines) < 3
        or lines[0] != b"-----BEGIN PUBLIC KEY-----"
        or lines[-1] != b"-----END PUBLIC KEY-----"
    ):
        raise ValueError("Invalid public key")

    der = base64.b64decode(
        b"".join(lines[1:-1]), validate=True
    )

    # ML-DSA-65 SubjectPublicKeyInfo header.
    header = bytes.fromhex(
        "308207b2300b0609608648016503040312038207a100"
    )

    if not der.startswith(header) or len(der) != 1974:
        raise ValueError("Expected ML-DSA-65 public key")

    return ADDRESS_PREFIX + hash512(der)


def valid_address(address: str) -> bool:
    return (
        isinstance(address, str)
        and len(address) == ADDRESS_LENGTH
        and address.startswith(ADDRESS_PREFIX)
        and all(c in "0123456789abcdef"
                for c in address[len(ADDRESS_PREFIX):])
    )


@dataclass(frozen=True)
class Wallet:
    private_key: bytes = field(repr=False)
    public_key: bytes

    @property
    def address(self) -> str:
        return derive_address(self.public_key)

    @classmethod
    def create(cls):
        private, public = generate_keypair()
        return cls(private, public)

    def sign(self, message: bytes) -> bytes:
        return sign(self.private_key, message)

    def verify(self, message: bytes,
               signature: bytes) -> bool:
        return verify(
            self.public_key, message, signature
        )
