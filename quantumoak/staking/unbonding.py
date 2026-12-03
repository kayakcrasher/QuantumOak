import json
from dataclasses import dataclass, replace

from quantumoak.crypto.signatures import verify
from quantumoak.wallet.core import derive_address
from quantumoak.blockchain.transaction import CHAIN_ID
from quantumoak.blockchain.policy import UNBONDING_EPOCHS


@dataclass(frozen=True)
class UnbondRequest:
    owner: str
    bond_nonce: int
    nonce: int
    public_key: bytes
    signature: bytes = b""

    def payload(self):
        return json.dumps({
            "version": 1,
            "type": "stake_unbond",
            "chain_id": CHAIN_ID,
            "owner": self.owner,
            "bond_nonce": self.bond_nonce,
            "nonce": self.nonce,
        }, sort_keys=True, separators=(",", ":")).encode()

    def valid(self):
        for value in (self.bond_nonce, self.nonce):
            if type(value) is not int:
                return False

            if not 0 <= value < 2**64:
                return False

        try:
            return (
                derive_address(self.public_key) == self.owner
                and verify(
                    self.public_key,
                    self.payload(),
                    self.signature,
                )
            )
        except (ValueError, TypeError):
            return False

    @classmethod
    def create(cls, wallet, bond_nonce, nonce):
        request = cls(
            wallet.address,
            bond_nonce,
            nonce,
            wallet.public_key,
        )

        request = replace(
            request,
            signature=wallet.sign(request.payload()),
        )

        if not request.valid():
            raise ValueError("Invalid unbond request")

        return request


def validate_epoch(epoch):
    if type(epoch) is not int or epoch < 0:
        raise ValueError("Invalid epoch")


def request_unbond(engine, request, epoch):
    validate_epoch(epoch)

    if not isinstance(request, UnbondRequest):
        raise ValueError("Invalid request")

    if not request.valid():
        raise ValueError("Invalid signature")

    for index, bond in enumerate(engine._bonds):
        if (
            bond.owner == request.owner
            and bond.nonce == request.bond_nonce
        ):
            if bond.release_epoch is not None:
                raise ValueError("Already unbonding")

            deactivation = epoch + 1

            updated = replace(
                bond,
                deactivation_epoch=deactivation,
                release_epoch=deactivation + UNBONDING_EPOCHS,
            )

            engine.ledger._consume_nonce(
                request.owner,
                request.nonce,
            )

            engine._bonds[index] = updated
            return updated

    raise ValueError("Unknown bond")


def release_matured(engine, epoch):
    validate_epoch(epoch)

    matured = sorted(
        (
            b for b in engine._bonds
            if b.release_epoch is not None
            and b.release_epoch <= epoch
        ),
        key=lambda b: (b.owner, b.nonce),
    )

    for bond in matured:
        engine.ledger._release_bond(
            bond.owner,
            bond.amount,
        )

        engine._bonds.remove(bond)

    return tuple(matured)
