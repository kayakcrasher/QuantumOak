import json
from dataclasses import dataclass, replace

from quantumoak.crypto.hashing import hash512
from quantumoak.crypto.signatures import verify
from quantumoak.wallet.core import (
    Wallet,
    derive_address,
    valid_address,
)

CHAIN_ID = "quantumoak-devnet-1"
ATOMS_PER_QOAK = 100_000_000
MAX_UINT64 = 2**64 - 1


@dataclass(frozen=True)
class Transaction:
    sender: str
    recipient: str
    amount: int
    fee: int
    nonce: int
    public_key: bytes
    signature: bytes = b""
    chain_id: str = CHAIN_ID

    def payload(self) -> bytes:
        data = {
            "version": 1,
            "type": "transfer",
            "chain_id": self.chain_id,
            "sender": self.sender,
            "recipient": self.recipient,
            "amount": self.amount,
            "fee": self.fee,
            "nonce": self.nonce,
        }

        return json.dumps(
            data,
            sort_keys=True,
            separators=(",", ":"),
        ).encode()

    @property
    def txid(self) -> str:
        return hash512(self.payload())

    def valid(self) -> bool:
        if self.chain_id != CHAIN_ID:
            return False

        if not valid_address(self.sender):
            return False

        if not valid_address(self.recipient):
            return False

        if any(
            type(n) is not int
            for n in (self.amount, self.fee, self.nonce)
        ):
            return False

        if not 0 < self.amount <= MAX_UINT64:
            return False

        if not 0 <= self.fee <= MAX_UINT64:
            return False

        if not 0 <= self.nonce <= MAX_UINT64:
            return False

        if self.amount + self.fee > MAX_UINT64:
            return False

        if self.sender == self.recipient:
            return False

        try:
            if derive_address(self.public_key) != self.sender:
                return False

            return verify(
                self.public_key,
                self.payload(),
                self.signature,
            )

        except (ValueError, TypeError):
            return False

    @classmethod
    def create(cls, wallet: Wallet, recipient: str,
               amount: int, fee: int, nonce: int):

        tx = cls(
            sender=wallet.address,
            recipient=recipient,
            amount=amount,
            fee=fee,
            nonce=nonce,
            public_key=wallet.public_key,
        )

        tx = replace(
            tx,
            signature=wallet.sign(tx.payload()),
        )

        if not tx.valid():
            raise ValueError("Invalid transaction")

        return tx
